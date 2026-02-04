package usecase

import (
	"context"

	"kitchen-service/internal/entity"
)

type Service interface {
	WorkerRegistration(ctx context.Context, worker entity.KitchenWorker) error
	HandleMessage(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error
}
