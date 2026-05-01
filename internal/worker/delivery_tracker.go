package worker

import (
	"context"
	"log/slog"
	"time"
	"unified_sms_gateway/internal/service"
)

type DeliveryTracker struct {
	deliverySvc service.DeliveryTrackingService
	interval    time.Duration
	logger      *slog.Logger
}

func NewDeliveryTracker(deliverySvc service.DeliveryTrackingService, interval time.Duration, logger *slog.Logger) *DeliveryTracker {
	return &DeliveryTracker{
		deliverySvc: deliverySvc,
		interval:    interval,
		logger:      logger.With("worker", "delivery_tracker"),
	}
}

func (w *DeliveryTracker) Name() string { return "delivery_tracker" }

func (w *DeliveryTracker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.logger.Info("delivery tracker started", "interval", w.interval)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("delivery tracker stopped")
			return nil
		case <-ticker.C:
			pollCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			if err := w.deliverySvc.PollPendingMessages(pollCtx); err != nil {
				w.logger.Warn("delivery poll run failed", "error", err)
			}
			cancel()
		}
	}
}
