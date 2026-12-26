package library

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestMaintenanceWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		attempts, marked := 0, 0
		err := monitor(t.Context(), true, func(ctx context.Context, progress func()) error {
			attempts++
			if time.Since(start) < 20*time.Minute {
				return errors.New("offline")
			}
			return nil
		}, func() error { marked++; return nil })
		if err != nil || attempts != 7 || marked != 6 || time.Since(start) != 22*time.Minute {
			t.Fatal(err, attempts, marked, time.Since(start))
		}
	})
}

func TestBlockedMount(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		attempts := 0
		marked := time.Duration(0)
		err := monitor(t.Context(), true, func(ctx context.Context, progress func()) error {
			attempts++
			if attempts == 1 {
				time.Sleep(25 * time.Minute) // uninterruptible NFS call
				return ctx.Err()
			}
			// A healthy scan can exceed the idle timeout without being cancelled.
			for range 5 {
				time.Sleep(time.Minute)
				progress()
			}
			return ctx.Err()
		}, func() error { marked = time.Since(start); return nil })
		if err != nil || attempts != 2 || marked != 90*time.Second || time.Since(start) != 31*time.Minute {
			t.Fatal(err, attempts, marked, time.Since(start))
		}
	})
}
