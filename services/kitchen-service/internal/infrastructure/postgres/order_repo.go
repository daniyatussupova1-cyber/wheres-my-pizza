package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"kitchen-service/internal/entity"
	"kitchen-service/internal/ports"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) ports.OrderRepository {
	return &OrderRepository{DB: db}
}

func (r *OrderRepository) AddStatusLog(ctx context.Context, tx *sql.Tx, orderId int64, status entity.OrderStatus, workerName string) error {
	const op = "orderRepository.AddNewStatusLog"

	stmt := `
	INSERT INTO order_status_log (order_id, status, changed_by, changed_at)
	VALUES ($1, $2, $3, $4)
	`

	_, err := tx.ExecContext(ctx, stmt, orderId, status, workerName, time.Now())
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *OrderRepository) UpdateTakedOrderStatus(ctx context.Context, tx *sql.Tx, workerName string, orderNumber string, status entity.OrderStatus) (int64, error) {
	const op = "orderRepository.UpdateOrderStatus"

	stmt := `
	  UPDATE orders
    SET status = $1,
        processed_by = $2,
        updated_at = $3
    WHERE number = $4
      AND status = 'received'
      AND processed_by = 'order-service'
    RETURNING id
	`

	var orderID int64
	if err := tx.QueryRowContext(ctx, stmt, status, workerName, time.Now(), orderNumber).Scan(&orderID); err != nil {
		if err == sql.ErrNoRows {
			return 0, err
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return orderID, nil
}

func (r *OrderRepository) UpdateReadyOrderStatus(ctx context.Context, tx *sql.Tx, workerName string, orderNumber string, status entity.OrderStatus) (int64, error) {
	const op = "orderRepository.UpdateOrderStatus"

	now := time.Now().UTC()

	stmt := `
	  UPDATE orders
    SET status = $1,
        completed_at = $2,
        updated_at = $3
    WHERE number = $4
      AND status = 'cooking'
      AND processed_by = $5
    RETURNING id
	`

	var orderID int64
	if err := tx.QueryRowContext(
		ctx,
		stmt,
		status,
		now,
		now,
		orderNumber,
		workerName,
	).Scan(&orderID); err != nil {
		if err == sql.ErrNoRows {
			return 0, err
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return orderID, nil
}
