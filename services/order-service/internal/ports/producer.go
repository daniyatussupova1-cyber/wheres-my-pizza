package ports

import (
	"context"
	"order-service/internal/entity"
)

type Producer interface {
	PublishToKitchen(ctx context.Context, order_type entity.OrderType, priority int, body []byte) error
	Close() error
}
