package postgres

import (
	"database/sql"

	"kitchen-service/internal/ports"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository(db *sql.DB) ports.OrderRepository {
	return &OrderRepository{DB: db}
}
