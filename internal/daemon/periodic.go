package daemon

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"
)

type OptionsPeriodic struct {
	// Interval is measured from the end of one tick to the start of the next, so ticks never overlap.
	Interval time.Duration
	// Jitter adds a random delay in [0, Jitter) so replicas don't fire at the same moment.
	Jitter           time.Duration
	ShouldRunAtStart bool
	TickTimeout      time.Duration
	Logger           *slog.Logger
}

// Periodic logs a failed tick and keeps going; a tick error never fails the daemon.
func Periodic(name string, options OptionsPeriodic, tick func(ctx context.Context) error) Daemon {
	if options.Interval <= 0 {
		panic("daemon: Periodic requires a positive Interval")
	}
	logger := options.Logger
	if logger == nil {
		logger = slog.Default()
	}
	logger = logger.With("daemon", name)

	calculateNextDelay := func() time.Duration {
		if options.Jitter <= 0 {
			return options.Interval
		}
		return options.Interval + time.Duration(rand.Int64N(int64(options.Jitter)))
	}

	return FromFunction(name, func(ctx context.Context) error {
		delay := calculateNextDelay()
		if options.ShouldRunAtStart {
			delay = 0
		}
		timer := time.NewTimer(delay)
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return nil
			case <-timer.C:
			}

			tickContext, cancel := ctx, context.CancelFunc(func() {})
			if options.TickTimeout > 0 {
				tickContext, cancel = context.WithTimeout(ctx, options.TickTimeout)
			}
			startedAt := time.Now()
			err := tick(tickContext)
			cancel()
			if err != nil && ctx.Err() == nil {
				logger.Error("periodic tick failed", "error", err, "took", time.Since(startedAt))
			}

			timer.Reset(calculateNextDelay())
		}
	})
}
