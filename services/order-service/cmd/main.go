package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"order-service/internal/config"
	"order-service/internal/infrastructure/postgres"
	"order-service/internal/infrastructure/rabbitmq"
	"order-service/internal/logger"
	"order-service/internal/usecase/order"
	"order-service/internal/usecase/outbox"
	"os"
	"os/signal"
	"syscall"
	"time"

	httphandler "order-service/internal/handler/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	mode := flag.String("mode", "", "Required. Must be set to order-service")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)
	if *mode != "order-service" {
		log.Error("mode must be order-service")
		os.Exit(1)
	}

	log.Info("service_started")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("init storage error", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}
	db.SetMaxOpenConns(200)
	db.SetMaxIdleConns(100)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		log.Error("db ping failed", slog.Any("error", err))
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
	outboxRepository := postgres.NewOutboxRepository(db)

	orderService := order.New(db, log, orderRepository, orderNumberRepository, outboxRepository, rmq)
	outboxService := outbox.NewOutboxService(db, outboxRepository, rmq, log)

	hdl := httphandler.New(log, orderService)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := http.Server{
		Handler:      hdl.Router(),
		Addr:         addr,
		IdleTimeout:  cfg.IdleTimeout,
		WriteTimeout: cfg.WriteTimeout,
		ReadTimeout:  cfg.ReadTimeout,
	}

	outboxCtx, outboxCancel := context.WithCancel(context.Background())
	go outboxService.OutboxWorker(outboxCtx)

	go func() {
		log.Info("server started", slog.Any("port", cfg.Server.Port), slog.Any("action", "service_started"))
		if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", slog.Any("error", err))
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	<-shutdown
	log.Info("shutdown signal received")

	outboxCancel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Error("shutdown error", slog.Any("error", err))
	}

	if err := rmq.Close(); err != nil {
		log.Error("rabbit close error", slog.Any("error", err))
	}

	if err := db.Close(); err != nil {
		log.Error("db close error", slog.Any("error", err))
	}

	log.Info("Server exited cleanly")
}
