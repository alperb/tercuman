package daemon

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var silentLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

var fastBackoff = WithBackoff(Backoff{Initial: time.Millisecond, Maximum: 2 * time.Millisecond})

func runSupervisorFor(t *testing.T, supervisor *Supervisor, duration time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	return supervisor.Run(ctx)
}

func TestSupervisorRestartsFailedDaemon(t *testing.T) {
	var runs atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("flaky", func(ctx context.Context) error {
		if runs.Add(1) < 3 {
			return errors.New("boom")
		}
		<-ctx.Done()
		return nil
	}), fastBackoff)

	if err := runSupervisorFor(t, supervisor, 100*time.Millisecond); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if runs.Load() != 3 {
		t.Fatalf("runs = %d, want 3", runs.Load())
	}
	status := supervisor.Statuses()[0]
	if status.State != StateStopped || status.Restarts != 2 || status.LastError != "boom" {
		t.Fatalf("status = %+v", status)
	}
}

func TestSupervisorOnFailurePolicyDoesNotRestartFinishedDaemon(t *testing.T) {
	var runs atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("one-shot", func(context.Context) error { runs.Add(1); return nil }), fastBackoff)

	_ = runSupervisorFor(t, supervisor, 50*time.Millisecond)
	if runs.Load() != 1 {
		t.Fatalf("runs = %d, want 1", runs.Load())
	}
	if status := supervisor.Statuses()[0]; status.State != StateFinished {
		t.Fatalf("state = %s, want finished", status.State)
	}
}

func TestSupervisorAlwaysPolicyRestartsFinishedDaemon(t *testing.T) {
	var runs atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("loop", func(context.Context) error { runs.Add(1); return nil }),
		WithRestartPolicy(RestartPolicyAlways), fastBackoff)

	_ = runSupervisorFor(t, supervisor, 50*time.Millisecond)
	if runs.Load() < 3 {
		t.Fatalf("runs = %d, want at least 3", runs.Load())
	}
}

func TestSupervisorRecoversPanic(t *testing.T) {
	var runs atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("panicky", func(ctx context.Context) error {
		if runs.Add(1) == 1 {
			panic("kaboom")
		}
		<-ctx.Done()
		return nil
	}), fastBackoff)

	if err := runSupervisorFor(t, supervisor, 50*time.Millisecond); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if runs.Load() != 2 {
		t.Fatalf("runs = %d, want 2", runs.Load())
	}
}

func TestSupervisorStopsEverythingWhenCriticalDaemonFails(t *testing.T) {
	var isOtherDaemonStopped atomic.Bool
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("database", func(context.Context) error { return errors.New("database gone") }),
		WithRestartPolicy(RestartPolicyNever), Critical())
	supervisor.Add(FromFunction("other", func(ctx context.Context) error {
		<-ctx.Done()
		isOtherDaemonStopped.Store(true)
		return nil
	}))

	startedAt := time.Now()
	err := runSupervisorFor(t, supervisor, 5*time.Second)
	if err == nil || !strings.Contains(err.Error(), "database gone") || time.Since(startedAt) > time.Second {
		t.Fatalf("Run = %v after %s, want a prompt critical error", err, time.Since(startedAt))
	}
	if !isOtherDaemonStopped.Load() {
		t.Fatal("other daemon was not stopped")
	}
}

func TestSupervisorRestartLimit(t *testing.T) {
	var runs atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("broken", func(context.Context) error { runs.Add(1); return errors.New("nope") }),
		WithRestartLimit(2), Critical(), fastBackoff)

	if err := runSupervisorFor(t, supervisor, 5*time.Second); err == nil {
		t.Fatal("want an error")
	}
	if runs.Load() != 3 {
		t.Fatalf("runs = %d, want 3 (first run and 2 restarts)", runs.Load())
	}
}

func TestSupervisorShutdownTimeout(t *testing.T) {
	supervisor := NewSupervisor(silentLogger, 20*time.Millisecond)
	release := make(chan struct{})
	defer close(release)
	supervisor.Add(FromFunction("stubborn", func(context.Context) error { <-release; return nil }))

	if err := runSupervisorFor(t, supervisor, 10*time.Millisecond); !errors.Is(err, ErrorShutdownTimeout) {
		t.Fatalf("Run = %v, want ErrorShutdownTimeout", err)
	}
}

func TestSupervisorTreatsCancellationWithCauseAsCleanShutdown(t *testing.T) {
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("server", func(ctx context.Context) error { <-ctx.Done(); return nil }))

	ctx, cancel := context.WithCancelCause(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel(errors.New("terminated signal received"))
	}()
	if err := supervisor.Run(ctx); err != nil {
		t.Fatalf("Run = %v, want nil for a requested shutdown", err)
	}
}

func TestSupervisorRejectsDuplicateNames(t *testing.T) {
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(FromFunction("same", func(context.Context) error { return nil }))
	defer func() {
		if recover() == nil {
			t.Fatal("want a panic on a duplicate name")
		}
	}()
	supervisor.Add(FromFunction("same", func(context.Context) error { return nil }))
}
