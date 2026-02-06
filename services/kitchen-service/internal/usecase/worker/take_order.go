package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"kitchen-service/internal/entity"
)

func (w *KitchenWorkerService) TakeOrder(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tranzaction in TakeOrder error: %w", err)
	}
	defer tx.Rollback()

	orderId, err := w.Orepo.UpdateTakedOrderStatus(ctx, tx, worker.Name, order.Number, order.NewStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}

	if err = w.Orepo.AddStatusLog(ctx, tx, orderId, order.NewStatus, worker.Name); err != nil {
		return err
	}

	msg := mapperMessageToNotification(worker, order)

	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message to notify: take order: error: %w", err)
	}

	if err = w.Producer.PublishToNotification(ctx, body); err != nil {
		return err
	}

	return tx.Commit()
}

type MessageToNotification struct {
	OrderNumber         string             `json:"order_number"`
	OldStatus           entity.OrderStatus `json:"old_status"`
	NewStatus           entity.OrderStatus `json:"new_status"`
	ChangedBy           string             `json:"changed_by"`
	Timestamp           time.Time          `json:"timestamp"`
	EstimatedCompletion time.Time          `json:"estimated_completion"`
}

func mapperMessageToNotification(worker entity.KitchenWorker, order entity.Order) MessageToNotification {
	now := time.Now().UTC()

	estimated := now.Add(10 * time.Minute)
	return MessageToNotification{
		OrderNumber:         order.Number,
		OldStatus:           order.OldStatus,
		NewStatus:           order.NewStatus,
		ChangedBy:           worker.Name,
		Timestamp:           now,
		EstimatedCompletion: estimated,
	}
}
