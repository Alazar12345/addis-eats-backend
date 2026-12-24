package notify

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRenderEscapingAndAmharic(t *testing.T) {
	r, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	n := Notification{
		Template: "order.confirmed",
		OrderID:  "o-7f3a",
		Data: map[string]any{
			"OrderID":      "o-7f3a",
			"CustomerName": "Almaz",
			"Restaurant":   "ዶሮ ወጥ <script>steal()</script>",
			"Area":         "Bole",
			"TotalETB":     "450.00",
		},
	}

	got, err := r.Render(n)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.Plain, "ዶሮ ወጥ") {
		t.Errorf("plain body lost Amharic text: %q", got.Plain)
	}
	if !strings.Contains(got.HTML, "&lt;script&gt;steal()&lt;/script&gt;") {
		t.Errorf("HTML body did not escape script tag: %q", got.HTML)
	}
	if strings.Contains(got.HTML, "<script>") {
		t.Errorf("HTML body contains raw <script> tag: %q", got.HTML)
	}
}

type flakyNotifier struct {
	attempts int
	failWith error
	failFor  int
}

func (f *flakyNotifier) Send(_ context.Context, _ Notification) error {
	f.attempts++
	if f.attempts <= f.failFor {
		return f.failWith
	}
	return nil
}

func TestSendWithRetryAndDedup(t *testing.T) {
	dedup := NewDedupStore()
	n := Notification{Template: "order.confirmed", OrderID: "o-1"}

	flaky := &flakyNotifier{
		failWith: TransientError{Err: errors.New("timeout")},
		failFor:  2,
	}
	if err := SendWithRetry(context.Background(), flaky, dedup, n, time.Millisecond); err != nil {
		t.Fatalf("expected eventual success, got %v", err)
	}
	if flaky.attempts != 3 {
		t.Fatalf("got %d attempts, want 3", flaky.attempts)
	}

	// Duplicate send with same template:order_id should be skipped
	if err := SendWithRetry(context.Background(), flaky, dedup, n, time.Millisecond); err != nil {
		t.Fatalf("unexpected error on duplicate: %v", err)
	}
	if flaky.attempts != 3 {
		t.Fatalf("expected dedup to skip send, got %d attempts", flaky.attempts)
	}
}
