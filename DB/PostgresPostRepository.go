package DB

import (
	"context"
	"database/sql"
)

type PostgresPostRepository struct {
	ctx context.Context
	db  *sql.Conn
}
