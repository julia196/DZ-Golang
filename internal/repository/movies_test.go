package repository_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"mygo/internal/domain"
	"mygo/internal/repository"
	"mygo/migrations"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL_TEST")
	var cleanup func()

	if dsn == "" {
		pgC, err := postgres.Run(ctx, "postgres:16-alpine",
			postgres.WithDatabase("test"),
			postgres.WithUsername("test"),
			postgres.WithPassword("test"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
			),
		)
		if err != nil {
			fmt.Println("no Postgres available:", err)
			os.Exit(0)
		}
		cleanup = func() { _ = pgC.Terminate(ctx) }
		dsn, err = pgC.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			fmt.Println("conn string:", err)
			os.Exit(1)
		}
	}

	var err error
	testPool, err = pgxpool.New(ctx, dsn)
	if err != nil {
		fmt.Println("pgxpool:", err)
		os.Exit(1)
	}
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		fmt.Println("goose dialect:", err)
		os.Exit(1)
	}
	sqlDB := stdlib.OpenDBFromPool(testPool)
	if err := goose.Up(sqlDB, "."); err != nil {
		fmt.Println("migrate:", err)
		os.Exit(1)
	}

	code := m.Run()
	testPool.Close()
	if cleanup != nil {
		cleanup()
	}
	os.Exit(code)
}

func freshRepo(t *testing.T) repository.MoviesRepository {
	t.Helper()
	_, err := testPool.Exec(context.Background(), "TRUNCATE movies")
	require.NoError(t, err)
	return repository.NewMoviesRepository(testPool)
}

func TestUpsert_Insert(t *testing.T) {
	repo := freshRepo(t)
	require.NoError(t, repo.Upsert(context.Background(), domain.Movie{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}))
	m, err := repo.GetMax(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "Solaris", m.Title)
	assert.Nil(t, m.Genre)
}

func TestUpsert_AllNewFields(t *testing.T) {
	repo := freshRepo(t)
	genre := "Sci-Fi"
	dur := 167
	wid := "Q29658"
	img := "https://example.com/p.jpg"
	rat := 8.1
	require.NoError(t, repo.Upsert(context.Background(), domain.Movie{
		ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky",
		Genre: &genre, DurationMinutes: &dur, WikidataID: &wid, PosterImageURL: &img, Ratings: &rat,
	}))
	got, err := repo.GetMax(context.Background())
	require.NoError(t, err)
	require.NotNil(t, got.Genre)
	assert.Equal(t, "Sci-Fi", *got.Genre)
	require.NotNil(t, got.Ratings)
	assert.InDelta(t, 8.1, *got.Ratings, 0.01)
}

func TestUpsert_UpdatesNewFieldsOnConflict(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()
	require.NoError(t, repo.Upsert(ctx, domain.Movie{ID: 42, Title: "Old", Year: 2000, Director: "X"}))
	genre := "Drama"
	rat := 7.5
	require.NoError(t, repo.Upsert(ctx, domain.Movie{ID: 42, Title: "Old", Year: 2000, Director: "X", Genre: &genre, Ratings: &rat}))
	got, err := repo.GetMax(ctx)
	require.NoError(t, err)
	require.NotNil(t, got.Genre)
	assert.Equal(t, "Drama", *got.Genre)
}

func TestUpsertMany(t *testing.T) {
	repo := freshRepo(t)
	var ms []domain.Movie
	for i := 1; i <= 600; i++ {
		ms = append(ms, domain.Movie{ID: i, Title: fmt.Sprintf("M%d", i), Year: 2000, Director: "D"})
	}
	require.NoError(t, repo.UpsertMany(context.Background(), ms))
	all, err := repo.GetAll(context.Background())
	require.NoError(t, err)
	assert.Len(t, all, 600)
}

func TestUpsertMany_Empty(t *testing.T) {
	repo := freshRepo(t)
	require.NoError(t, repo.UpsertMany(context.Background(), nil))
}

func TestGetRange(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()
	for i := 1; i <= 5; i++ {
		_ = repo.Upsert(ctx, domain.Movie{ID: i, Title: "X", Year: 2000, Director: "D"})
	}
	out, err := repo.GetRange(ctx, 2, 4)
	require.NoError(t, err)
	require.Len(t, out, 3)
	assert.Equal(t, 2, out[0].ID)
}

func TestGetMax_Empty(t *testing.T) {
	repo := freshRepo(t)
	_, err := repo.GetMax(context.Background())
	assert.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestGetAll(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1})
	_ = repo.Upsert(ctx, domain.Movie{ID: 2})
	out, err := repo.GetAll(ctx)
	require.NoError(t, err)
	assert.Len(t, out, 2)
}

func TestGetByIDs(t *testing.T) {
	repo := freshRepo(t)
	ctx := context.Background()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1})
	_ = repo.Upsert(ctx, domain.Movie{ID: 5})
	out, err := repo.GetByIDs(ctx, []int{1, 3, 5})
	require.NoError(t, err)
	assert.Len(t, out, 2)
}

func TestGetByIDs_Empty(t *testing.T) {
	repo := freshRepo(t)
	out, err := repo.GetByIDs(context.Background(), nil)
	require.NoError(t, err)
	assert.Empty(t, out)
}

func TestPing(t *testing.T) {
	repo := freshRepo(t)
	require.NoError(t, repo.Ping(context.Background()))
}

func TestNilPool_AllMethods(t *testing.T) {
	repo := repository.NewMoviesRepository(nil)
	ctx := context.Background()
	assert.Error(t, repo.Upsert(ctx, domain.Movie{}))
	assert.Error(t, repo.UpsertMany(ctx, []domain.Movie{{}}))
	_, err := repo.GetRange(ctx, 1, 2)
	assert.Error(t, err)
	_, err = repo.GetMax(ctx)
	assert.Error(t, err)
	_, err = repo.GetAll(ctx)
	assert.Error(t, err)
	_, err = repo.GetByIDs(ctx, []int{1})
	assert.Error(t, err)
	assert.Error(t, repo.Ping(ctx))
}
