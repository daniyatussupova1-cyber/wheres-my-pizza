package entity

import "time"

type Order struct {
	ID     int64
	Number string
	Status OrderStatus

	ProcessedBy string

	UpdatedAt   time.Time
	CompletedAt time.Time
}

type OrderStatus string

const (
	OrderStatusReceived  = "received"
	OrderStatusCooking   = "cooking"
	OrderStatusReady     = "ready"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)
