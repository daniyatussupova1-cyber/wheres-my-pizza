package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"tracking-service/internal/config"
	"tracking-service/internal/infrastructure/postgres"
	"tracking-service/internal/logger"
	"tracking-service/internal/usecase"
	"tracking-service/internal/usecase/order"
	"tracking-service/internal/usecase/worker"

	httphandler "tracking-service/internal/handler/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	mode := flag.String("mode", "", "Required, tracking-service")

	port := flag.Int("port", 3002, "HTTP port for api")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")

	cfg := config.MustLoad(configPath)

	_ = port

	log := logger.SetupLogger(cfg.Env)

	if *mode != "tracking-service" {
		log.Error("mode must be tracking-service")
		os.Exit(1)
	}

	// TODO: Init storage: postgres
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", cfg.PostgresConfig.User, cfg.PostgresConfig.Pass, cfg.PostgresConfig.Host, cfg.PostgresConfig.Port, cfg.PostgresConfig.DB)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Error("failed connect to db", slog.Any("action", "db_connection_failed"), slog.Any("error", err))
		os.Exit(1)
	}

	baseCtx, stop := context.WithCancel(context.Background())
	defer stop()

	if err := db.PingContext(baseCtx); err != nil {
		log.Error("db ping failed", slog.Any("error", err))
		os.Exit(1)
	}

	orderRepository := postgres.NewOrderRepository(db)
	workerRepository := postgres.NewWorkerRepository(db)

	workerService := worker.NewOrderService(workerRepository)
	orderService := order.NewOrderService(orderRepository)

	service := usecase.NewService(orderService, workerService)

	// TODO: Init router: net/http
	handler := httphandler.New(log, *service)

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := http.Server{
		Handler:      handler.Router(),
		Addr:         addr,
		IdleTimeout:  cfg.IdleTimeout,
		WriteTimeout: cfg.WriteTimeout,
		ReadTimeout:  cfg.ReadTimeout,
	}

	go func() {
		log.Info("server started", slog.Any("port", cfg.Server.Port))

		if e := server.ListenAndServe(); e != nil && e != http.ErrServerClosed {
			log.Error("server error", slog.Any("error", e))
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(shutdown)

	<-shutdown
	log.Info("shutdown signal received")

	stop() // остановка фоновых процессов

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", slog.Any("error", err))
	}

	if err := db.Close(); err != nil {
		log.Error("db close error", slog.Any("error", err))
	}

	log.Info("server exited cleanly")
}
