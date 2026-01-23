package usecase

import (
	"context"

	"order-service/internal/entity"
)

type Service interface {
	CreateOrder(ctx context.Context, order entity.Order) (entity.Order, error)
}
