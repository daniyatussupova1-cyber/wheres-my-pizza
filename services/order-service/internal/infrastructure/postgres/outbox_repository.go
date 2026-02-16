package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"order-service/internal/entity"
	"order-service/internal/ports"
	"time"
)

type outboxRepository struct {
	DB *sql.DB
}

func NewOutboxRepository(db *sql.DB) ports.OutboxRepository {
	return &outboxRepository{
		DB: db,
	}
}

func (r *outboxRepository) UpdateToRetry(ctx context.Context, tx *sql.Tx, id int64, backoff time.Duration) error {
	const op = "infrastructure.postgres.UpdateToRetry"

	stmt := `
	UPDATE outbox_events
			SET attempts = attempts + 1,
			    next_retry_at = now() + $2::interval
			WHERE id = $1
	`

	_, err := tx.ExecContext(ctx, stmt, id, fmt.Sprintf("%f seconds", backoff.Seconds()))
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *outboxRepository) UpdateEventSent(ctx context.Context, tx *sql.Tx, id int64) error {
	const op = "infrastructure.postgres.UpdateEventSent"

	stmt := `
	UPDATE outbox_events
	SET status = 'SENT'
	WHERE id = $1
	`

	_, err := tx.ExecContext(ctx, stmt, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *outboxRepository) GetAllPendingEvents(ctx context.Context, tx *sql.Tx) ([]entity.OuboxEvent, error) {
	const op = "infrastructure.postgres.GetAllPendingEvents"
	stmt := `
	SELECT id, routing_key, payload, attempts FROM outbox_events
	WHERE status = 'PENDING' AND next_retry_at <= now()
	ORDER BY id
	LIMIT 50
	FOR UPDATE SKIP LOCKED
	`
	rows, err := tx.QueryContext(ctx, stmt)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	events := make([]entity.OuboxEvent, 0, 50)
	for rows.Next() {
		var evt entity.OuboxEvent
		if err = rows.Scan(&evt.ID, &evt.RoutingKey, &evt.Payload, &evt.Attempts); err != nil {

			return nil, fmt.Errorf("%s: %w", op, err)
		}
		events = append(events, evt)
	}

	if len(events) == 0 {
		return nil, sql.ErrNoRows
	}

	return events, nil
}

func (r *outboxRepository) InsertOutboxEvent(ctx context.Context, tx *sql.Tx, evt entity.OuboxEvent) error {
	const op = "infrastructure.postgres.InsertOutboxEvent"
	stmt := `
	INSERT INTO outbox_events (event_type, routing_key, payload)
	VALUES ($1, $2, $3)
	`

	_, err := tx.ExecContext(ctx, stmt, evt.EventType, evt.RoutingKey, evt.Payload)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
