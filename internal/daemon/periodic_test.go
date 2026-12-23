package daemon

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestPeriodicKeepsTickingAfterTickError(t *testing.T) {
	var ticks atomic.Int32
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(Periodic("ticker", OptionsPeriodic{Interval: 5 * time.Millisecond, ShouldRunAtStart: true, Logger: silentLogger},
		func(context.Context) error {
			if ticks.Add(1) == 2 {
				return errors.New("tick failure")
			}
			return nil
		}))

	_ = runSupervisorFor(t, supervisor, 60*time.Millisecond)
	if ticks.Load() < 4 {
		t.Fatalf("ticks = %d, want at least 4", ticks.Load())
	}
	if status := supervisor.Statuses()[0]; status.Restarts != 0 {
		t.Fatalf("periodic daemon restarted %d times; a tick error must not fail it", status.Restarts)
	}
}

func TestPeriodicTickTimeoutCancelsSlowTick(t *testing.T) {
	isTickCancelled := make(chan bool, 1)
	supervisor := NewSupervisor(silentLogger, time.Second)
	supervisor.Add(Periodic("slow", OptionsPeriodic{Interval: time.Hour, ShouldRunAtStart: true, TickTimeout: 10 * time.Millisecond, Logger: silentLogger},
		func(ctx context.Context) error {
			<-ctx.Done()
			isTickCancelled <- errors.Is(ctx.Err(), context.DeadlineExceeded)
			return ctx.Err()
		}))

	_ = runSupervisorFor(t, supervisor, 50*time.Millisecond)
	select {
	case isDeadline := <-isTickCancelled:
		if !isDeadline {
			t.Fatal("tick was cancelled, but not by its timeout")
		}
	default:
		t.Fatal("tick was never cancelled")
	}
}
