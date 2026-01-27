package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"order-service/internal/entity"
	"order-service/internal/ports"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) ports.OrderRepository {
	return &OrderRepository{
		DB: db,
	}
}

func (p *OrderRepository) SaveStatusLog(ctx context.Context, tx *sql.Tx, orderId int64, status entity.OrderStatus) error {
	const op = "infrastructure.postgres.SaveStatusLog"

	stmt := `
	INSERT INTO order_status_log (order_id, status, changed_by)
	VALUES ($1, $2, 'order-service')
	`

	_, err := tx.ExecContext(ctx, stmt, orderId, status)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (p *OrderRepository) SaveItems(ctx context.Context, tx *sql.Tx, orderId int64, item *entity.Item) error {
	const op = "infrastructure.postgres.SaveItems"

	stmt := `
	INSERT INTO order_items (order_id, name, quantity, price)
	VALUES ($1, $2, $3, $4)
	`

	_, err := tx.ExecContext(ctx, stmt, orderId, item.Name, item.Quantity, item.Price)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (p *OrderRepository) SaveOrder(ctx context.Context, tx *sql.Tx, order *entity.Order) (int64, error) {
	const op = "infrastructure.postgres.SaveOrder"

	stmt := `
	INSERT INTO orders (created_at, number, customer_name, type, table_number, delivery_address, total_amount, priority, status, processed_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'order-service')
	RETURNING id;
	`

	if err := tx.QueryRowContext(ctx,
		stmt,
		order.CreatedAt,
		order.Number,
		order.CustomerName,
		order.Type,
		order.TableNumber,
		order.DeliveryAddress,
		order.TotalAmount,
		order.Priority,
		order.Status,
	).Scan(&order.ID); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return order.ID, nil
}
