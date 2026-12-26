package library

import (
	"context"
	"time"
)

type Options struct {
	Force bool // re-probe even if the fingerprint matches
	Retry bool // only the background worker retries unavailable sources
}

type attemptFunc func(context.Context, func()) error

// A hard NFS mount can block a syscall even after cancellation. Mark the
// source offline on stalled progress, but wait for that job to actually
// finish before retrying. A healthy, long-running scan keeps resetting idle.
func monitor(ctx context.Context, retry bool, attempt attemptFunc, offline func() error) error {
	delay := time.Minute
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		job, cancel := context.WithCancel(ctx)
		done := make(chan error, 1)
		idle := time.NewTimer(90 * time.Second)
		go func() { done <- attempt(job, func() { idle.Reset(90 * time.Second) }) }()
		var err error
		select {
		case err = <-done:
			cancel()
			if err != nil && ctx.Err() == nil {
				if e := offline(); e != nil {
					idle.Stop()
					return e
				}
			}
		case <-idle.C:
			cancel()
			markErr := offline()
			err = <-done
			if markErr != nil {
				return markErr
			}
			if err == nil {
				err = context.DeadlineExceeded
			}
		case <-ctx.Done():
			cancel()
			<-done
			err = ctx.Err()
		}
		idle.Stop()
		if err == nil || !retry {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			delay = min(5*time.Minute, delay*2)
		}
	}
}
