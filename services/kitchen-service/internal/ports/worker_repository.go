package ports

import (
	"context"
	"database/sql"

	"kitchen-service/internal/entity"
)

type Repository interface {
	SetWorker(ctx context.Context, tx *sql.Tx, worker entity.KitchenWorker) error
}
