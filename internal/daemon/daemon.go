package daemon

import (
	"context"
	"fmt"
)

// Daemon.Run must block until its work is done or ctx is cancelled, and must
// return promptly after cancellation. The supervisor interprets the result:
//   - nil after ctx is cancelled: clean shutdown.
//   - nil before ctx is cancelled: the work is finished; restarted only under RestartPolicyAlways.
//   - an error: a failure; restarted with backoff under RestartPolicyAlways and RestartPolicyOnFailure.
type Daemon interface {
	Name() string
	Run(ctx context.Context) error
}

func FromFunction(name string, run func(ctx context.Context) error) Daemon {
	return daemonFunction{name: name, run: run}
}

type daemonFunction struct {
	name string
	run  func(ctx context.Context) error
}

func (daemon daemonFunction) Name() string                  { return daemon.name }
func (daemon daemonFunction) Run(ctx context.Context) error { return daemon.run(ctx) }

type ErrorPanic struct {
	DaemonName string
	Value      any
	Stack      []byte
}

func (panicError *ErrorPanic) Error() string {
	return fmt.Sprintf("daemon %q panicked: %v", panicError.DaemonName, panicError.Value)
}
