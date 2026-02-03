package ports

import (
	"context"
	"database/sql"
	"kitchen-service/internal/entity"
)

type OrderRepository interface {
	UpdateOrderStatus(ctx context.Context, tx *sql.Tx, workerName string, orderNumber string) (int64, error)
	AddNewStatusLog(ctx context.Context, tx *sql.Tx, orderId int64, status entity.OrderStatus, workerName string) error
}
