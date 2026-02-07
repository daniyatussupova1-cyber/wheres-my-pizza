package ports

import (
	"context"
	"tracking-service/internal/entity"
)

type OrderRepository interface {
	GetHistory(ctx context.Context, orderNumber string) ([]entity.OrderLogs, error)
	GetStatus(ctx context.Context, orderNumber string) (entity.Order, error)
}
