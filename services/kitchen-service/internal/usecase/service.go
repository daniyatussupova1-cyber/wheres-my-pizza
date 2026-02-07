package usecase

import (
	"context"
	"kitchen-service/internal/entity"
	"log/slog"
	"time"
)

type Service interface {
	WorkerRegistration(ctx context.Context, worker entity.KitchenWorker) error
	HandleMessage(ctx context.Context, worker entity.KitchenWorker, order entity.Order) error
	HeartBeat(ctx context.Context, log *slog.Logger, interval time.Duration, workerName string)
}
