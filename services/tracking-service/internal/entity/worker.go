package entity

import "time"

type KitchenWorker struct {
	ID   int64  `json:"id,omitempty"`
	Name string `json:"worker_name"`

	Status WorkerStatus `json:"status"`

	OrdersProcessed int64 `json:"orders_processed"`

	LastSeen time.Time `json:"last_seen"`
}

// func NewWorker(workerName string, orderTypes string) KitchenWorker {
// 	return KitchenWorker{
// 		Name:      workerName,
// 		Type:      orderTypes,
// 		Status:    StatusOnline,
// 		CreatedAt: time.Now(),
// 	}
// }

type WorkerStatus string

const (
	StatusOnline  WorkerStatus = "online"
	StatusOffline WorkerStatus = "offline"
)
