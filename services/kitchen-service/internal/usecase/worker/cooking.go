package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"kitchen-service/internal/entity"
	"time"
)

const (
	orderTypeDineIN   = "dine_in"
	orderTypeTakeOut  = "takeout"
	orderTypeDelivery = "delivery"
)

func (w *KitchenWorkerService) Cooking(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tranzaction in cooking error: %w", err)
	}
	defer tx.Rollback()

	w.CookSimulation(order.Type)

	order.NewStatus = entity.OrderStatusReady
	order.OldStatus = entity.OrderStatusCooking

	orderId, err := w.Orepo.UpdateReadyOrderStatus(ctx, tx, worker.Name, order.Number, order.NewStatus)
	if err != nil {
		return err
	}

	if err = w.Wrepo.AddProcessedOrder(ctx, tx, worker.Name); err != nil {
		return err
	}

	if err = w.Orepo.AddStatusLog(ctx, tx, orderId, order.NewStatus, worker.Name); err != nil {
		return err
	}

	msg := mapperMessageToNotification(worker, order)

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message to notify: cook order: error: %w", err)
	}

	if err = w.Producer.PublishToNotification(ctx, body); err != nil {
		return err
	}

	return tx.Commit()
}

func (w *KitchenWorkerService) CookSimulation(orderType string) {
	switch orderType {
	case orderTypeDineIN:
		time.Sleep(8 * time.Second)

	case orderTypeTakeOut:
		time.Sleep(10 * time.Second)

	case orderTypeDelivery:
		time.Sleep(12 * time.Second)
	}
}
