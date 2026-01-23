package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"order-service/internal/ports"
)

type OrderNumberRepository struct {
	DB *sql.DB
}

func NewOrderNumberRepository(db *sql.DB) ports.OrderNumberGenerate {
	return &OrderNumberRepository{
		DB: db,
	}
}

func (r *OrderNumberRepository) Generate(ctx context.Context, tx *sql.Tx) (string, error) {
	const op = "infrastructure.postgres.Generate"
	today := time.Now().UTC().Truncate(24 * time.Hour)

	var last int

	err := tx.QueryRowContext(
		ctx,
		`SELECT last_number
		FROM order_counters
		WHERE order_date = $1
		FOR UPDATE;`,
		today,
	).Scan(&last)

	switch {
	case err == sql.ErrNoRows:
		last = 1
		_, err := tx.ExecContext(ctx,
			`INSERT INTO order_counters (order_date, last_number)
			VALUES ($1, $2);`,
			today, last)
		if err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}

	case err != nil:
		return "", fmt.Errorf("%s: %w", op, err)

	default:
		last++

		_, err := tx.ExecContext(ctx,
			`UPDATE order_counters
			SET last_number = $2
			WHERE order_date = $1;`,
			today, last)
		if err != nil {
			return "", fmt.Errorf("%s: %w", op, err)
		}
	}

	orderNumber := fmt.Sprintf(
		"ORD_%s_%03d",
		today.Format("20060102"),
		last,
	)

	return orderNumber, nil
}
