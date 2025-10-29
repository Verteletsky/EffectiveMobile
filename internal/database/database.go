package database

import (
	"context"
	"fmt"
	"time"

	"subscriptions-service/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type DB struct {
	Pool *pgxpool.Pool
	log  *zap.Logger
}

func New(cfg *config.DatabaseConfig, log *zap.Logger) (*DB, error) {
	dsn := cfg.DSN()

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse DSN: %w", err)
	}

	// Оптимизация для высокой нагрузки
	poolConfig.MaxConns = int32(cfg.MaxConnections)
	poolConfig.MinConns = int32(cfg.MaxIdleConnections)
	poolConfig.MaxConnLifetime = cfg.GetConnMaxLifetime()
	poolConfig.MaxConnIdleTime = 30 * time.Second
	poolConfig.HealthCheckPeriod = 30 * time.Second

	// Критично для производительности
	poolConfig.ConnConfig.DefaultQueryExecMode = 2 // Simple protocol для быстрых запросов

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Проверяем соединение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info("Database connection pool established",
		zap.Int("max_connections", cfg.MaxConnections),
		zap.Int("max_idle", cfg.MaxIdleConnections),
	)

	return &DB{
		Pool: pool,
		log:  log,
	}, nil
}

func (db *DB) Close() {
	db.Pool.Close()
}
