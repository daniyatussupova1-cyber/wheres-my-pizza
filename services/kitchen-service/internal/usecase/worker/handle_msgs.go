package worker

import (
	"fmt"
	"kitchen-service/internal/entity"
	"strings"
)

func (w *KitchenWorkerService) HandleMessage(worker entity.KitchenWorker, order entity.Order) error {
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
