package worker

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type job interface {
	Do(ctx context.Context) error
	Timeout() time.Duration
}

type pool struct {
	jobs chan job
	wg   sync.WaitGroup

	cancelJobs context.CancelFunc
}

// start launches the workers. Use [pool.shutdown] to stop them.
func (p *pool) start(workerNum int) {
	if p.jobs != nil {
		panic("Cannot restart the same worker pool.")
	}
	if workerNum <= 0 {
		panic(fmt.Sprintf("A positive number for worker count is expected, but got %d", workerNum))
	}
	p.jobs = make(chan job)
	jobCtx, cancel := context.WithCancel(context.Background())
	p.cancelJobs = cancel
	for range workerNum {
		p.wg.Add(1)
		go p.worker(jobCtx)
	}
}

func (p *pool) worker(jobCtx context.Context) {
	defer p.wg.Done()
	for j := range p.jobs {
		process(jobCtx, j)
	}
}

func process(ctx context.Context, j job) {
	t := j.Timeout()
	if t > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t)
		defer cancel()
	}
	err := j.Do(ctx)
	if err != nil {
		fmt.Println(err)
	}
}

// shutdown waits for the running jobs to finish. If ctx is done before that, it
// cancels them and returns the error of ctx without waiting any longer.
//
// Do not call [pool.push] after this.
func (p *pool) shutdown(ctx context.Context) error {
	defer p.cancelJobs()
	close(p.jobs)
	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}

// push hands j to an idle worker, and blocks until one is available. If ctx is
// done before that, it returns the error of ctx and j never runs.
func (p *pool) push(ctx context.Context, j job) error {
	// The select statement below picks a case at random if a worker is idle and ctx
	// is already done, so without this check, j could run.
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()

	case p.jobs <- j:
		return nil
	}
}
