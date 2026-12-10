package cache

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil"
)

func TestSearchIDs_EmptyWords(t *testing.T) {
	rdb := testutil.NewTestRedis(t)
	ids, err := SearchIDs(context.Background(), rdb, nil)
	require.NoError(t, err)
	assert.Nil(t, ids)
}

func TestSearchIDs_ReturnsIntersection(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)

	rdb.SAdd(ctx, "index:solaris", "1", "2")
	rdb.SAdd(ctx, "index:tarkovsky", "1", "3")

	ids, err := SearchIDs(ctx, rdb, []string{"solaris", "tarkovsky"})
	require.NoError(t, err)
	assert.ElementsMatch(t, []int{1}, ids)
}

func TestSetGetCachedSearch(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)

	movies := []domain.Movie{{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}}
	SetCachedSearch(ctx, rdb, "solaris", movies)

	got, ok := GetCachedSearch(ctx, rdb, "solaris")
	require.True(t, ok)
	assert.Equal(t, movies, got)

	_, ok = GetCachedSearch(ctx, rdb, "unknown")
	assert.False(t, ok)
}
