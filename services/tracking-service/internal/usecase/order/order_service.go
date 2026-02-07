package order

import (
	"context"
	"time"

	"tracking-service/internal/entity"
	"tracking-service/internal/ports"
	"tracking-service/internal/usecase"
)

type OrderService struct {
	orderRepository ports.OrderRepository
}

func NewOrderService(repository ports.OrderRepository) usecase.OrderService {
	return &OrderService{
		orderRepository: repository,
	}
}

func (s *OrderService) GetHistory(ctx context.Context, orderNumber string) ([]entity.OrderLogs, error) {
	orders, err := s.orderRepository.GetHistory(ctx, orderNumber)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *OrderService) GetStatus(ctx context.Context, orderNumber string) (entity.Order, error) {
	order, err := s.orderRepository.GetStatus(ctx, orderNumber)
	if err != nil {
		return entity.Order{}, err
	}

	now := time.Now().UTC()
	estimated := now.Add(10 * time.Minute)
	if order.CurrentStatus != entity.OrderStatusReady {
		order.EstimatedCompletion = &estimated
	} else {
		order.EstimatedCompletion = nil
	}

	return order, nil
}
