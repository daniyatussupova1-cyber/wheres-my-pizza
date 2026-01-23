package ports

import (
	"context"
	"database/sql"
)

type OrderNumberGenerate interface {
	Generate(ctx context.Context, tx *sql.Tx) (string, error)
}
