package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"tracking-service/internal/entity"
	"tracking-service/internal/ports"
)

type WorkerRepository struct {
	DB *sql.DB
}

func NewWorkerRepository(db *sql.DB) ports.WorkerRepository {
	return &WorkerRepository{DB: db}
}

func (r *WorkerRepository) GetAllWorkers(ctx context.Context) ([]entity.KitchenWorker, error) {
	const op = "infrastructure.postgres.GetAllWorkers"

	stmt := `
	SELECT name, status, orders_processed, last_seen 
	FROM workers;
	`

	rows, err := r.DB.QueryContext(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	list := make([]entity.KitchenWorker, 0, 3)

	for rows.Next() {
		var worker entity.KitchenWorker
		if err := rows.Scan(
			&worker.Name,
			&worker.Status,
			&worker.OrdersProcessed,
			&worker.LastSeen,
		); err != nil {
			return nil, err
		}

		list = append(list, worker)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(list) == 0 {
		return nil, sql.ErrNoRows
	}
	return list, nil
}
