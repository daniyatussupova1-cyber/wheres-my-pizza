package entity

import "time"

type KitchenWorker struct {
	ID              int64
	Name            string
	Type            string
	Status          WorkerStatus
	LastSeen        time.Time
	OrdersProcessed int64

	HeartBeat int
	Prefetch  int

	CreatedAt time.Time
}

func NewWorker(workerName string, orderTypes string) KitchenWorker {
	return KitchenWorker{
		Name:      workerName,
		Type:      orderTypes,
		CreatedAt: time.Now(),
	}
}

type WorkerStatus string

const (
	StatusOnline  WorkerStatus = "online"
	StatusOffline WorkerStatus = "offline"
)
