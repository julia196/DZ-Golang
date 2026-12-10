package adapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"mygo/internal/domain"
)

func TestGetMovie_AllFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/42/info.0.json", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 42, "title": "Solaris", "year": 1972, "director": "Andrei Tarkovsky",
			"genre": "Sci-Fi", "duration_minutes": 167,
			"wikidata_id": "Q29658",
			"poster_image_url": "https://example.com/p.jpg",
			"ratings": 8.1
		}`))
	}))
	defer srv.Close()

	m, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 42)
	require.NoError(t, err)

	assert.Equal(t, 42, m.ID)
	assert.Equal(t, "Solaris", m.Title)
	assert.Equal(t, 1972, m.Year)
	assert.Equal(t, "Andrei Tarkovsky", m.Director)

	require.NotNil(t, m.Genre)
	assert.Equal(t, "Sci-Fi", *m.Genre)
	require.NotNil(t, m.DurationMinutes)
	assert.Equal(t, 167, *m.DurationMinutes)
	require.NotNil(t, m.WikidataID)
	assert.Equal(t, "Q29658", *m.WikidataID)
	require.NotNil(t, m.PosterImageURL)
	assert.Equal(t, "https://example.com/p.jpg", *m.PosterImageURL)
	require.NotNil(t, m.Ratings)
	assert.InDelta(t, 8.1, *m.Ratings, 0.01)
}

func TestGetMovie_OnlyBasicFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":1,"title":"Old","year":1990,"director":"X"}`))
	}))
	defer srv.Close()

	m, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 1)
	require.NoError(t, err)
	assert.Nil(t, m.Genre)
	assert.Nil(t, m.DurationMinutes)
	assert.Nil(t, m.WikidataID)
	assert.Nil(t, m.PosterImageURL)
	assert.Nil(t, m.Ratings)
}

func TestGetMovie_NullFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":1,"title":"X","year":1990,"director":"Y",
			"genre":null,"duration_minutes":null,"wikidata_id":null,
			"poster_image_url":null,"ratings":null}`))
	}))
	defer srv.Close()

	m, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 1)
	require.NoError(t, err)
	assert.Nil(t, m.Genre)
	assert.Nil(t, m.DurationMinutes)
	assert.Nil(t, m.WikidataID)
	assert.Nil(t, m.PosterImageURL)
	assert.Nil(t, m.Ratings)
}

func TestGetMovie_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 999)
	assert.ErrorIs(t, err, domain.ErrMovieNotFound)
}

func TestGetMovie_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status 500")
}

func TestGetMovie_MalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{not json`))
	}))
	defer srv.Close()

	_, err := NewMovieClient(srv.URL).GetMovie(context.Background(), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode")
}

func TestGetMovie_BadURL(t *testing.T) {
	// URL с пробелом — NewRequestWithContext вернёт ошибку
	c := NewMovieClient("http://bad url/x")
	_, err := c.GetMovie(context.Background(), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "build request")
}

func TestGetMovie_NetworkError(t *testing.T) {
	// Сервер уже закрыт — соединение отвалится
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close()

	_, err := NewMovieClient(url).GetMovie(context.Background(), 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "request id=1")
}

func TestNewMovieClient_TrimsTrailingSlash(t *testing.T) {
	c := NewMovieClient("http://example.com/")
	assert.Equal(t, "http://example.com", c.baseURL)
}
