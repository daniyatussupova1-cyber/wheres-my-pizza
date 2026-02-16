package outbox

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"order-service/internal/ports"
	"order-service/internal/usecase"
	"time"
)

type outboxService struct {
	DB         *sql.DB
	OutboxRepo ports.OutboxRepository
	rmq        ports.Producer
	log        *slog.Logger
}

func NewOutboxService(db *sql.DB, outboxRepository ports.OutboxRepository, rmq ports.Producer, log *slog.Logger) usecase.OutboxService {
	return &outboxService{
		DB:         db,
		OutboxRepo: outboxRepository,
		rmq:        rmq,
		log:        log,
	}
}

func (s *outboxService) OutboxWorker(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():

			return
		case <-ticker.C:
			s.processBatch(ctx)
		}
	}
}

func (s *outboxService) processBatch(ctx context.Context) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		s.log.Error("faield to start tranzaction", slog.Any("error", err))
		return
	}
	defer tx.Rollback()

	defer func() {
		if r := recover(); r != nil {
			s.log.Error("panic in outbox worker", slog.Any("panic", r))
		}
	}()

	events, err := s.OutboxRepo.GetAllPendingEvents(ctx, tx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		s.log.Error("Get events error", slog.Any("error", err))
		return
	}

	for _, evt := range events {
		err = s.rmq.PublishToKitchen(ctx, evt.RoutingKey, evt.Payload)

		if err == nil {
			if err = s.OutboxRepo.UpdateEventSent(ctx, tx, evt.ID); err != nil {
				s.log.Error("Update event status error", slog.Any("error", err), slog.Any("eventID", evt.ID))
				// return
			}
			continue
		}

		backoff := time.Duration(1<<evt.Attempts) * time.Second
		if backoff > time.Minute {
			backoff = time.Minute
		}

		if err = s.OutboxRepo.UpdateToRetry(ctx, tx, evt.ID, backoff); err != nil {
			s.log.Error("Update event to retry error", slog.Any("error", err), slog.Any("eventID", evt.ID))
		}

		s.log.Error("outbox publish failed",
			slog.Int64("event_id", evt.ID),
			slog.String("routing_key", evt.RoutingKey),
			slog.Any("error", err),
		)

	}

	if err := tx.Commit(); err != nil {
		s.log.Error("commit failed", slog.Any("error", err))
	}

}
