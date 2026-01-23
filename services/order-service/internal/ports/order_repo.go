package ports

import (
	"context"
	"database/sql"

	"order-service/internal/entity"
)

type OrderRepository interface {
	SaveOrder(ctx context.Context, tx *sql.Tx, order *entity.Order) error
}
