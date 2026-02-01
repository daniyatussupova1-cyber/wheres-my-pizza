package consumer

import (
	"fmt"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	log *slog.Logger
}

func New(log *slog.Logger) *Consumer {
	return &Consumer{
		log: log,
	}
}

const (
	exchangeName = "orders_topic"
	queueName    = ""
)

func (c *Consumer) ListenMessage(url string) error {
	const op = "consumer.ListenMessage"

	conn, err := amqp.Dial(url)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = ch.ExchangeDeclare(
		exchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	queue, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		true,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = ch.QueueBind(
		queueName,
		"kitchen.*.*",
		exchangeName,
		false,
		nil,
	); err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	msgs, err := ch.Consume(
		queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	for msg := range msgs {
		c.log.Debug("Send message", slog.Any("message", msg))
	}

	c.log.Debug("Worker Stopped")

	return nil
}

func rmqMessageToEntity(body []byte) {
	// json.Unmarshal(body)
}
