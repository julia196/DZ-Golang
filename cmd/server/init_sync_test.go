package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/adapter"
	"mygo/internal/repository"
	"mygo/migrations"
)

func TestDoInitAndSync_Full(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL_TEST")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("set DATABASE_URL_TEST or DATABASE_URL")
	}

	ctx := context.Background()
	const schema = "test_init_sync"

	adminPool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	defer adminPool.Close()

	_, err = adminPool.Exec(ctx, fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema))
	require.NoError(t, err)
	_, err = adminPool.Exec(ctx, fmt.Sprintf("CREATE SCHEMA %s", schema))
	require.NoError(t, err)

	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	defer pool.Close()

	goose.SetBaseFS(migrations.FS)
	require.NoError(t, goose.SetDialect("postgres"))
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()
	require.NoError(t, goose.Up(sqlDB, "."))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/1/info.0.json":
			_, _ = w.Write([]byte(`{"id":1,"title":"Solaris","year":1972,"director":"Tarkovsky"}`))
		case "/2/info.0.json":
			_, _ = w.Write([]byte(`{"id":2,"title":"Stalker","year":1979,"director":"Tarkovsky",
				"genre":"Sci-Fi","duration_minutes":163,"wikidata_id":"Q193676",
				"poster_image_url":"https://example.com/s.jpg","ratings":8.5}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	client := adapter.NewMovieClient(srv.URL)
	repo := repository.NewMoviesRepository(pool)

	initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	require.NoError(t, doInitAndSync(initCtx, pool, client, repo, rdb))

	m, err := repo.GetMax(ctx)
	require.NoError(t, err)
	assert.Equal(t, 2, m.ID)
	assert.Equal(t, "Stalker", m.Title)
	require.NotNil(t, m.Genre)
	assert.Equal(t, "Sci-Fi", *m.Genre)

	ids, err := rdb.SMembers(ctx, "index:tarkovsky").Result()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"1", "2"}, ids)

	require.NoError(t, doInitAndSync(initCtx, pool, client, repo, rdb))
}
