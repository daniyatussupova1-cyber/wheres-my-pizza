package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"kitchen-service/internal/config"
	"kitchen-service/internal/consumer"
	"kitchen-service/internal/entity"
	"kitchen-service/internal/infrastructure/postgres"
	"kitchen-service/internal/infrastructure/rabbitmq"
	"kitchen-service/internal/logger"
	"kitchen-service/internal/usecase/worker"
	"kitchen-service/internal/validate"

	_ "github.com/jackc/pgx/v5/stdlib"
	amqp "github.com/rabbitmq/amqp091-go"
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

	vld := validate.New()
	valid, err := vld.ValidateFlags(*mode, *workerName, *orderType, *heartBeat, *prefetch)
	if !valid || err != nil {
		log.Error("Invalid flags", slog.Any("action", "worker_registration_failed"), slog.Any("error", err))
		os.Exit(1)
	}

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
		log.Error("failed connect to db", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	if err := db.PingContext(ctx); err != nil {
		log.Error("db ping failed", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("connected to db", slog.Any("action", "db_connected"))

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port,
	)
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Error("failed connect to rabbitmq", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}

	producerCh, err := conn.Channel()
	if err != nil {
		conn.Close()
		log.Error("failed to create produser channel", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
	}

	producer, err := rabbitmq.New(conn, producerCh)
	if err != nil {
		log.Error("failed to create producer", slog.Any("error", err))
		os.Exit(1)
	}

	workerRepository := postgres.NewWorkerRepository(db)

	orderRepository := postgres.NewOrderRepository(db)

	service := worker.New(db, workerRepository, orderRepository, producer)

	worker := entity.NewWorker(*workerName, *orderType)

	if err = service.WorkerRegistration(ctx, worker); err != nil {
		log.Error("registration failed", slog.Any("action", "worker_registration_failed"), slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("worker registration", slog.Any("action", "worker_registered"))

	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		service.HeartBeat(ctx, log, time.Second*time.Duration(*heartBeat), worker.Name)
	}()

	consumerCh, err := conn.Channel()
	if err != nil {
		conn.Close()
		log.Error("failed to create consumer channel", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
	}

	consumer, err := consumer.New(log, service, url, *prefetch, conn, consumerCh)
	if err != nil {
		log.Error("failed to create consumer", slog.Any("error", err))
		os.Exit(1)
	}
	log.Info("connected to rabbitmq", slog.Any("action", "rabbitmq_connected"))

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err = consumer.ListenMessage(ctx, &worker); err != nil {
			log.Error(err.Error(), slog.Any("action", "message_processing_failed"), slog.Any("error", err))
			cancel()
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	<-shutdown
	log.Info("shutdown signal received", slog.Any("action", "graceful_shutdown"))

	cancel()

	consumerTag := "kitchen-worker-" + worker.Name
	if err := consumer.Stop(consumerTag); err != nil {
		log.Warn("consumer cancel", slog.Any("err", err))
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		log.Warn("forced shutdown")
	}

	offCtx, cancelOff := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelOff()
	if err := workerRepository.SetOffline(offCtx, *workerName); err != nil {
		log.Error("failed to set offline", slog.Any("error", err))
	}

	// закрываем rabbit
	if err = consumerCh.Close(); err != nil {
		log.Error("consumer channel close error")
	}
	if err = producerCh.Close(); err != nil {
		log.Error("producer channel close error")
	}
	if err = conn.Close(); err != nil {
		log.Error("rabbitmq connection channel close error")
	}

	// закрываем db
	if err = db.Close(); err != nil {
		log.Error("database connection close error")
	}

	log.Info("worker stopped")
}
