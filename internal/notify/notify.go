package notify

import (
	"context"
	"log/slog"
)

type Notification struct {
	Recipient string // email or phone
	Template  string // e.g. "order.confirmed"
	OrderID   string // used for idempotency / deduplication
	Data      map[string]any
}

type Notifier interface {
	Send(ctx context.Context, n Notification) error
}

// LogNotifier records notification intent without sending over the network.
// Never logs full recipient address or rendered body.
type LogNotifier struct {
	Logger *slog.Logger
}

func (l *LogNotifier) Send(_ context.Context, n Notification) error {
	if l.Logger != nil {
		l.Logger.Info("notification queued",
			"template", n.Template,
			"order_id", n.OrderID,
		)
	}
	return nil
}
