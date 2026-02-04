package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"kitchen-service/internal/entity"
	"kitchen-service/internal/usecase"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	url      string
	prefetch int

	srv usecase.Service

	log *slog.Logger

	conn  *amqp.Connection
	ch    *amqp.Channel
	queue amqp.Queue

	mu sync.RWMutex

	// closeCh chan *amqp.Error
}

func New(log *slog.Logger, service usecase.Service, url string, prefetchCount int) (*Consumer, error) {
	const op = "consumer.New"
	c := &Consumer{
		url:      url,
		log:      log,
		prefetch: prefetchCount,
		srv:      service,
	}

	if err := c.connect(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// go c.reconnect()

	return c, nil
}

const (
	exchangeName = "orders_topic"
	queueName    = "kitchen_queue"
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
		false,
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
	// c.closeCh = make(chan *amqp.Error, 1)
	// c.conn.NotifyClose(c.closeCh)
	// c.ch.NotifyClose(c.closeCh)
	c.mu.Unlock()

	return nil
}

// func (c *Consumer) reconnect() {
// 	for {
// 		for {
// 			if err := c.connect(); err != nil {
// 				c.log.Error("reconnect failed:", slog.Any("error", err))
// 				time.Sleep(5 * time.Second)
// 				continue
// 			}
// 			c.log.Info("rabbitmq reconnected")
// 			break
// 		}
// 	}
// }

func (c *Consumer) ListenMessage(ctx context.Context, worker *entity.KitchenWorker) error {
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

		// case err := <-c.closeCh:
		// 	if err != nil {
		// 		c.log.Error("rabbitmq connection closed", slog.Any("error", err))
		// 	}
		// 	return c.Close()

		case msg, ok := <-msgs:
			if !ok {
				c.log.Error("rabbitmq connection closed")
				return c.Close()
			}

			if err := c.handleMessage(ctx, msg, worker); err != nil {
				c.log.Error("handle message error", slog.Any("error", err))

				if err := msg.Nack(false, true); err != nil {
					return fmt.Errorf("%s: %w", op, err)
				}

				continue
			}

			if err := msg.Ack(false); err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}

		}
	}
}

func (c *Consumer) Close() error {
	const op = "consumer.Close"
	if c.ch != nil {
		if err := c.ch.Close(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if c.conn != nil {
		if err := c.conn.Close(); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	return nil
}

func (c *Consumer) handleMessage(ctx context.Context, msg amqp.Delivery, worker *entity.KitchenWorker) error {
	var dto DTO
	err := json.Unmarshal(msg.Body, &dto)
	if err != nil {
		return fmt.Errorf("unmarshal error: %w", err)
	}

	order := mapperDto(dto)

	err = c.srv.HandleMessage(ctx, *worker, order)
	if err != nil {
		return err
	}

	return nil
}

func mapperDto(dto DTO) entity.Order {
	return entity.NewOrder(dto.OrderNumber, dto.Type)
}

type DTO struct {
	OrderNumber  string `json:"order_number"`
	CustomerName string `json:"customer_name"`
	Type         string `json:"order_type"`

	TableNumber     *int    `json:"table_number"`
	DeliveryAddress *string `json:"delivery_address"`

	Items []Item `json:"items"`

	TotalAmount int64 `json:"total_amount"`

	Priority int `json:"priority"`
}

type Item struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Price    int64  `json:"price"`
}
