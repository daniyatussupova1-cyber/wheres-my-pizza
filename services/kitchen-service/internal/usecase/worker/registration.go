package worker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"kitchen-service/internal/entity"
	"kitchen-service/internal/ports"
	"kitchen-service/internal/usecase"
)

type KitchenWorkerService struct {
	DB   *sql.DB
	repo ports.WorkerRepository
}

func New(db *sql.DB, repository ports.WorkerRepository) usecase.Service {
	return &KitchenWorkerService{
		DB:   db,
		repo: repository,
	}
}

func (w *KitchenWorkerService) WorkerRegistration(ctx context.Context, worker entity.KitchenWorker) error {
	tx, err := w.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tranzaction error: %w", err)
	}
	defer tx.Rollback()

	status, err := w.repo.CheckWorkerName(ctx, tx, worker.Name)

	if errors.Is(err, sql.ErrNoRows) {
		worker.Status = entity.StatusOnline
		worker.LastSeen = time.Now()

		if err := w.repo.RegistrationWorker(ctx, tx, worker); err != nil {
			return err
		}

		return tx.Commit()
	}

	if err != nil {
		return err
	}

	if status == entity.StatusOnline {
		return fmt.Errorf("%s: worker name already online", worker.Name)
	}

	if err = w.repo.UpdateWorkerOnline(ctx, tx, worker); err != nil {
		return err
	}

	return tx.Commit()
}
