package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"

	"kitchen-service/internal/config"
	"kitchen-service/internal/consumer"
	"kitchen-service/internal/logger"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Password, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.Db)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("db_connection_failed", slog.Any("error", err))
		os.Exit(1)
	}

	_ = db

	// TODO: check worker in db

	consumer := consumer.New(log)

	url := fmt.Sprintf("amqp://%s:%s@%s:%d/", cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port)
	if err = consumer.ListenMessage(url); err != nil {
		log.Error("field connect to rabbitmq", slog.Any("error", err), slog.Any("action", "message_processing_failed"))
		os.Exit(1)
	}

	log.Info("Worker started")
}
