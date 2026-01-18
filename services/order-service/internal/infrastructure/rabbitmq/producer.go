package rabbitmq

import (
	"context"
	"fmt"
	"log/slog"
	"order-service/internal/ports"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	url string

	log *slog.Logger

	conn *amqp.Connection
	ch   *amqp.Channel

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

	go p.reconnectLoop()

	return p, nil
}

func (p *Producer) reconnectLoop() {
	for err := range p.closeCh {
		if err != nil {
			p.log.Error("rabbitmq connection lost, reconnecting...")
		}

		for {
			if err := p.connect(); err != nil {
				p.log.Error("reconnect failed: ", slog.Attr{Key: "error", Value: slog.StringValue(err.Error())})
				time.Sleep(5 * time.Second)
				continue
			}

			p.log.Debug("rabbitmq reconnected")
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

	err = ch.ExchangeDeclare(
		exchangeName,
		"topic",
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

	p.conn = conn
	p.ch = ch
	p.closeCh = make(chan *amqp.Error)

	p.conn.NotifyClose(p.closeCh)

	return nil
}

func (p *Producer) Close() error {
	if p.ch != nil {
		err := p.ch.Close()
		if err != nil {
			return err
		}
	}
	if p.conn != nil {
		err := p.conn.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Producer) PublishToKitchen(ctx context.Context, order_type string, priority int, body []byte) error {
	if p.ch == nil {
		return fmt.Errorf("rabbitmq channel not ready")
	}
	return p.ch.PublishWithContext(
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
