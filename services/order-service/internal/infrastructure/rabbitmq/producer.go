package rabbitmq

import (
	"context"
	"fmt"

	"order-service/internal/ports"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Producer struct {
	ch *amqp.Channel
}

const exchangeName = "orders_topic"

func New(conn *amqp.Connection) (ports.Producer, error) {
	const op = "infrastructure.rabbitmq.New"

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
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
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Producer{
		ch: ch,
	}, nil
}

func (p *Producer) PublishToKitchen(ctx context.Context, order_type string, priority int, body []byte) error {
	return p.ch.PublishWithContext(
		ctx,
		exchangeName,
		fmt.Sprintf("kitchen.%s.%d", order_type, priority),
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}
