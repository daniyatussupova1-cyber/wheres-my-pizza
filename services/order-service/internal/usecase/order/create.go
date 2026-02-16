package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"order-service/internal/entity"
	"order-service/internal/ports"
	"order-service/internal/usecase"
	"time"
)

type OrderService struct {
	db *sql.DB

	log *slog.Logger

	OrderRepo    ports.OrderRepository
	OrderNumRepo ports.OrderNumberGenerate
	OutboxRepo   ports.OutboxRepository

	rmq ports.Producer
}

func New(db *sql.DB, log *slog.Logger, OrderRepo ports.OrderRepository, orderNumRepo ports.OrderNumberGenerate, outboxRepo ports.OutboxRepository, rmq ports.Producer) usecase.OrderService {
	return &OrderService{
		db:           db,
		log:          log,
		OrderRepo:    OrderRepo,
		OrderNumRepo: orderNumRepo,
		OutboxRepo:   outboxRepo,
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

// func (s *OrderService) GenerateOrderNumber() string {
// 	return "ORD_YYYYMMDD_NNN"
// }

func (s *OrderService) CreateOrder(ctx context.Context, order entity.Order) (entity.Order, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return entity.Order{}, err
	}
	defer tx.Rollback()

	orderNumber, err := s.OrderNumRepo.Generate(ctx, tx)
	if err != nil {
		return entity.Order{}, err
	}

	total := s.CalculateTotalAmount(order.Items)

	priority := s.SetPriority(total)

	order.Number = orderNumber
	order.TotalAmount = total
	order.Priority = priority

	orderId, err := s.OrderRepo.SaveOrder(ctx, tx, &order)
	if err != nil {
		return entity.Order{}, err
	}

	_ = orderId

	for _, item := range order.Items {
		if err = s.OrderRepo.SaveItems(ctx, tx, orderId, &item); err != nil {
			return entity.Order{}, err
		}
	}

	if err = s.OrderRepo.SaveStatusLog(ctx, tx, orderId, order.Status); err != nil {
		return entity.Order{}, err
	}

	msg := orderToMessage(order)

	body, err := json.Marshal(msg)
	if err != nil {
		return entity.Order{}, err
	}

	evt := entity.OuboxEvent{
		EventType:  "order.created",
		RoutingKey: fmt.Sprintf("kitchen.%s.%d", order.Type, order.Priority),
		Payload:    body,
	}

	if err = s.OutboxRepo.InsertOutboxEvent(ctx, tx, evt); err != nil {
		return entity.Order{}, err
	}

	// go s.PublishToKitchenWithRetry(ctx, order.Type, order.Priority, body)

	// if err = s.rmq.PublishToKitchen(ctx, order.Type, order.Priority, body); err != nil {
	// 	return entity.Order{}, err
	// }

	return order, tx.Commit()
}

func (s *OrderService) PublishToKitchenWithRetry(ctx context.Context, routingKey string, body []byte) {
	for i := 0; i < 3; i++ {
		err := s.rmq.PublishToKitchen(ctx, routingKey, body)
		if err == nil {
			break
		}
		s.log.Error("failed to publish order to kitchen", slog.Any("error", err))
		time.Sleep(100 * time.Millisecond)
	}

}

type MesseageToRmq struct {
	OrderNumber  string           `json:"order_number"`
	CustomerName string           `json:"customer_name"`
	Type         entity.OrderType `json:"order_type"`

	TableNumber     *int    `json:"table_number"`
	DeliveryAddress *string `json:"delivery_address"`

	Items []Item `json:"items"`

	TotalAmount int64 `json:"total_amount"`

	Priority int `json:"priority"`
}

type Item struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Price    int64  `json:"price"`
}

func orderToMessage(order entity.Order) MesseageToRmq {
	items := make([]Item, 0, len(order.Items))

	for _, oItem := range order.Items {
		items = append(items, Item{
			Name:     oItem.Name,
			Quantity: oItem.Quantity,
			Price:    oItem.Price,
		})
	}

	return MesseageToRmq{
		OrderNumber:  order.Number,
		CustomerName: order.CustomerName,
		Type:         order.Type,

		TableNumber:     order.TableNumber,
		DeliveryAddress: order.DeliveryAddress,

		Items: items,

		TotalAmount: order.TotalAmount,
		Priority:    order.Priority,
	}
}
