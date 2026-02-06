package entity

import "time"

type Order struct {
	ID        int64
	Number    string
	OldStatus OrderStatus
	NewStatus OrderStatus
	Type      string

	UpdatedAt   time.Time
	CompletedAt time.Time
}

func NewOrder(orderNumber string, orderType string) Order {
	return Order{
		Number:    orderNumber,
		Type:      orderType,
		OldStatus: OrderStatusReceived,
		NewStatus: OrderStatusCooking,
		UpdatedAt: time.Now(),
	}
}

type OrderStatus string

const (
	OrderStatusReceived  = "received"
	OrderStatusCooking   = "cooking"
	OrderStatusReady     = "ready"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)
