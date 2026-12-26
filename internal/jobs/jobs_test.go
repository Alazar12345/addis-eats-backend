package jobs

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
)

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestPoolPanicIsolationAndDrain(t *testing.T) {
	p := New(4, 10, quietLogger())

	var completed atomic.Int32
	if err := p.Submit(Job{
		Name: "panicky",
		Run:  func(context.Context) error { panic("boom") },
	}); err != nil {
		t.Fatalf("unexpected submit error: %v", err)
	}

	for i := 0; i < 8; i++ {
		if err := p.Submit(Job{
			Name: "ok",
			Run: func(context.Context) error {
				completed.Add(1)
				return nil
			},
		}); err != nil {
			t.Fatalf("unexpected submit error: %v", err)
		}
	}

	p.Close()
	p.Wait()

	if got := completed.Load(); got != 8 {
		t.Fatalf("completed = %d, want 8", got)
	}
}

func TestPoolBackpressureRejectsOverflow(t *testing.T) {
	blocker := make(chan struct{})
	p := New(1, 2, quietLogger())

	// Fill the single worker so submitted jobs pile into the queue.
	_ = p.Submit(Job{
		Name: "block",
		Run: func(context.Context) error {
			<-blocker
			return nil
		},
	})

	var rejected int
	for i := 0; i < 20; i++ {
		err := p.Submit(Job{Name: "overflow", Run: func(context.Context) error { return nil }})
		if errors.Is(err, ErrQueueFull) {
			rejected++
		}
	}

	close(blocker)
	p.Close()
	p.Wait()

	if rejected == 0 {
		t.Fatal("expected ErrQueueFull when queue overflowed, got 0 rejections")
	}
}

func TestSchedulerStopBeforePoolClose(t *testing.T) {
	p := New(2, 10, quietLogger())
	s := NewScheduler(p)

	var runs atomic.Int32
	s.Every(20*time.Millisecond, "sweep.test", func(context.Context) error {
		runs.Add(1)
		return nil
	})

	time.Sleep(80 * time.Millisecond)
	s.Stop()
	s.Wait()
	p.Close()
	p.Wait()

	if runs.Load() == 0 {
		t.Fatal("expected scheduler to run at least once")
	}
}
