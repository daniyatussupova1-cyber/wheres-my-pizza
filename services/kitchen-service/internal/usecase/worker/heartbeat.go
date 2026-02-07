package worker

import (
	"context"
	"log/slog"
	"time"
)

func (w *KitchenWorkerService) HeartBeat(ctx context.Context, log *slog.Logger, interval time.Duration, workerName string) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info("heartbeat stopped")
			return

		case <-ticker.C:
			hbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			if err := w.Wrepo.UpdateHeartbeat(hbCtx, workerName); err != nil {
				log.Error("heartbeat failed", "err", err)
			}
			log.Debug("heartbeat signal", slog.Any("action", "heartbeat_sent"))
			cancel()
		}
	}
}
