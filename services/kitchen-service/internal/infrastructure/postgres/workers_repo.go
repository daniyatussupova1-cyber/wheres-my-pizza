package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"kitchen-service/internal/entity"
	"kitchen-service/internal/ports"
)

type WorkerRepository struct {
	DB *sql.DB
}

func NewWorkerRepository(db *sql.DB) ports.WorkerRepository {
	return &WorkerRepository{DB: db}
}

func (r *WorkerRepository) SetOffline(ctx context.Context, workerName string) error {
	_, err := r.DB.ExecContext(ctx, `
		update workers
		set status = 'offline'
		where name = $1
	`, workerName)
	return err
}

func (r *WorkerRepository) UpdateHeartbeat(ctx context.Context, workerName string) error {
	const q = `
		update workers
		set last_seen = now(),
		    status = 'online'		  
		where name = $1
	`

	_, err := r.DB.ExecContext(ctx, q, workerName)
	return err
}

func (r *WorkerRepository) CheckWorkerName(ctx context.Context, tx *sql.Tx, workerName string) (entity.WorkerStatus, error) {
	const op = "workerRepository.checkWorkerName"

	stmt := `
	SELECT status
	FROM workers WHERE name = $1
	FOR UPDATE;
	`

	var status entity.WorkerStatus

	if err := tx.QueryRowContext(ctx, stmt, workerName).Scan(
		&status,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return status, nil
}

func (r *WorkerRepository) RegistrationWorker(ctx context.Context, tx *sql.Tx, w entity.KitchenWorker) error {
	const op = "workerRepository.registrationWorker"

	stmt := `
	INSERT INTO workers (name, type, status, last_seen)
	VALUES ($1, $2, $3, $4);
	`

	_, err := tx.ExecContext(ctx, stmt, w.Name, w.Type, w.Status, w.LastSeen)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *WorkerRepository) UpdateWorkerOnline(ctx context.Context, tx *sql.Tx, w entity.KitchenWorker) error {
	const op = "workerRepository.updateWorkerOnline"
	stmt := `
        UPDATE workers
        SET status = $1,
            last_seen = $2,
            type = $3
        WHERE name = $4;
    `
	_, err := tx.ExecContext(
		ctx,
		stmt,
		entity.StatusOnline,
		time.Now(),
		w.Type,
		w.Name,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *WorkerRepository) AddProcessedOrder(ctx context.Context, tx *sql.Tx, workerName string) error {
	const op = "orderRepository.AddProcessedOrder"

	stmt := `
	UPDATE workers
	SET orders_processed = orders_processed + 1
	WHERE name = $1;
	`

	_, err := tx.ExecContext(ctx, stmt, workerName)

	if err == sql.ErrNoRows {
		return fmt.Errorf("%s: worker not found", op)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	// var last int

	// err := tx.QueryRowContext(
	// 	ctx,
	// 	`SELECT orders_processed
	// 	FROM workers
	// 	WHERE name = $1
	// 	FOR UPDATE;`,
	// 	workerName,
	// ).Scan(&last)
	// // switch {
	// // case err == sql.ErrNoRows:
	// // 	last = 1
	// // 	_, err := tx.ExecContext(ctx,
	// // 		`INSERT INTO order_counters (order_date, last_number)
	// // 		VALUES ($1, $2);`,
	// // 		today, last)
	// // 	if err != nil {
	// // 		return "", fmt.Errorf("%s: %w", op, err)
	// // 	}
	// if err != nil {
	// 	return fmt.Errorf("%s: %w", op, err)
	// }

	// last++

	// _, err = tx.ExecContext(ctx,
	// 	`UPDATE workers
	// 		SET orders_processed = $2
	// 		WHERE name = $1;`,
	// 	workerName, last)
	// if err != nil {
	// 	return fmt.Errorf("%s: %w", op, err)
	// }

	return nil
}

func (r *WorkerRepository) SetWorker(ctx context.Context, tx *sql.Tx, worker entity.KitchenWorker) error {
	status, err := r.CheckWorkerName(ctx, tx, worker.Name)

	if errors.Is(err, sql.ErrNoRows) {
		worker.Status = entity.StatusOnline
		worker.LastSeen = time.Now()
		return r.RegistrationWorker(ctx, tx, worker)
	}

	if err != nil {
		return err
	}

	if status == entity.StatusOnline {
		return errors.New("worker name is a duplicate")
	}

	return r.UpdateWorkerOnline(ctx, tx, worker)
}
