package worker

import (
	"context"
	"database/sql"

	"kitchen-service/internal/entity"
	"kitchen-service/internal/ports"
	"kitchen-service/internal/usecase"
)

type KitchenWorkerService struct {
	DB   *sql.DB
	repo ports.Repository
}

func New(db *sql.DB, repository ports.Repository) usecase.Service {
	return &KitchenWorkerService{
		DB:   db,
		repo: repository,
	}
}

func (w *KitchenWorkerService) Work(ctx context.Context, worker entity.KitchenWorker) {
}
