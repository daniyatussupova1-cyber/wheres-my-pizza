package order

import (
	"database/sql"

	"order-service/internal/entity"
	"order-service/internal/ports"
	"order-service/internal/usecase"
)

type OrderService struct {
	db *sql.DB

	OrderRepo    ports.OrderRepository
	OrderNumRepo ports.OrderNumberGenerate

	rmq ports.Producer
}

func New(db *sql.DB, OrderRepo ports.OrderRepository, orderNumRepo ports.OrderNumberGenerate, rmq ports.Producer) usecase.Service {
	return &OrderService{
		db:           db,
		OrderRepo:    OrderRepo,
		OrderNumRepo: orderNumRepo,
		rmq:          rmq,
	}
}

const (
	dollars100     = 100 * 100
	dollars50      = 50 * 100
	priorityHigh   = 10
	priorityMedium = 5
	priorityLow    = 1
)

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
	case total > dollars100:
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
