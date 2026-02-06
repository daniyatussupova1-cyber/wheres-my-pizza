package rabbitmq

import (
	"context"
	"fmt"
	"sync"

	"kitchen-service/internal/ports"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	conn *amqp.Connection
	ch   *amqp.Channel

	mu sync.RWMutex

	closeCh chan *amqp.Error
	ackCh   chan amqp.Confirmation
}

func New(conn *amqp.Connection, ch *amqp.Channel) (ports.Producer, error) {
	p := Producer{
		conn: conn,
		ch:   ch,
	}

	ch.Confirm(false)
	p.ackCh = ch.NotifyPublish(make(chan amqp.Confirmation, 1))

	if err := p.connect(conn, ch); err != nil {
		return nil, err
	}

	return &p, nil
}

const (
	exchangeName = "notifications_fanout"
)

func (p *Producer) connect(conn *amqp.Connection, ch *amqp.Channel) error {
	const op = "infrastructure.rabbitmq.connect"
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

func (p *Producer) PublishToNotification(ctx context.Context, body []byte) error {
	const op = "infrastructure.rabbitmq.PublishToNotify"
	p.mu.RLock()
	ch := p.ch
	ackCh := p.ackCh
	p.mu.RUnlock()
	if ch == nil {
		return fmt.Errorf("rabbitmq channel not ready")
	}
	if err := ch.PublishWithContext(
		ctx,
		exchangeName,
		"",
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
		},
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	select {
	case c := <-ackCh:
		if !c.Ack {
			return fmt.Errorf("nack from broker")
		}
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}
