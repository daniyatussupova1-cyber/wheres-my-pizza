package ports

import (
	"context"
	"database/sql"

	"order-service/internal/entity"
)

type OrderRepository interface {
	SaveOrder(ctx context.Context, tx *sql.Tx, order *entity.Order) (int64, error)
	SaveItems(ctx context.Context, tx *sql.Tx, orderId int64, item *entity.Item) error
	SaveStatusLog(ctx context.Context, tx *sql.Tx, orderId int64, status entity.OrderStatus) error
}
