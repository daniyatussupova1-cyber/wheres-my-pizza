package postgres

import (
	"database/sql"

	"order-service/internal/ports"
)

type OrderNumberRepository struct {
	DB *sql.DB
}

func NewOrderNumberRepository(db *sql.DB) ports.OrderNumberGenerate {
	return &OrderNumberRepository{
		DB: db,
	}
}

func (r *OrderNumberRepository) Generate() {
}
