package jobs

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"
)

// ErrQueueFull is returned by Submit when the bounded job queue is at capacity.
var ErrQueueFull = errors.New("jobs: queue full")

// Job represents a unit of background work submitted to a Pool.
type Job struct {
	Name    string
	Retries int
	Run     func(ctx context.Context) error
}

// Pool runs submitted jobs on a fixed number of worker goroutines with a bounded queue.
type Pool struct {
	jobs   chan Job
	wg     sync.WaitGroup
	log    *slog.Logger
	closed sync.Once
}

// New creates and starts a Pool with the given worker count and queue capacity.
func New(workers, queue int, log *slog.Logger) *Pool {
	if workers <= 0 {
		workers = 1
	}
	if queue <= 0 {
		queue = 1
	}
	if log == nil {
		log = slog.Default()
	}

	p := &Pool{
		jobs: make(chan Job, queue),
		log:  log,
	}

	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func(id int) {
			defer p.wg.Done()
			for j := range p.jobs {
				p.run(j)
			}
		}(i)
	}

	return p
}

// Submit enqueues a job without blocking. If the queue is full, ErrQueueFull is returned.
func (p *Pool) Submit(j Job) error {
	select {
	case p.jobs <- j:
		return nil
	default:
		return ErrQueueFull
	}
}

// QueueDepth returns the current number of buffered jobs waiting in the queue.
func (p *Pool) QueueDepth() int {
	return len(p.jobs)
}

// Close stops accepting new jobs by closing the channel. Call only after all producers stop.
func (p *Pool) Close() {
	p.closed.Do(func() {
		close(p.jobs)
	})
}

// Wait blocks until all workers have drained the queue and exited.
func (p *Pool) Wait() {
	p.wg.Wait()
}

func (p *Pool) run(j Job) {
	defer func() {
		if rec := recover(); rec != nil {
			p.log.Error("job panic", "job", j.Name, "rec", rec)
		}
	}()

	delay := time.Second
	for attempt := 0; attempt <= j.Retries; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := j.Run(ctx)
		cancel()
		if err == nil {
			return
		}
		p.log.Warn("job attempt failed",
			"job", j.Name,
			"attempt", attempt+1,
			"max_attempts", j.Retries+1,
			"err", err,
		)
		if attempt < j.Retries {
			jitter := time.Duration(rand.Int64N(int64(delay / 2)))
			time.Sleep(delay + jitter)
			delay *= 2
		}
	}
}
