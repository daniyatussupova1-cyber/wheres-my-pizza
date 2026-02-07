package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"notification-service/internal/config"
	"notification-service/internal/consumer"
	"notification-service/internal/logger"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	mode := flag.String("mode", "", "Required, notification-subscriber")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")
	cfg := config.MustLoad(configPath)

	log := logger.SetupLogger(cfg.Env)

	if *mode != "notification-subscriber" {
		log.Error("mode must be notification-subscriber")
		os.Exit(1)
	}

	url := fmt.Sprintf(
		"amqp://%s:%s@%s:%d/",
		cfg.RabbitMQ.User, cfg.RabbitMQ.Pass, cfg.RabbitMQ.Host, cfg.RabbitMQ.Port,
	)
	conn, err := amqp.Dial(url)
	if err != nil {
		log.Error("failed connect to rabbitmq", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
		os.Exit(1)
	}

	notifyCh, err := conn.Channel()
	if err != nil {
		conn.Close()
		log.Error("failed to create notify channel", slog.Any("error", err))
	}

	consumer, err := consumer.New(log, url, 1, notifyCh)
	if err != nil {
		log.Error("failed to create consumer", slog.Any("error", err))
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())

	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err = consumer.ListenMessage(ctx); err != nil {
			log.Error(err.Error(), slog.Any("action", "message_processing_failed"), slog.Any("error", err))
			cancel()
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	<-shutdown
	log.Info("shutdown signal received", slog.Any("action", "graceful_shutdown"))

	cancel()

	consumerTag := "notify"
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

	// закрываем rabbit

	if err = notifyCh.Close(); err != nil {
		log.Error("producer channel close error")
	}
	if err = conn.Close(); err != nil {
		log.Error("rabbitmq connection channel close error")
	}

	log.Info("service stopped")
}
