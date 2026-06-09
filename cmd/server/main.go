package main

import (
	"context"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"

	"payments-api/internal/handler"
	"payments-api/internal/repository"
	"payments-api/internal/service"
	"payments-api/internal/storage"
	"payments-api/pkg/config"
	"payments-api/pkg/currency"
	"payments-api/pkg/db"
	"payments-api/pkg/httpserver"
	"payments-api/pkg/kafka"
	"payments-api/pkg/logging"
	"payments-api/pkg/metrics"
)

const shutdownTimeout = 15 * time.Second

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger, err := logging.New(cfg.Log.Level)
	if err != nil {
		panic(err)
	}
	defer func() { _ = logger.Sync() }()

	logger.Infow("config loaded")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	paymentCache := storage.NewRedisPaymentCache(
		cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB, cfg.Cache.PaymentTTL, logger,
	)
	logger.Infow("cache initialized")

	database, err := db.New(db.DatabaseConfig{
		DSN:            cfg.DB.DSN(),
		MigrationsPath: cfg.DB.MigrationsPath,
	}, logger)
	if err != nil {
		logger.Fatal("failed to init db", zap.Error(err))
	}
	logger.Infow("database initialized")

	currencyClient := currency.NewClient(cfg.CurrencyAPI.BaseURL, cfg.CurrencyAPI.APIKey, logger)
	logger.Infow("currency client initialized")

	kafkaCfg := kafka.NewKafkaConfig()
	var producer *kafka.Producer
	for i := 1; i <= 10; i++ {
		producer, err = kafka.NewProducer(cfg.Kafka.Brokers, kafkaCfg, logger)
		if err == nil {
			break
		}
		logger.Warnw("failed to create kafka producer, retrying", "attempt", i, "error", err)
		time.Sleep(5 * time.Second)
	}
	if err != nil {
		logger.Fatal("failed to create kafka producer", zap.Error(err))
	}
	logger.Infow("kafka producer initialized")

	repos := repository.NewRepository(database, logger)
	svc := service.NewService(repos, paymentCache, currencyClient, logger)

	relay := service.NewRelayService(repos.Payment, producer, cfg.RelayService.MaxRetries, logger)

	var wg sync.WaitGroup
	relay.StartWorkers(ctx, &wg, cfg.RelayService.Workers)
	logger.Infow("relay workers started", "count", cfg.RelayService.Workers)

	metrics.Init()

	h := handler.NewPaymentHandler(svc, logger)
	router := handler.NewRouter(h)

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.Handle("/", httpserver.MetricsMiddleware(router))

	server := httpserver.New(mux, httpserver.Config{Port: cfg.Server.Port}, logger)
	logger.Infow("http server starting", "port", cfg.Server.Port)
	serverErr := server.Start()

	select {
	case err := <-serverErr:
		logger.Errorw("http server failed", "error", err)
	case <-ctx.Done():
		logger.Infow("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Errorw("http shutdown error", "error", err)
	} else {
		logger.Infow("http server stopped gracefully")
	}

	stop()
	workersDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(workersDone)
	}()
	select {
	case <-workersDone:
		logger.Infow("relay workers stopped")
	case <-shutdownCtx.Done():
		logger.Warnw("timeout waiting for relay workers")
	}

	if err := producer.Close(); err != nil {
		logger.Errorw("kafka producer close error", "error", err)
	}
	if err := paymentCache.Close(); err != nil {
		logger.Errorw("redis close error", "error", err)
	}
	if err := database.Close(); err != nil {
		logger.Errorw("database close error", "error", err)
	}

	logger.Infow("shutdown complete")
}
