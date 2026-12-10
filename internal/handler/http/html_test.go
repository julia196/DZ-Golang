package handlerhttp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"mygo/internal/domain"
	"mygo/internal/testutil/ucfake"
)

func TestIndex_RendersForm(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.Index(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	body := rec.Body.String()
	assert.Contains(t, body, `<form`)
	assert.Contains(t, body, `name="q"`)
	assert.Contains(t, body, `action="/results"`)
}

func TestIndex_NotFoundOnOtherPath(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()
	h.Index(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestSearchResults_ShowsMatches(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return []domain.Movie{{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/results?q=Solaris", nil)
	rec := httptest.NewRecorder()
	h.SearchResults(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/html; charset=utf-8", rec.Header().Get("Content-Type"))
	body := rec.Body.String()
	assert.Contains(t, body, "Solaris")
	assert.Contains(t, body, "Tarkovsky")
	assert.Contains(t, body, "1972")
}

func TestSearchResults_EmptyMessage(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return []domain.Movie{}, nil
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/results?q=zzz", nil)
	rec := httptest.NewRecorder()
	h.SearchResults(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	body := rec.Body.String()
	assert.True(t,
		strings.Contains(body, "ничего не найдено") || strings.Contains(body, "не найдено"),
		"должно быть сообщение: %s", body,
	)
}

func TestSearchResults_NoQuery(t *testing.T) {
	h := NewMovieHandler(&ucfake.FakeUseCase{})
	req := httptest.NewRequest(http.MethodGet, "/results", nil)
	rec := httptest.NewRecorder()
	h.SearchResults(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "поисковый запрос")
}

func TestSearchResults_Error(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		SearchFunc: func(ctx context.Context, q string) ([]domain.Movie, error) {
			return nil, errors.New("redis down")
		},
	}
	h := NewMovieHandler(uc)
	req := httptest.NewRequest(http.MethodGet, "/results?q=x", nil)
	rec := httptest.NewRecorder()
	h.SearchResults(rec, req)
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
