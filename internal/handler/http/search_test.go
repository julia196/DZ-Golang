package handlerhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil/ucfake"
)

func TestSearch_OK(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return []domain.Movie{
				{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"},
			}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/search?q=Solaris", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var out []domain.Movie
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	require.Len(t, out, 1)
	assert.Equal(t, "Solaris", out[0].Title)
}

func TestSearch_EmptyResult(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return []domain.Movie{}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/search?q=zzz", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	var out []domain.Movie
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	assert.Empty(t, out)
}

func TestSearch_MissingQuery(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/search", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "'q' is required")
}

func TestSearch_WhitespaceOnlyQuery(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/search?q=%20%20%20", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestSearch_QueryIsTrimmed(t *testing.T) {
	var gotQuery string
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			gotQuery = q
			return []domain.Movie{}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/search?q=%20Solaris%20", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "Solaris", gotQuery, "q должен быть обрезан TrimSpace")
}

func TestSearch_Error(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return nil, errors.New("redis down")
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/search?q=x", nil)
	rec := httptest.NewRecorder()
	h.Search(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.True(t,
		strings.Contains(rec.Body.String(), "internal server error"),
		"тело: %s", rec.Body.String(),
	)
}
