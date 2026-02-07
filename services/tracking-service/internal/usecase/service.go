package usecase

import (
	"context"

	"tracking-service/internal/entity"
)

type Service struct {
	OrderService
	WorkerService
}

func NewService(orderService OrderService, workerService WorkerService) *Service {
	return &Service{
		OrderService:  orderService,
		WorkerService: workerService,
	}
}

type OrderService interface {
	GetHistory(ctx context.Context, orderNumber string) ([]entity.OrderLogs, error)
	GetStatus(ctx context.Context, orderNumber string) (entity.Order, error)
}

type WorkerService interface {
	GetAllWorkers(ctx context.Context) ([]entity.KitchenWorker, error)
}
