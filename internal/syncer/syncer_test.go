package syncer

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil"
)

type fakeProvider struct {
	movies map[int]domain.Movie
	maxID  int
	failOn map[int]error
}

func (f *fakeProvider) GetMovie(ctx context.Context, id int) (domain.Movie, error) {
	if err := ctx.Err(); err != nil {
		return domain.Movie{}, err
	}
	if err, ok := f.failOn[id]; ok {
		return domain.Movie{}, err
	}
	if id < 1 || id > f.maxID {
		return domain.Movie{}, domain.ErrMovieNotFound
	}
	if m, ok := f.movies[id]; ok {
		return m, nil
	}
	return domain.Movie{ID: id, Title: "M"}, nil
}

func TestRun_HappyPath(t *testing.T) {
	repo := testutil.NewFakeRepo()
	require.NoError(t, Run(context.Background(), &fakeProvider{maxID: 5}, repo))
	assert.Equal(t, 5, repo.Count())
}

func TestRun_DBUpToDate(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	_ = repo.Upsert(ctx, domain.Movie{ID: 5})
	require.NoError(t, Run(ctx, &fakeProvider{maxID: 5}, repo))
	assert.Equal(t, 1, repo.Count())
}

func TestRun_PartialDB(t *testing.T) {
	ctx := context.Background()
	repo := testutil.NewFakeRepo()
	for i := 1; i <= 3; i++ {
		_ = repo.Upsert(ctx, domain.Movie{ID: i})
	}
	require.NoError(t, Run(ctx, &fakeProvider{maxID: 5}, repo))
	assert.Equal(t, 5, repo.Count())
}

func TestRun_GetMaxFails(t *testing.T) {
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{"getmax": errors.New("db down")}
	err := Run(context.Background(), &fakeProvider{maxID: 5}, repo)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "get max id in db")
}

func TestRun_UpsertFails(t *testing.T) {
	repo := testutil.NewFakeRepo()
	repo.FailMap = map[string]error{"upsert": errors.New("disk full")}
	err := Run(context.Background(), &fakeProvider{maxID: 3}, repo)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save")
}

func TestRun_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Run(ctx, &fakeProvider{maxID: 5}, testutil.NewFakeRepo())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "find last id on stand")
}

func TestRun_SkipsNon404DuringSync(t *testing.T) {
	provider := &fakeProvider{maxID: 5, failOn: map[int]error{3: errors.New("transient")}}
	repo := testutil.NewFakeRepo()
	require.NoError(t, Run(context.Background(), provider, repo))
	assert.Equal(t, 4, repo.Count())
}

func TestRun_Skips404DuringSync(t *testing.T) {
	provider := &fakeProvider{maxID: 5, failOn: map[int]error{3: domain.ErrMovieNotFound}}
	repo := testutil.NewFakeRepo()
	require.NoError(t, Run(context.Background(), provider, repo))
	assert.Equal(t, 4, repo.Count())
}

func TestRun_FindLastIDFails(t *testing.T) {
	provider := &fakeProvider{maxID: 5, failOn: map[int]error{1: errors.New("network down")}}
	err := Run(context.Background(), provider, testutil.NewFakeRepo())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "find last id on stand")
}

func TestFindLastID_OneMovie(t *testing.T) {
	id, err := findLastID(context.Background(), &fakeProvider{maxID: 1})
	require.NoError(t, err)
	assert.Equal(t, 1, id)
}

func TestFindLastID_ExactPower(t *testing.T) {
	id, err := findLastID(context.Background(), &fakeProvider{maxID: 10})
	require.NoError(t, err)
	assert.Equal(t, 10, id)
}

func TestFindLastID_Error(t *testing.T) {
	provider := &fakeProvider{maxID: 5, failOn: map[int]error{1: errors.New("boom")}}
	_, err := findLastID(context.Background(), provider)
	require.Error(t, err)
}
