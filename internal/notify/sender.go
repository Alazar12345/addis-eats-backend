package notify

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

type TransientError struct{ Err error }

func (e TransientError) Error() string { return e.Err.Error() }
func (e TransientError) Unwrap() error { return e.Err }

func IsRetryable(err error) bool {
	var te TransientError
	return errors.As(err, &te) || errors.Is(err, context.DeadlineExceeded)
}

type DedupStore struct {
	mu   sync.Mutex
	seen map[string]struct{}
}

func NewDedupStore() *DedupStore {
	return &DedupStore{seen: make(map[string]struct{})}
}

func (d *DedupStore) Seen(key string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.seen[key]; ok {
		return true
	}
	d.seen[key] = struct{}{}
	return false
}

// SendWithRetry sends n using exponential backoff with jitter (up to 4 attempts)
// on transient errors only, deduplicated by "<template>:<order_id>".
func SendWithRetry(ctx context.Context, notifier Notifier, dedup *DedupStore, n Notification, baseDelay time.Duration) error {
	key := fmt.Sprintf("%s:%s", n.Template, n.OrderID)
	if dedup != nil && n.OrderID != "" && dedup.Seen(key) {
		return nil
	}

	delay := baseDelay
	var lastErr error
	for attempt := 1; attempt <= 4; attempt++ {
		if err := notifier.Send(ctx, n); err == nil {
			return nil
		} else {
			lastErr = err
			if !IsRetryable(err) {
				break
			}
		}
		if attempt < 4 && delay > 0 {
			jitter := time.Duration(rand.Int64N(int64(delay/2 + 1)))
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay + jitter):
			}
			delay *= 2
		}
	}
	return lastErr
}
