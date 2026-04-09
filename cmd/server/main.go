package main

import (
	"payments-api/internal/handler"
	"payments-api/internal/repository"
	"payments-api/internal/service"
	"payments-api/pkg/config"
	"payments-api/pkg/currency"
	"payments-api/pkg/db"
	"payments-api/pkg/httpserver"
	"payments-api/pkg/logging"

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

	database, err := db.New(db.DatabaseConfig{
		DSN:            cfg.DB.DSN(),
		MigrationsPath: cfg.DB.MigrationsPath,
	}, logger)
	if err != nil {
		logger.Fatal("failed to init db", zap.Error(err))
	}
	defer database.Close()

	currencyClient := currency.NewClient(cfg.CurrencyAPI.BaseURL, cfg.CurrencyAPI.APIKey)

	repos := repository.NewRepository(database, logger)
	svc := service.NewService(repos, currencyClient)
	h := handler.NewPaymentHandler(svc, logger)
	router := handler.NewRouter(h)

	server := httpserver.New(router, httpserver.Config{
		Port: cfg.Server.Port,
	}, logger)

	server.Run()
}

//connStr := "postgres://postgres:postgres@db:5432/payments?sslmode=disable"
