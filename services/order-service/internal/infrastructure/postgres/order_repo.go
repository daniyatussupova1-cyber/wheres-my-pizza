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

func (p *OrderRepository) SaveOrder(ctx context.Context, tx *sql.Tx, order entity.Order) error {
	const op = "infrastructure.postgres.CreateOrder"

	stmt := `
	INSERT INTO orders (created_at, number, customer_name, type, table_number, delivery_address, total_amount, priority, status, processed_by)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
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
		"order-servie",
	).Scan(&order.ID); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
