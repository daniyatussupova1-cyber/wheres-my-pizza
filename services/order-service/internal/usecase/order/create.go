package order

import (
	"order-service/internal/ports"
	"order-service/internal/usecase"
)

type OrderService struct {
	repo ports.OrderRepository
}

func New(repo ports.OrderRepository) usecase.Service {
	return &OrderService{
		repo: repo,
	}
}

func (s *OrderService) CreateOrder() {
}
