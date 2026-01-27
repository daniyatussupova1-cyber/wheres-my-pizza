package rabbitmq

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"order-service/internal/entity"
	"order-service/internal/ports"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	url string

	log *slog.Logger

	conn *amqp.Connection
	ch   *amqp.Channel

	mu sync.RWMutex

	closeCh chan *amqp.Error
}

const exchangeName = "orders_topic"

func New(url string, log *slog.Logger) (ports.Producer, error) {
	const op = "infrastructure.rabbitmq.New"
	p := &Producer{
		url: url,
		log: log,
	}

	if err := p.connect(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	go p.reconnect()

	return p, nil
}

func (p *Producer) reconnect() {
	for {
		err, ok := <-p.closeCh
		if !ok {
			return
		}

		if err != nil {
			p.log.Error("rabbitmq connection lost", slog.Any("error", err))
		}

		for {
			if err := p.connect(); err != nil {
				p.log.Error("reconnect failed:", slog.Any("error", err))
				time.Sleep(5 * time.Second)
				continue
			}
			p.log.Info("rabbitmq reconnected")
			break
		}
	}
}

func (p *Producer) connect() error {
	const op = "infrastructure.rabbitmq.connect"

	conn, err := amqp.Dial(p.url)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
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

	p.mu.Lock()
	p.conn = conn
	p.ch = ch
	p.closeCh = make(chan *amqp.Error)
	p.conn.NotifyClose(p.closeCh)
	p.mu.Unlock()

	return nil
}

func (p *Producer) Close() error {
	if p.ch != nil {
		if err := p.ch.Close(); err != nil {
			return err
		}
	}
	if p.conn != nil {
		if err := p.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (p *Producer) PublishToKitchen(ctx context.Context, order_type entity.OrderType, priority int, body []byte) error {
	p.mu.RLock()
	ch := p.ch
	p.mu.RUnlock()
	if ch == nil {
		return fmt.Errorf("rabbitmq channel not ready")
	}
	return ch.PublishWithContext(
		ctx,
		exchangeName,
		fmt.Sprintf("kitchen.%s.%d", order_type, priority),
		true,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
