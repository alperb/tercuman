package daemon

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"runtime/debug"
	"sort"
	"sync"
	"time"
)

type RestartPolicy int

const (
	RestartPolicyOnFailure RestartPolicy = iota
	RestartPolicyAlways
	RestartPolicyNever
)

type Backoff struct {
	Initial time.Duration
	Maximum time.Duration
	// A run that lasted at least ResetAfter counts as healthy, so the next
	// failure starts again from Initial instead of continuing to grow.
	ResetAfter time.Duration
}

func (backoff Backoff) withDefaults() Backoff {
	if backoff.Initial <= 0 {
		backoff.Initial = 500 * time.Millisecond
	}
	if backoff.Maximum <= 0 {
		backoff.Maximum = 30 * time.Second
	}
	if backoff.ResetAfter <= 0 {
		backoff.ResetAfter = time.Minute
	}
	return backoff
}

func (backoff Backoff) calculateDelay(attempt int) time.Duration {
	delay := backoff.Initial << min(attempt, 30)
	if delay <= 0 || delay > backoff.Maximum {
		delay = backoff.Maximum
	}
	// Jitter in [delay/2, delay) keeps restarting replicas from synchronizing.
	half := delay / 2
	return half + time.Duration(rand.Int64N(int64(half)+1))
}

type Option func(*specification)

func WithRestartPolicy(policy RestartPolicy) Option {
	return func(specification *specification) { specification.restartPolicy = policy }
}

func WithBackoff(backoff Backoff) Option {
	return func(specification *specification) { specification.backoff = backoff }
}

// WithRestartLimit bounds consecutive restarts; once exceeded the daemon stays failed.
func WithRestartLimit(limit int) Option {
	return func(specification *specification) { specification.restartLimit = limit }
}

// Critical shuts the whole supervisor down when this daemon fails and will not
// be restarted, so the process exits and its orchestrator can take over.
func Critical() Option {
	return func(specification *specification) { specification.isCritical = true }
}

type specification struct {
	daemon        Daemon
	restartPolicy RestartPolicy
	backoff       Backoff
	restartLimit  int
	isCritical    bool
}

type State string

const (
	StatePending  State = "pending"
	StateRunning  State = "running"
	StateBackoff  State = "backoff"
	StateStopped  State = "stopped"
	StateFinished State = "finished"
	StateFailed   State = "failed"
)

type Status struct {
	Name      string    `json:"name"`
	State     State     `json:"state"`
	Restarts  int       `json:"restarts"`
	LastError string    `json:"last_error,omitempty"`
	Since     time.Time `json:"since"`
}

type Supervisor struct {
	logger          *slog.Logger
	shutdownTimeout time.Duration

	mutex          sync.Mutex
	specifications []*specification
	statuses       map[string]*Status
	isStarted      bool
}

func NewSupervisor(logger *slog.Logger, shutdownTimeout time.Duration) *Supervisor {
	if logger == nil {
		logger = slog.Default()
	}
	if shutdownTimeout <= 0 {
		shutdownTimeout = 30 * time.Second
	}
	return &Supervisor{logger: logger, shutdownTimeout: shutdownTimeout, statuses: map[string]*Status{}}
}

func (supervisor *Supervisor) Add(daemon Daemon, options ...Option) {
	supervisor.mutex.Lock()
	defer supervisor.mutex.Unlock()
	if supervisor.isStarted {
		panic("daemon: Add called after Run")
	}
	if _, isDuplicate := supervisor.statuses[daemon.Name()]; isDuplicate {
		panic(fmt.Sprintf("daemon: duplicate daemon name %q", daemon.Name()))
	}
	specification := &specification{daemon: daemon, restartPolicy: RestartPolicyOnFailure}
	for _, option := range options {
		option(specification)
	}
	specification.backoff = specification.backoff.withDefaults()
	supervisor.specifications = append(supervisor.specifications, specification)
	supervisor.statuses[daemon.Name()] = &Status{Name: daemon.Name(), State: StatePending, Since: time.Now()}
}

var ErrorShutdownTimeout = errors.New("daemon: shutdown timed out")

// Run blocks until ctx is cancelled or a critical daemon fails for good, then
// cancels every daemon and waits for them up to the shutdown timeout. Daemons
// that finish without being restarted don't end Run: the process keeps serving
// the rest.
func (supervisor *Supervisor) Run(ctx context.Context) error {
	supervisor.mutex.Lock()
	if supervisor.isStarted {
		supervisor.mutex.Unlock()
		return errors.New("daemon: supervisor already started")
	}
	supervisor.isStarted = true
	specifications := append([]*specification(nil), supervisor.specifications...)
	supervisor.mutex.Unlock()

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	// Only a critical failure is an error. Cancellation of the parent context,
	// whatever its cause (Go 1.26 signal contexts carry one), is a clean shutdown.
	var criticalFailure error
	var criticalFailureOnce sync.Once

	var waitGroup sync.WaitGroup
	for _, specification := range specifications {
		waitGroup.Go(func() {
			err := supervisor.supervise(ctx, specification)
			if err != nil && specification.isCritical {
				criticalFailureOnce.Do(func() {
					criticalFailure = fmt.Errorf("critical daemon %q failed: %w", specification.daemon.Name(), err)
					cancel(criticalFailure)
				})
			}
		})
	}
	supervisor.logger.Info("supervisor started", "daemons", len(specifications))

	<-ctx.Done()
	cause := context.Cause(ctx)
	supervisor.logger.Info("supervisor stopping", "cause", cause)

	stopped := make(chan struct{})
	go func() { waitGroup.Wait(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(supervisor.shutdownTimeout):
		supervisor.logger.Error("supervisor shutdown timed out", "timeout", supervisor.shutdownTimeout, "statuses", supervisor.Statuses())
		return ErrorShutdownTimeout
	}
	supervisor.logger.Info("supervisor stopped")
	return criticalFailure
}

// supervise returns the final error only when the daemon stops for good because of a failure.
func (supervisor *Supervisor) supervise(ctx context.Context, specification *specification) error {
	name := specification.daemon.Name()
	logger := supervisor.logger.With("daemon", name)
	attempt := 0
	restarts := 0

	for {
		supervisor.setState(name, StateRunning, nil, restarts)
		startedAt := time.Now()
		err := supervisor.runOnce(ctx, specification)

		if ctx.Err() != nil {
			if err != nil && !errors.Is(err, context.Canceled) {
				logger.Warn("daemon returned an error during shutdown", "error", err)
			}
			supervisor.setState(name, StateStopped, nil, restarts)
			return nil
		}

		isFailed := err != nil
		if isFailed {
			logger.Error("daemon failed", "error", err, "ran_for", time.Since(startedAt))
		} else {
			logger.Info("daemon finished", "ran_for", time.Since(startedAt))
		}

		shouldRestart := specification.restartPolicy == RestartPolicyAlways ||
			(specification.restartPolicy == RestartPolicyOnFailure && isFailed)
		if shouldRestart && specification.restartLimit > 0 && restarts >= specification.restartLimit {
			logger.Error("daemon exceeded its restart limit", "limit", specification.restartLimit)
			shouldRestart = false
		}
		if !shouldRestart {
			if isFailed {
				supervisor.setState(name, StateFailed, err, restarts)
				return err
			}
			supervisor.setState(name, StateFinished, nil, restarts)
			return nil
		}

		if time.Since(startedAt) >= specification.backoff.ResetAfter {
			attempt = 0
		}
		delay := specification.backoff.calculateDelay(attempt)
		attempt++
		restarts++
		supervisor.setState(name, StateBackoff, err, restarts)
		logger.Info("restarting daemon", "in", delay, "restarts", restarts)

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			supervisor.setState(name, StateStopped, nil, restarts)
			return nil
		case <-timer.C:
		}
	}
}

// runOnce turns a panic into an error so one broken daemon can't crash the process.
func (supervisor *Supervisor) runOnce(ctx context.Context, specification *specification) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &ErrorPanic{DaemonName: specification.daemon.Name(), Value: recovered, Stack: debug.Stack()}
		}
	}()
	return specification.daemon.Run(ctx)
}

func (supervisor *Supervisor) setState(name string, state State, err error, restarts int) {
	supervisor.mutex.Lock()
	defer supervisor.mutex.Unlock()
	status := supervisor.statuses[name]
	status.State = state
	status.Restarts = restarts
	status.Since = time.Now()
	if err != nil {
		status.LastError = err.Error()
	}
}

func (supervisor *Supervisor) Statuses() []Status {
	supervisor.mutex.Lock()
	defer supervisor.mutex.Unlock()
	statuses := make([]Status, 0, len(supervisor.statuses))
	for _, status := range supervisor.statuses {
		statuses = append(statuses, *status)
	}
	sort.Slice(statuses, func(left, right int) bool { return statuses[left].Name < statuses[right].Name })
	return statuses
}

func (supervisor *Supervisor) IsHealthy() bool {
	for _, status := range supervisor.Statuses() {
		if status.State != StateRunning && status.State != StateFinished {
			return false
		}
	}
	return true
}
