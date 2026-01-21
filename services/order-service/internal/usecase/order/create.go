package order

import (
	"order-service/internal/entity"
	"order-service/internal/ports"
	"order-service/internal/usecase"
)

type OrderService struct {
	repo ports.OrderRepository
	rmq  ports.Producer
}

func New(repo ports.OrderRepository, rmq ports.Producer) usecase.Service {
	return &OrderService{
		repo: repo,
		rmq:  rmq,
	}
}

func (s *OrderService) CalculateTotalAmount(items []entity.Item) int64 {
	var total int64 = 0
	for _, item := range items {
		total += int64(item.Quantity) * item.Price
	}
	return total
}

func (s *OrderService) SetPriority(total int64) int {
	priority := 0
	switch {
	case total > 100*100:
		priority = 10
	case total > 50*100:
		priority = 5
	default:
		priority = 1
	}
	return priority
}

func (s *OrderService) GenerateOrderNumber() string {
	return ""
}

func (s *OrderService) CreateOrder(order entity.Order) (entity.Order, error) {
	total := s.CalculateTotalAmount(order.Items)

	priority := s.SetPriority(total)

	orderNumber := s.GenerateOrderNumber()

	order.Number = orderNumber
	order.TotalAmount = total
	order.Priority = priority

	return order, nil
}
