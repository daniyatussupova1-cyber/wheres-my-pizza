package ports

import (
	"context"
)

type Producer interface {
	PublishToKitchen(ctx context.Context, routingKey string, body []byte) error
	Close() error
}
