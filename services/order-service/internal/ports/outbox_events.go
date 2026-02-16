package ports

import (
	"context"
	"database/sql"
	"order-service/internal/entity"
	"time"
)

type OutboxRepository interface {
	InsertOutboxEvent(ctx context.Context, tx *sql.Tx, evt entity.OuboxEvent) error
	GetAllPendingEvents(ctx context.Context, tx *sql.Tx) ([]entity.OuboxEvent, error)
	UpdateEventSent(ctx context.Context, tx *sql.Tx, id int64) error
	UpdateToRetry(ctx context.Context, tx *sql.Tx, id int64, backoff time.Duration) error
}
