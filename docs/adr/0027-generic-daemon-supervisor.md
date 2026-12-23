# 0027. Every background process is a supervised daemon

- **Status:** Accepted
- **Date:** 2026-12-24

## Context

The worker runs long-lived background work: the job queue consumer now, and later periodic maintenance (stale translation sweeps, re-indexing, usage roll-ups). Without one shared model, each piece would reinvent startup, restarts, panic handling and graceful shutdown in its own way.

## Decision

`internal/daemon` defines one interface, `Daemon { Name() string; Run(ctx) error }`, plus a `Supervisor` that runs a set of daemons concurrently:

- **Restart policies:** `RestartPolicyOnFailure` (default), `RestartPolicyAlways`, `RestartPolicyNever`, with exponential backoff and jitter. Backoff resets after a long healthy run, and `WithRestartLimit` caps consecutive restarts.
- **Panics** are recovered and treated as failures, so one broken daemon can't crash the process.
- **`Critical()`** daemons shut the whole supervisor down when they fail for good, so the process exits and its orchestrator restarts it.
- **Shutdown:** on SIGINT/SIGTERM every daemon's context is cancelled, and the supervisor waits up to a shared timeout.
- **Health:** `Statuses()` and `IsHealthy()` expose each daemon's state.

Ready-made daemons: `FromFunction` and `Periodic` (non-overlapping ticks, jitter, per-tick timeout; tick errors are logged, not fatal). `jobs.Daemon` wraps the River client. The `worker` binary is a supervisor running `job-queue`.

**HTTP servers are not daemons.** The Fiber applications ([0030](./0030-http-api-conventions.md)) run directly from `main` with Fiber's own graceful shutdown (`ListenConfig.GracefulContext`). That covers the `api` binary and the worker's `/healthz`, which reports every daemon's status. The supervisor is for background work only.

## Alternatives considered

- **Ad-hoc goroutines in `main`:** each would handle shutdown and errors differently.
- **`errgroup` only:** good for "one fails, all stop", but has no restarts, backoff or status.
- **A third-party supervisor library (e.g. suture):** more than we need, and our needs are small enough to own.

## Consequences

- New background work is a new `Daemon` added in `main`; it gets restarts, panic safety, shutdown and health for free.
- The River client can't be restarted after it stops, so `job-queue` is `RestartPolicyNever` + `Critical()`.
