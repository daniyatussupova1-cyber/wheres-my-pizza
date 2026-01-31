package postgres

import "database/sql"

type WorkerRepository struct {
	DB *sql.DB
}

func New(db *sql.DB) *WorkerRepository {
	return &WorkerRepository{DB: db}
}

func (w *WorkerRepository) SetWorker(name string, orderType string, status string, orders_processed int) {
}
