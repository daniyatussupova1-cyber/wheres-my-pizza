package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"kitchen-service/internal/config"
	"kitchen-service/internal/consumer"
	"kitchen-service/internal/entity"
	"kitchen-service/internal/infrastructure/postgres"
	"kitchen-service/internal/logger"
	"kitchen-service/internal/usecase/worker"
	"kitchen-service/internal/validate"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	mode := flag.String("mode", "", "Required, kitchen-worker")
	workerName := flag.String("worker-name", "", "Required, Worker name")
	orderType := flag.String("order-types", "dine_in, takeout, delivery", "Which types of orders aggreagate this worker (dine_in, takeout, delivery)")

	heartBeat := flag.Int("heartbeat-interval", 30, "Interval in seconds between set heartbeat")
	prefetch := flag.Int("prefetch", 1, "Prefetch value for RabbitMQ")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")
	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.PostgresConfig.User,
		cfg.PostgresConfig.Password,
		cfg.PostgresConfig.Host,
		cfg.PostgresConfig.Port,
		cfg.PostgresConfig.Db,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("faield connect to db", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	if err := db.PingContext(ctx); err != nil {
		log.Error("db ping failed", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("connected to db", slog.Any("action", "db_connected"))

	vld := validate.New()
	valid, err := vld.ValidateFlags(*mode, *workerName, *orderType, *heartBeat, *prefetch)
	if !valid || err != nil {
		log.Error("Invalid flags", slog.Any("action", "worker_registration_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	workerRepository := postgres.NewWorkerRepository(db)

	orderRepository := postgres.NewOrderRepository(db)

	srv := worker.New(db, workerRepository, orderRepository)

	worker := entity.NewWorker(*workerName, *orderType)

	if err = srv.WorkerRegistration(ctx, worker); err != nil {
		log.Error("registration faield", slog.Any("action", "worker_registration_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port,
	)
	consumer, err := consumer.New(log, srv, url, *prefetch)
	if err != nil {
		log.Error("field to create consumer", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("connected to rabbitmq", slog.Any("action", "rabbitmq_connected"))

	if err = consumer.ListenMessage(ctx, *orderType); err != nil {
		log.Error(err.Error(), slog.Any("action", "message_processing_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("Worker started")
}
