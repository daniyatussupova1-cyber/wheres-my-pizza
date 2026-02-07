package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	url      string
	prefetch int

	log *slog.Logger

	// conn  *amqp.Connection
	ch    *amqp.Channel
	queue amqp.Queue

	mu sync.RWMutex

	// closeCh chan *amqp.Error
}

func New(log *slog.Logger, url string, prefetchCount int, ch *amqp.Channel) (*Consumer, error) {
	const op = "consumer.New"
	c := &Consumer{
		url:      url,
		log:      log,
		prefetch: prefetchCount,
	}

	if err := c.connect(ch); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	// go c.reconnect()

	return c, nil
}

const (
	exchangeName = "notifications_fanout"
	queueName    = "notifications_queue"
)

func (c *Consumer) connect(ch *amqp.Channel) error {
	const op = "infrastructure.rabbitmq.connect"

	if err := ch.Qos(
		c.prefetch,
		0,
		false,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := ch.ExchangeDeclare(
		exchangeName,
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		ch.Close()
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

		return fmt.Errorf("%s: %w", op, err)
	}

	if err = ch.QueueBind(
		queueName,
		"",
		exchangeName,
		false,
		nil,
	); err != nil {
		ch.Close()

		return fmt.Errorf("%s: %w", op, err)
	}

	c.mu.Lock()
	// c.conn = conn
	c.ch = ch
	c.queue = queue
	// c.closeCh = make(chan *amqp.Error, 1)
	// c.conn.NotifyClose(c.closeCh)
	// c.ch.NotifyClose(c.closeCh)
	c.mu.Unlock()

	return nil
}

//	func (c *Consumer) reconnect() {
//		for {
//			for {
//				if err := c.connect(); err != nil {
//					c.log.Error("reconnect failed:", slog.Any("error", err))
//					time.Sleep(5 * time.Second)
//					continue
//				}
//				c.log.Info("rabbitmq reconnected")
//				break
//			}
//		}
//	}
func (c *Consumer) Stop(consumerTag string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.ch != nil {
		return c.ch.Cancel(consumerTag, false)
	}
	return nil
}

func (c *Consumer) ListenMessage(ctx context.Context) error {
	const op = "consumer.ListenMessage"
	c.mu.RLock()
	ch := c.ch
	c.mu.RUnlock()
	if ch == nil {
		return fmt.Errorf("rabbitmq channel not ready")
	}
	consumerTag := "notify"

	msgs, err := ch.ConsumeWithContext(
		ctx,
		c.queue.Name,
		consumerTag,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	var wg sync.WaitGroup
	for {
		select {
		case <-ctx.Done():
			c.log.Info("shutting down, waiting inflight")
			wg.Wait()
			return nil

		case msg, ok := <-msgs:
			if !ok {
				wg.Wait()
				return nil
			}

			wg.Add(1)

			go func(m amqp.Delivery) {
				defer wg.Done()

				defer func() {
					if r := recover(); r != nil {
						c.log.Error("panic recovered", slog.Any("panic", r))
						_ = m.Nack(false, true)
					}
				}()

				if err := c.handleMessage(m); err != nil {
					c.log.Error("handle message error", slog.Any("action", "message_processing_failed"))
					_ = m.Nack(false, true)
					return
				}

				_ = m.Ack(false)
			}(msg)
		}
	}
}

// func (c *Consumer) Close() error {
// 	const op = "consumer.Close"
// 	if c.ch != nil {
// 		if err := c.ch.Close(); err != nil {
// 			return fmt.Errorf("%s: %w", op, err)
// 		}
// 	}
// 	if c.conn != nil {
// 		if err := c.conn.Close(); err != nil {
// 			return fmt.Errorf("%s: %w", op, err)
// 		}
// 	}
// 	return nil
// }

func (c *Consumer) handleMessage(msg amqp.Delivery) error {
	var dto MessageToNotification
	err := json.Unmarshal(msg.Body, &dto)
	if err != nil {
		return fmt.Errorf("unmarshal error: %w", err)
	}

	fmt.Printf(
		"Notification for order %s: Status changed from '%s' to '%s' by %s.\n",
		dto.OrderNumber,
		dto.OldStatus,
		dto.NewStatus,
		dto.ChangedBy,
	)

	return nil
}

type MessageToNotification struct {
	OrderNumber         string    `json:"order_number"`
	OldStatus           string    `json:"old_status"`
	NewStatus           string    `json:"new_status"`
	ChangedBy           string    `json:"changed_by"`
	Timestamp           time.Time `json:"timestamp"`
	EstimatedCompletion time.Time `json:"estimated_completion"`
}
