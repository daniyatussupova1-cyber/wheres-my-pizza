package usecase

import (
	"context"
	"order-service/internal/entity"
)

type OrderService interface {
	CreateOrder(ctx context.Context, order entity.Order) (entity.Order, error)
}

type OutboxService interface {
	OutboxWorker(ctx context.Context)
}

// type Service interface {
// 	OrderService
// 	OutboxService
// }
// func NewService(orderService OrderService, outboxService OutboxService) Service {

// }
