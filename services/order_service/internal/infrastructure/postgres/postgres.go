package postgres

import (
	"database/sql"
	"fmt"

	"wheres-my-pizza/internal/ports"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Postgres struct {
	DB *sql.DB
}

func New(dsn string) (ports.OrderRepository, error) {
	const op = "infrastructure.postgres.New"
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Postgres{
		DB: db,
	}, nil
}
