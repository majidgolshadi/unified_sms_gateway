package worker

import (
	"context"
	"log/slog"
	"time"
	"unified_sms_gateway/internal/service"
)

type CreditPoller struct {
	creditSvc service.CreditMonitoringService
	interval  time.Duration
	logger    *slog.Logger
}

func NewCreditPoller(creditSvc service.CreditMonitoringService, interval time.Duration, logger *slog.Logger) *CreditPoller {
	return &CreditPoller{
		creditSvc: creditSvc,
		interval:  interval,
		logger:    logger.With("worker", "credit_poller"),
	}
}

func (w *CreditPoller) Name() string { return "credit_poller" }

func (w *CreditPoller) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.logger.Info("credit poller started", "interval", w.interval)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("credit poller stopped")
			return nil
		case <-ticker.C:
			pollCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			if err := w.creditSvc.PollAllCredits(pollCtx); err != nil {
				w.logger.Warn("credit poll run failed", "error", err)
			}
			cancel()
		}
	}
}
