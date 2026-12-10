package main

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_MissingDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	err := run(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL is required")
}

func TestRun_BadDSN(t *testing.T) {
	t.Setenv("DATABASE_URL", "not a valid dsn")
	err := run(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse dsn")
}

func TestRun_BadRedis(t *testing.T) {
	// Валидный DSN к несуществующей БД — pool создастся (pgx ленивый),
	// но плохой REDIS_ADDR → NewRedisClient сделает 5 попыток и упадёт.
	t.Setenv("DATABASE_URL", "postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	t.Setenv("REDIS_ADDR", "127.0.0.1:1")

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	err := run(ctx)
	// NewRedisClient делает 5 попыток с интервалом ~1s × 5 = ~5 секунд,
	// затем вернёт ошибку "init redis"; либо ctx истечёт раньше.
	require.Error(t, err)
}

func TestStartGRPCServer_BadAddr(t *testing.T) {
	// Невалидный адрес → net.Listen вернёт ошибку, функция залогирует и выйдет.
	startGRPCServer(nil, "not-a-valid-address")
	// без panic = успех
}

func TestDoInitAndSync_PingFails(t *testing.T) {
	// Пул к несуществующей БД — Ping быстро провалится.
	cfg, err := pgxpool.ParseConfig("postgres://u:p@127.0.0.1:1/db?sslmode=disable")
	require.NoError(t, err)
	cfg.MaxConns = 1
	cfg.ConnConfig.ConnectTimeout = 200 * time.Millisecond

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = doInitAndSync(ctx, pool, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ping db")
}
