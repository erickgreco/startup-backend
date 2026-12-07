package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	MaxConns              int32
	MinConns              int32
	MaxConnLifeTime       time.Duration
	MaxConnIdleTime       time.Duration
	HealthCheckPeriod     time.Duration
	MaxConnLifeTimeJitter time.Duration
}

func Connect(ctx context.Context, conn string, cfg Config) (*pgxpool.Pool, error) {
	conf, err := pgxpool.ParseConfig(conn)
	if err != nil {
		return nil, fmt.Errorf("db: connect: parse config: %w", err)
	}

	conf.MaxConns = cfg.MaxConns
	conf.MinConns = cfg.MinConns
	conf.MaxConnLifetime = cfg.MaxConnLifeTime
	conf.MaxConnIdleTime = cfg.MaxConnIdleTime
	conf.HealthCheckPeriod = cfg.HealthCheckPeriod
	conf.MaxConnLifetimeJitter = cfg.MaxConnLifeTimeJitter

	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return nil, fmt.Errorf("db: connect: create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: connect: ping: %w", err)
	}

	return pool, nil
}
