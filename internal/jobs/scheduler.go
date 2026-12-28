package jobs

import (
	"context"
	"math/rand/v2"
	"sync"
	"time"
)

// Scheduler registers recurring tasks and submits them to a Pool on a fixed ticker.
type Scheduler struct {
	pool *Pool
	done chan struct{}
	wg   sync.WaitGroup
	once sync.Once
}

func NewScheduler(pool *Pool) *Scheduler {
	return &Scheduler{
		pool: pool,
		done: make(chan struct{}),
	}
}

// Every schedules fn to be submitted to the pool on every interval d,
// staggered by a random initial jitter up to d/4.
func (s *Scheduler) Every(d time.Duration, name string, fn func(context.Context) error) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		if d > 4 {
			jitter := time.Duration(rand.Int64N(int64(d / 4)))
			timer := time.NewTimer(jitter)
			select {
			case <-timer.C:
			case <-s.done:
				timer.Stop()
				return
			}
		}

		t := time.NewTicker(d)
		defer t.Stop()

		for {
			select {
			case <-t.C:
				if err := s.pool.Submit(Job{Name: name, Run: fn}); err != nil {
					s.pool.log.Warn("scheduled job dropped", "job", name, "err", err)
				}
			case <-s.done:
				return
			}
		}
	}()
}

// Stop signals all scheduled goroutines to exit. Call before closing the Pool.
func (s *Scheduler) Stop() {
	s.once.Do(func() {
		close(s.done)
	})
}

// Wait blocks until all scheduled goroutines have exited.
func (s *Scheduler) Wait() {
	s.wg.Wait()
}
