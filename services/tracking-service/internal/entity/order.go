package entity

import (
	"time"
)

type Order struct {
	ID                  int64       `json:"id,omitempty"`
	Number              string      `json:"order_number"`
	CurrentStatus       OrderStatus `json:"current_status"`
	UpdatedAt           time.Time   `json:"updated_at"`
	EstimatedCompletion *time.Time  `json:"estimated_completion,omitempty"`
	ProcessedBy         string      `json:"processed_by"`
}

type OrderLogs struct {
	Status    OrderStatus
	Timestamp time.Time
	ChangedBy string
}

type OrderStatus string

const (
	OrderStatusReceived  = "received"
	OrderStatusCooking   = "cooking"
	OrderStatusReady     = "ready"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)
