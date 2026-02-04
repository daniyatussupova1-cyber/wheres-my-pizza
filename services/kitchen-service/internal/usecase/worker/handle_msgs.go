package worker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"kitchen-service/internal/entity"
)

func (w *KitchenWorkerService) HandleMessage(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tranzaction error: %w", err)
	}
	defer tx.Rollback()

	if err = w.CheckOrderType(order.Type, worker.Type); err != nil {
		return err
	}

	orderId, err := w.Orepo.UpdateOrderStatus(ctx, tx, worker.Name, order.Number, order.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}

	if err = w.Orepo.AddStatusLog(ctx, tx, orderId, order.Status, worker.Name); err != nil {
		return err
	}
	return tx.Commit()
}

func (w *KitchenWorkerService) CheckOrderType(orderType string, workerType string) error {
	types := strings.Split(workerType, ", ")

	for _, t := range types {
		if t == orderType {
			return nil
		}
	}
	return fmt.Errorf("the order type is not suitable for this worker")
}
