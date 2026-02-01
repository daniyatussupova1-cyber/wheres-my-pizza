package entity

import "time"

type KitchenWorker struct {
	ID              int64
	Name            string
	Type            OrderType
	Status          WorkerStatus
	LastSeen        time.Time
	OrdersProcessed int64

	HeartBeat int
	Prefetch  int
}

type WorkerStatus string

const (
	StatusOnline  WorkerStatus = "online"
	StatusOffline WorkerStatus = "offline"
)

type OrderType string

const (
	OrderTypeTakeout  OrderType = "takeout"
	OrderTypeDelivery OrderType = "delivery"
	OrderTypeDine_in  OrderType = "dine_in"
)
