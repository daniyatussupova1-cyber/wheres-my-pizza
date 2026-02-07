package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"tracking-service/internal/entity"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) GetStatus(ctx context.Context, orderNumber string) (entity.Order, error) {
	const op = "infrastructure.postgres.GetStatus"
	stmt := `
	SELECT number, status, updated_at, processed_by
	FROM orders WHERE number = $1;
	`

	var order entity.Order

	if err := r.DB.QueryRowContext(ctx, stmt, orderNumber).Scan(
		&order.Number,
		&order.CurrentStatus,
		&order.UpdatedAt,
		&order.ProcessedBy,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.Order{}, err
		}
		return entity.Order{}, fmt.Errorf("%s: %w", op, err)
	}

	return order, nil
}

func (r *OrderRepository) GetHistory(ctx context.Context, orderNumber string) ([]entity.OrderLogs, error) {
	const op = "infrastructure.postgres.GetHistory"
	stmt := `SELECT osl.status, osl.created_at, osl.changed_by
	FROM order_status_log osl
	JOIN orders o ON o.id = osl.order_id
	WHERE o.number = $1
	ORDER BY osl.created_at ASC;`
	rows, err := r.DB.QueryContext(ctx, stmt, orderNumber)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	h := make([]entity.OrderLogs, 0, 3)
	for rows.Next() {
		var orderLog entity.OrderLogs

		if err := rows.Scan(
			&orderLog.Status,
			&orderLog.Timestamp,
			&orderLog.ChangedBy,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		h = append(h, orderLog)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(h) == 0 {
		return nil, sql.ErrNoRows
	}

	return h, nil
}
