package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"order-service/internal/config"
	"order-service/internal/infrastructure/postgres"
	"order-service/internal/infrastructure/rabbitmq"
	"order-service/internal/logger"
)

func main() {
	flag.String("mode", "", "Required. Must be set to order-service.")
	flag.Int("port", 3000, "The HTTP port for the API.")
	flag.Int("max-concurrent", 50, "Maximum number of concurrent orders to process.")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.LoadConfig(configPath)

	log := logger.SetupLogger(cfg.Env)

	log.Info("service_started")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)
	// TODO: init storage: postgres
	repos, err := postgres.New(dsn)
	if err != nil {
		log.Error("init storage error", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}

	_ = repos

	// TODO: init Message Queue Systems: RabbitMQ
	url := fmt.Sprintf("amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port)

	producer, err := rabbitmq.New(url, log)
	if err != nil {
		log.Error("field to create producer", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = producer.PublishToKitchen(ctx, "take_out", 1, []byte("Hello from order service"))
	if err != nil {
		log.Error("field to publish message", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
	}

	log.Info("Everything is work")

	// TODO: init roter

	// TODO: start server
}
