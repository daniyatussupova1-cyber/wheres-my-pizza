package ports

import (
	"context"

	"tracking-service/internal/entity"
)

type WorkerRepository interface {
	GetAllWorkers(ctx context.Context) ([]entity.KitchenWorker, error)
}
