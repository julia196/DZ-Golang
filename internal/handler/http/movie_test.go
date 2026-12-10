package handlerhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
	"mygo/internal/testutil/ucfake"
	"mygo/internal/usecase"
)

func TestLoadMovies_MissingParams(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/load-movies", nil)
	rec := httptest.NewRecorder()
	h.LoadMovies(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLoadMovies_NonIntParams(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=x&to=5", nil)
	rec := httptest.NewRecorder()
	h.LoadMovies(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLoadMovies_InvalidRange(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return nil, domain.ErrInvalidRange
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=0&to=5", nil)
	rec := httptest.NewRecorder()
	h.LoadMovies(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestLoadMovies_InternalError(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return nil, errors.New("db down")
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=5", nil)
	rec := httptest.NewRecorder()
	h.LoadMovies(rec, req)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestLoadMovies_OK(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return &usecase.LoadResult{Movies: []domain.Movie{{ID: 1, Title: "A"}}}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/load-movies?from=1&to=5", nil)
	rec := httptest.NewRecorder()
	h.LoadMovies(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	var out []domain.Movie
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
	assert.Len(t, out, 1)
}

func TestLastMovie_NotFound(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, domain.ErrMovieNotFound
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()
	h.LastMovie(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestLastMovie_Timeout(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, context.DeadlineExceeded
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()
	h.LastMovie(rec, req)
	assert.Equal(t, http.StatusGatewayTimeout, rec.Code)
}

func TestLastMovie_Unavailable(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, errors.New("conn refused")
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()
	h.LastMovie(rec, req)
	assert.Equal(t, http.StatusBadGateway, rec.Code)
}

func TestLastMovie_OK(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{ID: 7, Title: "X"}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/last-movie", nil)
	rec := httptest.NewRecorder()
	h.LastMovie(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	var m domain.Movie
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &m))
	assert.Equal(t, 7, m.ID)
}
