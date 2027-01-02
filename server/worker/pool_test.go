package worker

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// sleepJob takes the given duration to finish, unless its context is cancelled.
type sleepJob struct {
	duration time.Duration

	// The result of the job. It is only valid after the job has returned.
	finished bool
	err      error
}

func (j *sleepJob) Timeout() time.Duration {
	return time.Minute
}

func (j *sleepJob) Do(ctx context.Context) error {
	select {
	case <-time.After(j.duration):
	case <-ctx.Done():
		j.err = ctx.Err()
	}
	j.finished = true
	return j.err
}

func TestPool_ShutdownWaitsForRunningJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		p := &pool{}
		p.start(2)
		j := &sleepJob{duration: 10 * time.Second}
		if err := p.push(ctx, j); err != nil {
			t.Fatalf("push returned an unexpected error: %v", err)
		}
		synctest.Wait()

		cancel()
		sctx, cancelShutdown := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancelShutdown()
		if err := p.shutdown(sctx); err != nil {
			t.Errorf("shutdown returned an unexpected error: %v", err)
		}

		if !j.finished {
			t.Error("shutdown must wait for the running job, but returned before it finished")
		}
		if j.err != nil {
			t.Errorf("the running job must not be cancelled, but got %v", j.err)
		}
	})
}

func TestPool_ShutdownCancelsRunningJobAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		p := &pool{}
		p.start(2)
		j := &sleepJob{duration: 30 * time.Second}
		if err := p.push(ctx, j); err != nil {
			t.Fatalf("push returned an unexpected error: %v", err)
		}
		synctest.Wait()

		cancel()
		start := time.Now()
		sctx, cancelShutdown := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancelShutdown()
		if err := p.shutdown(sctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got error %v from shutdown, want %v", err, context.DeadlineExceeded)
		}
		if got := time.Since(start); got != 10*time.Second {
			t.Errorf("shutdown took %v, want 10s", got)
		}

		synctest.Wait()
		if !errors.Is(j.err, context.Canceled) {
			t.Errorf("got error %v from the running job, want %v", j.err, context.Canceled)
		}
	})
}

func TestPool_PushRejectsJobWhenContextIsCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &pool{}
		p.start(2)
		// Make sure that the workers are idle and ready to take a job.
		synctest.Wait()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		// Without the check in push, each attempt would succeed at random.
		for range 100 {
			if err := p.push(ctx, &sleepJob{}); !errors.Is(err, context.Canceled) {
				t.Fatalf("got error %v from push, want %v", err, context.Canceled)
			}
		}

		if err := p.shutdown(t.Context()); err != nil {
			t.Errorf("shutdown returned an unexpected error: %v", err)
		}
	})
}
