package worker

import (
	"context"
	"log/slog"
	"time"
	"unified_sms_gateway/internal/service"
)

type HealthPoller struct {
	healthSvc service.ProviderHealthService
	interval  time.Duration
	timeout   time.Duration
	logger    *slog.Logger
}

func NewHealthPoller(healthSvc service.ProviderHealthService, interval, timeout time.Duration, logger *slog.Logger) *HealthPoller {
	return &HealthPoller{
		healthSvc: healthSvc,
		interval:  interval,
		timeout:   timeout,
		logger:    logger.With("worker", "health_poller"),
	}
}

func (w *HealthPoller) Name() string { return "health_poller" }

func (w *HealthPoller) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.logger.Info("health poller started", "interval", w.interval)
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("health poller stopped")
			return nil
		case <-ticker.C:
			runCtx, cancel := context.WithTimeout(ctx, w.timeout)
			if err := w.healthSvc.RunChecks(runCtx); err != nil {
				w.logger.Warn("health check run failed", "error", err)
			}
			cancel()
		}
	}
}
