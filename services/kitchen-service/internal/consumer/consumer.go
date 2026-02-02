package consumer

import (
	"context"
	"fmt"
	"kitchen-service/internal/entity"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	url      string
	prefetch int

	log *slog.Logger

	conn  *amqp.Connection
	ch    *amqp.Channel
	queue amqp.Queue

	mu sync.RWMutex

	closeCh chan *amqp.Error
}

func New(log *slog.Logger, url string, prefetchCount int) (*Consumer, error) {
	const op = "consumer.New"
	c := &Consumer{
		url:      url,
		log:      log,
		prefetch: prefetchCount,
	}

	if err := c.connect(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	go c.reconnect()

	return c, nil
}

const (
	exchangeName = "orders_topic"
	queueName    = ""
)

func (c *Consumer) connect() error {
	const op = "infrastructure.rabbitmq.connect"

	conn, err := amqp.Dial(c.url)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return fmt.Errorf("%s: %w", op, err)
	}

	if err = ch.Qos(
		c.prefetch,
		0,
		false,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := ch.ExchangeDeclare(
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

	c.mu.Lock()
	c.conn = conn
	c.ch = ch
	c.queue = queue
	c.closeCh = make(chan *amqp.Error)
	c.conn.NotifyClose(c.closeCh)
	c.mu.Unlock()

	return nil
}

func (c *Consumer) reconnect() {
	for {
		err, ok := <-c.closeCh
		if !ok {
			return
		}

		if err != nil {
			c.log.Error("rabbitmq connection lost", slog.Any("error", err))
		}

		for {
			if err := c.connect(); err != nil {
				c.log.Error("reconnect failed:", slog.Any("error", err))
				time.Sleep(5 * time.Second)
				continue
			}
			c.log.Info("rabbitmq reconnected")
			break
		}
	}
}

func (c *Consumer) ListenMessage(ctx context.Context) error {
	const op = "consumer.ListenMessage"
	c.mu.RLock()
	ch := c.ch
	c.mu.RUnlock()
	if ch == nil {
		return fmt.Errorf("rabbitmq channel not ready")
	}
	msgs, err := ch.ConsumeWithContext(
		ctx,
		c.queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	for {
		select {
		case <-ctx.Done():
			c.log.Info("Worker shutting down")

			return c.Close()

		case msg, ok := <-msgs:
			if !ok {
				c.log.Debug("message channel is close")
			}

			worker := rmqMessageToEntity(msg.Body)

			_ = worker
		}
	}

}

func (c *Consumer) Close() error {
	if c.ch != nil {
		if err := c.ch.Close(); err != nil {
			return err
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}

func rmqMessageToEntity(body []byte) entity.KitchenWorker {
	// json.Unmarshal(body)
	return entity.KitchenWorker{}
}
