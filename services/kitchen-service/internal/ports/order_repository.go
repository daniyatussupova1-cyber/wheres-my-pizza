package ports

import (
	"context"
	"database/sql"

	"kitchen-service/internal/entity"
)

type OrderRepository interface {
	UpdateTakedOrderStatus(ctx context.Context, tx *sql.Tx, workerName string, orderNumber string, status entity.OrderStatus) (int64, error)
	AddStatusLog(ctx context.Context, tx *sql.Tx, orderId int64, status entity.OrderStatus, workerName string) error
	UpdateReadyOrderStatus(ctx context.Context, tx *sql.Tx, workerName string, orderNumber string, status entity.OrderStatus) (int64, error)
}
