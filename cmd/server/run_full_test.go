package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

// TestRun_FullServerStart запускает run() целиком и проверяет, что HTTP API
// отвечает, после чего корректно останавливает сервер. Работает в схеме
// test_run_full, чтобы не пересекаться с internal/repository-тестами.
func TestRun_FullServerStart(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL_TEST")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		t.Skip("set DATABASE_URL_TEST or DATABASE_URL")
	}

	ctx := context.Background()
	const schema = "test_run_full"

	adminPool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)
	_, err = adminPool.Exec(ctx, fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema))
	require.NoError(t, err)
	_, err = adminPool.Exec(ctx, fmt.Sprintf("CREATE SCHEMA %s", schema))
	require.NoError(t, err)
	adminPool.Close()

	// Фейковый стенд: /1 — Solaris, /2 — Stalker, остальное 404.
	stand := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/1/info.0.json":
			_, _ = w.Write([]byte(`{"id":1,"title":"Solaris","year":1972,"director":"Tarkovsky"}`))
		case "/2/info.0.json":
			_, _ = w.Write([]byte(`{"id":2,"title":"Stalker","year":1979,"director":"Tarkovsky"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer stand.Close()

	mr := miniredis.RunT(t)

	isolatedDsn := dsn + "&search_path=" + schema
	if !containsQ(dsn) {
		isolatedDsn = dsn + "?search_path=" + schema
	}

	t.Setenv("DATABASE_URL", isolatedDsn)
	t.Setenv("REDIS_ADDR", mr.Addr())
	t.Setenv("MOVIE_BASE_URL", stand.URL)
	t.Setenv("HTTP_ADDR", "127.0.0.1:18080")
	t.Setenv("GRPC_ADDR", "127.0.0.1:19090")

	runCtx, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	errCh := make(chan error, 1)
	go func() {
		errCh <- run(runCtx)
	}()

	// Ждём, пока сервер поднимется и синк завершится (last-movie начнёт отвечать).
	deadline := time.Now().Add(15 * time.Second)
	var body []byte
	for time.Now().Before(deadline) {
		resp, err := http.Get("http://127.0.0.1:18080/last-movie")
		if err == nil {
			body, _ = io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	// /last-movie по логике отдаёт фильм с максимальным id.
	// В нашем стенде это Stalker (id=2), не Solaris.
	require.Contains(t, string(body), "Stalker", "HTTP API должен отвечать: %s", body)

	// Проверим, что /search тоже работает через реальный HTTP.
	resp, err := http.Get("http://127.0.0.1:18080/search?q=Solaris")
	require.NoError(t, err)
	searchBody, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(searchBody), "Solaris", "JSON /search должен находить Solaris")

	// Останавливаем run() — он пойдёт в svr.Shutdown() и вернётся.
	cancelRun()
	select {
	case <-errCh:
	case <-time.After(10 * time.Second):
		t.Fatal("run() не завершился после cancel")
	}
}

func containsQ(s string) bool {
	for _, c := range s {
		if c == '?' {
			return true
		}
	}
	return false
}
