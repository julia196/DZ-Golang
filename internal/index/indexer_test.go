package index

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil"
)

func TestBuildIndex_Basic(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)

	movies := []domain.Movie{
		{ID: 1, Title: "Solaris", Director: "Tarkovsky"},
		{ID: 2, Title: "Stalker", Director: "Tarkovsky"},
	}
	require.NoError(t, BuildIndex(ctx, rdb, movies))

	ids, err := rdb.SMembers(ctx, "index:solaris").Result()
	require.NoError(t, err)
	assert.Equal(t, []string{"1"}, ids)

	ids, err = rdb.SMembers(ctx, "index:tarkovsky").Result()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"1", "2"}, ids)

	raw, err := rdb.Get(ctx, "cache:movies:all").Result()
	require.NoError(t, err)
	var cached []domain.Movie
	require.NoError(t, json.Unmarshal([]byte(raw), &cached))
	assert.Len(t, cached, 2)
}

func TestBuildIndex_ClearsOldSearchCache(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)
	rdb.Set(ctx, "cache:search:old", "stale", 0)
	rdb.Set(ctx, "cache:search:foo", "stale", 0)

	require.NoError(t, BuildIndex(ctx, rdb, []domain.Movie{{ID: 1, Title: "X", Director: "Y"}}))

	n, err := rdb.Exists(ctx, "cache:search:old", "cache:search:foo").Result()
	require.NoError(t, err)
	assert.Equal(t, int64(0), n)
}

func TestBuildIndex_EmptyMovies(t *testing.T) {
	ctx := context.Background()
	rdb := testutil.NewTestRedis(t)
	require.NoError(t, BuildIndex(ctx, rdb, nil))
}

func TestExtractWords(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"Solaris", []string{"solaris"}},
		{"Solaris Tarkovsky", []string{"solaris", "tarkovsky"}},
		{"Solaris, Tarkovsky!", []string{"solaris", "tarkovsky"}},
		{"", []string{}},
		{"!!!", []string{}},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, extractWords(c.in), "in=%q", c.in)
	}
}
