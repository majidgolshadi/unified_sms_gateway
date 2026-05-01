package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"unified_sms_gateway/internal/config"
	"unified_sms_gateway/internal/crypto"
	"unified_sms_gateway/internal/observability"
	"unified_sms_gateway/internal/platform"
	"unified_sms_gateway/internal/provider"
	credrepo "unified_sms_gateway/internal/repository/postgres"
	rediscache "unified_sms_gateway/internal/repository/redis"
	credentialsvc "unified_sms_gateway/internal/service/credential"
	creditsvc "unified_sms_gateway/internal/service/credit"
	deliverysvc "unified_sms_gateway/internal/service/delivery"
	healthsvc "unified_sms_gateway/internal/service/health"
	notificationsvc "unified_sms_gateway/internal/service/notification"
	"unified_sms_gateway/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "error", err)
		os.Exit(1)
	}

	logger := observability.NewLogger(cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := platform.NewPostgresPool(ctx, cfg.Postgres)
	if err != nil {
		logger.Error("postgres connect failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	redisClient, err := platform.NewRedisClient(ctx, cfg.Redis)
	if err != nil {
		logger.Error("redis connect failed", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	httpClient := platform.NewHTTPClient()

	cryptoSvc, err := crypto.NewService(cfg.Crypto.CredentialEncryptionKey)
	if err != nil {
		logger.Error("crypto init failed", "error", err)
		os.Exit(1)
	}

	// Repositories
	tenantRepo := credrepo.NewTenantRepo(db)
	credRepo := credrepo.NewProviderCredentialRepo(db)
	msgRepo := credrepo.NewMessageRepo(db)
	deliveryEventRepo := credrepo.NewDeliveryEventRepo(db)
	creditRepo := credrepo.NewCreditRepo(db)

	// Caches
	healthCache := rediscache.NewHealthCache(redisClient)
	creditCache := rediscache.NewCreditCache(redisClient)

	// Services
	credSvc := credentialsvc.New(credRepo, cryptoSvc)
	registry := provider.NewRegistry(credSvc, httpClient, logger)
	notifSvc := notificationsvc.New(cfg.SMTP, httpClient, logger)

	healthService := healthsvc.New(tenantRepo, credRepo, registry, healthCache, logger)
	creditService := creditsvc.New(tenantRepo, credRepo, creditRepo, creditCache, registry, notifSvc, logger)
	deliveryService := deliverysvc.New(msgRepo, deliveryEventRepo, registry, logger)

	workers := []worker.Worker{
		worker.NewHealthPoller(healthService, cfg.Workers.HealthCheckInterval, cfg.Workers.HealthCheckTimeout, logger),
		worker.NewCreditPoller(creditService, cfg.Workers.CreditPollInterval, logger),
		worker.NewDeliveryTracker(deliveryService, cfg.Workers.DeliveryPollInterval, logger),
	}

	logger.Info("starting USOP worker process", "workers", len(workers))

	if err := worker.RunAll(ctx, workers); err != nil {
		logger.Error("worker exited with error", "error", err)
		os.Exit(1)
	}

	logger.Info("worker process stopped cleanly")
}
