package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"order-service/internal/config"
	"order-service/internal/infrastructure/postgres"
	"order-service/internal/infrastructure/rabbitmq"
	"order-service/internal/logger"
	"order-service/internal/usecase/order"

	httphandler "order-service/internal/handler/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	flag.String("mode", "", "Required. Must be set to order-service.")
	flag.Int("port", 8080, "The HTTP port for the API.")
	flag.Int("max-concurrent", 50, "Maximum number of concurrent orders to process.")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)

	log.Info("service_started")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("init storage error", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}
	log.Info("Connected to postgres", slog.Any("action", "db_connected"))

	url := fmt.Sprintf("amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port)

	rmq, err := rabbitmq.New(url, log)
	if err != nil {
		log.Error("field to create producer", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}
	log.Info("Connected to RabbitMQ", slog.Any("action", "rabbitmq_connected"))

	orderRepository := postgres.NewOrderRepository(db)
	orderNumberRepository := postgres.NewOrderNumberRepository(db)

	// TODO: init service
	srv := order.New(db, orderRepository, orderNumberRepository, rmq)

	// TODO: write handler
	hdl := httphandler.New(log, srv)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := http.Server{
		Handler:      hdl.Router(),
		Addr:         addr,
		IdleTimeout:  cfg.IdleTimeout,
		WriteTimeout: cfg.WriteTimeout,
		ReadTimeout:  cfg.ReadTimeout,
	}

	// TODO: add gracefull shutdown
	log.Info("server started", slog.Any("port", cfg.Server.Port), slog.Any("action", "service_started"))
	err = server.ListenAndServe()
	if err != nil {
		log.Error("server error", slog.Any("error", err))
	}
}
