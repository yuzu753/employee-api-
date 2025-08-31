package datasource

import (
	"context"
	"employee_api/src/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPgPool(cfg config.DBConfig) (*pgxpool.Pool, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil { return nil, err }
	if err := pool.Ping(ctx); err != nil { pool.Close(); return nil, err }
	return pool, nil
}