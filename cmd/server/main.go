package main

import (
	"payments-api/internal/handler"
	"payments-api/internal/repository"
	"payments-api/internal/service"
	"payments-api/pkg/config"
	"payments-api/pkg/currency"
	"payments-api/pkg/db"
	"payments-api/pkg/httpserver"
	"payments-api/pkg/kafka"
	"payments-api/pkg/logging"
	"time"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger, err := logging.New(cfg.Log.Level)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Infow("config loaded")

	database, err := db.New(db.DatabaseConfig{
		DSN:            cfg.DB.DSN(),
		MigrationsPath: cfg.DB.MigrationsPath,
	}, logger)
	if err != nil {
		logger.Fatal("failed to init db", zap.Error(err))
	}
	defer database.Close()

	logger.Infow("database initialized")

	currencyClient := currency.NewClient(
		cfg.CurrencyAPI.BaseURL,
		cfg.CurrencyAPI.APIKey,
		logger,
	)

	logger.Infow("currency client initialized")

	kafkaCfg := kafka.NewKafkaConfig()
	var producer *kafka.Producer
	for i := 0; i <= 10; i++ {
		producer, err = kafka.NewProducer(
			cfg.Kafka.Brokers,
			kafkaCfg,
			logger,
		)

		if err != nil {
			break
		}

		logger.Warnw("failed to create kafka producer, retrying",
			"attempt", i,
			"error", err,
		)

		time.Sleep(time.Second * 3)
	}

	if err != nil {
		logger.Fatal("failed to create kafka producer", zap.Error(err))
	}
	defer producer.Close()
	logger.Infow("kafka producer initialized")

	repos := repository.NewRepository(database, logger)
	svc := service.NewService(repos, currencyClient, logger)

	relay := service.NewRelayService(
		repos.Payment,
		producer,
		5,
		logger,
	)
	relay.StartWorkers(5)
	logger.Infow("relay workers started", "count", 5)

	h := handler.NewPaymentHandler(svc, logger)
	router := handler.NewRouter(h)

	server := httpserver.New(router, httpserver.Config{
		Port: cfg.Server.Port,
	}, logger)

	logger.Infow("http server starting", "port", cfg.Server.Port)

	server.Run()
}
