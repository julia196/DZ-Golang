package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil"
)

func TestLoadMovies_ValidRange(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1, Title: "A"})
	_ = repo.Upsert(ctx, domain.Movie{ID: 2, Title: "B"})
	_ = repo.Upsert(ctx, domain.Movie{ID: 4, Title: "D"})

	uc := NewMovieUseCase(repo, testutil.NewTestRedis(t))
	res, err := uc.LoadMovies(ctx, 1, 4)
	require.NoError(t, err)
	assert.Len(t, res.Movies, 3)
	assert.Equal(t, []int{3}, res.MissingIDs)
}

func TestLoadMovies_InvalidRange(t *testing.T) {
	uc := NewMovieUseCase(testutil.NewFakeRepo(), testutil.NewTestRedis(t))
	ctx := context.Background()

	_, err := uc.LoadMovies(ctx, 0, 10)
	assert.ErrorIs(t, err, domain.ErrInvalidRange)

	_, err = uc.LoadMovies(ctx, 5, 3)
	assert.ErrorIs(t, err, domain.ErrInvalidRange)
}

func TestLoadMovies_RetryAlsoFails(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{"getrange": errors.New("db down")}

	uc := NewMovieUseCase(repo, testutil.NewTestRedis(t))
	_, err := uc.LoadMovies(ctx, 1, 5)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "db down")
}

func TestLoadMovies_FallbackToCache(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{
		"getrange": errors.New("db down"),
		"ping":     errors.New("db down"),
	}

	rdb := testutil.NewTestRedis(t)
	all := []domain.Movie{{ID: 1, Title: "A"}, {ID: 2, Title: "B"}, {ID: 5, Title: "E"}}
	data, _ := json.Marshal(all)
	rdb.Set(ctx, "cache:movies:all", data, 0)

	uc := NewMovieUseCase(repo, rdb)
	res, err := uc.LoadMovies(ctx, 1, 3)
	require.NoError(t, err)
	assert.Len(t, res.Movies, 2) // только ID 1 и 2
}

func TestLoadMovies_FallbackNoCache(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{
		"getrange": errors.New("db down"),
		"ping":     errors.New("db down"),
	}

	uc := NewMovieUseCase(repo, testutil.NewTestRedis(t))
	res, err := uc.LoadMovies(ctx, 1, 3)
	require.NoError(t, err)
	assert.Empty(t, res.Movies)
}

func TestGetLastMovie_HappyPath(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1})
	_ = repo.Upsert(ctx, domain.Movie{ID: 5})

	uc := NewMovieUseCase(repo, testutil.NewTestRedis(t))
	m, err := uc.GetLastMovie(ctx)
	require.NoError(t, err)
	assert.Equal(t, 5, m.ID)
}

func TestGetLastMovie_EmptyRepo(t *testing.T) {
	uc := NewMovieUseCase(testutil.NewFakeRepo(), testutil.NewTestRedis(t))
	_, err := uc.GetLastMovie(context.Background())
	assert.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestGetLastMovie_FallbackToCache(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{
		"getmax": errors.New("db down"),
		"ping":   errors.New("db down"),
	}

	rdb := testutil.NewTestRedis(t)
	all := []domain.Movie{{ID: 1}, {ID: 7}, {ID: 3}}
	data, _ := json.Marshal(all)
	rdb.Set(ctx, "cache:movies:all", data, 0)

	uc := NewMovieUseCase(repo, rdb)
	m, err := uc.GetLastMovie(ctx)
	require.NoError(t, err)
	assert.Equal(t, 7, m.ID)
}

func TestGetLastMovie_FallbackNoCache(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{
		"getmax": errors.New("db down"),
		"ping":   errors.New("db down"),
	}

	uc := NewMovieUseCase(repo, testutil.NewTestRedis(t))
	_, err := uc.GetLastMovie(ctx)
	assert.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestSearch_EmptyQuery(t *testing.T) {
	ctx := context.Background()
	uc := NewMovieUseCase(testutil.NewFakeRepo(), testutil.NewTestRedis(t))
	res, err := uc.Search(ctx, "!!! ???")
	require.NoError(t, err)
	assert.Empty(t, res)
}

func TestSearch_Match(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1, Title: "Solaris"})
	_ = repo.Upsert(ctx, domain.Movie{ID: 2, Title: "Stalker"})

	rdb := testutil.NewTestRedis(t)
	rdb.SAdd(ctx, "index:solaris", "1")

	uc := NewMovieUseCase(repo, rdb)
	res, err := uc.Search(ctx, "solaris")
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, 1, res[0].ID)
}

func TestSearch_MultiWord(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	_ = repo.Upsert(ctx, domain.Movie{ID: 1, Title: "Solaris", Director: "Tarkovsky"})

	rdb := testutil.NewTestRedis(t)
	rdb.SAdd(ctx, "index:solaris", "1")
	rdb.SAdd(ctx, "index:tarkovsky", "1")

	uc := NewMovieUseCase(repo, rdb)
	res, err := uc.Search(ctx, "Solaris Tarkovsky")
	require.NoError(t, err)
	assert.Len(t, res, 1)
}

func TestSearch_NoMatch(t *testing.T) {
	ctx := context.Background()
	uc := NewMovieUseCase(testutil.NewFakeRepo(), testutil.NewTestRedis(t))
	res, err := uc.Search(ctx, "unknown")
	require.NoError(t, err)
	assert.Empty(t, res)
}

func TestSearch_RedisError(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)
	rdb.Close()

	uc := NewMovieUseCase(testutil.NewFakeRepo(), rdb)
	_, err := uc.Search(ctx, "solaris")
	require.Error(t, err)
}

func TestSearch_RepoErrorAfterIDs(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{"getbyids": errors.New("db down")}

	rdb := testutil.NewTestRedis(t)
	rdb.SAdd(ctx, "index:solaris", "1")

	uc := NewMovieUseCase(repo, rdb)
	_, err := uc.Search(ctx, "solaris")
	require.Error(t, err)
}
