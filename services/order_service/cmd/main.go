package main

import (
	"fmt"
	"log/slog"
	"os"

	"wheres-my-pizza/internal/config"
	"wheres-my-pizza/internal/infrastructure/postgres"
	"wheres-my-pizza/internal/logger"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.LoadConfig(configPath)

	log := logger.SetupLogger(cfg.Env)

	log.Info("service_started")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)
	// TODO: init storage: postgres
	repos, err := postgres.New(dsn)
	if err != nil {
		log.Error("init storage error", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
	}

	_ = repos

	// TODO: init Message Queue Systems: RabbitMQ

	// TODO: init roter

	// TODO: start server
}
