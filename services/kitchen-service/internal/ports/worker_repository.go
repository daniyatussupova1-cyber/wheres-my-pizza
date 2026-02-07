package ports

import (
	"context"
	"database/sql"

	"kitchen-service/internal/entity"
)

type WorkerRepository interface {
	SetWorker(ctx context.Context, tx *sql.Tx, worker entity.KitchenWorker) error
	CheckWorkerName(ctx context.Context, tx *sql.Tx, workerName string) (entity.WorkerStatus, error)
	RegistrationWorker(ctx context.Context, tx *sql.Tx, w entity.KitchenWorker) error
	UpdateWorkerOnline(ctx context.Context, tx *sql.Tx, w entity.KitchenWorker) error
	AddProcessedOrder(ctx context.Context, tx *sql.Tx, workerName string) error
	UpdateHeartbeat(ctx context.Context, workerName string) error
	SetOffline(ctx context.Context, workerName string) error
}
