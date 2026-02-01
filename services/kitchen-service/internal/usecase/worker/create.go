package worker

import (
	"context"
	"database/sql"

	"kitchen-service/internal/consumer"
	"kitchen-service/internal/entity"
	"kitchen-service/internal/ports"
	"kitchen-service/internal/usecase"
)

type KitchenWorkerService struct {
	DB   *sql.DB
	repo ports.Repository
	cmr  consumer.Consumer
}

func New(db *sql.DB, repository ports.Repository, cmr consumer.Consumer) usecase.Service {
	return &KitchenWorkerService{
		DB:   db,
		repo: repository,
		cmr:  cmr,
	}
}

func (w *KitchenWorkerService) Work(ctx context.Context, worker entity.KitchenWorker) {
}
