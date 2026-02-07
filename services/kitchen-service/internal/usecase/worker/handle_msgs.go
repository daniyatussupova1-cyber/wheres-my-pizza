package worker

import (
	"context"
	"fmt"
	"strings"

	"kitchen-service/internal/entity"
)

func (w *KitchenWorkerService) HandleMessage(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error {
	if err := w.CheckOrderType(order.Type, worker.Type); err != nil {
		return err
	}
	if err := w.TakeOrder(ctx, worker, order); err != nil {
		return err
	}

	if err := w.Cooking(ctx, worker, order); err != nil {
		return err
	}

	return nil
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
