package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mygo/internal/domain"
)

// MoviesRepository — доступ к таблице movies.
type MoviesRepository interface {
	Upsert(ctx context.Context, m domain.Movie) error
	UpsertMany(ctx context.Context, ms []domain.Movie) error
	GetRange(ctx context.Context, from, to int) ([]domain.Movie, error)
	GetMax(ctx context.Context) (domain.Movie, error)
	GetAll(ctx context.Context) ([]domain.Movie, error)
	GetByIDs(ctx context.Context, ids []int) ([]domain.Movie, error)
	Ping(ctx context.Context) error
}

type moviesRepo struct {
	pool *pgxpool.Pool
}

func NewMoviesRepository(pool *pgxpool.Pool) MoviesRepository {
	return &moviesRepo{pool: pool}
}

// upsertQuery — единый SQL для Upsert и upsertChunk.
// При конфликте обновляем ВСЕ поля, включая новые (ДЗ 8):
// так фильмы, которые уже есть в каталоге, получают свежие значения.
const upsertQuery = `
	INSERT INTO movies (
		id, title, year, director,
		genre, duration_minutes, wikidata_id, poster_image_url, ratings,
		updated_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now())
	ON CONFLICT (id) DO UPDATE
	SET title            = EXCLUDED.title,
	    year             = EXCLUDED.year,
	    director         = EXCLUDED.director,
	    genre            = EXCLUDED.genre,
	    duration_minutes = EXCLUDED.duration_minutes,
	    wikidata_id      = EXCLUDED.wikidata_id,
	    poster_image_url = EXCLUDED.poster_image_url,
	    ratings          = EXCLUDED.ratings,
	    updated_at       = now()
`

// selectColumns — общий список колонок для всех SELECT'ов.
const selectColumns = `
	id, title, year, director,
	genre, duration_minutes, wikidata_id, poster_image_url, ratings
`

// scanMovie сканирует одну строку в domain.Movie.
// Новые поля — указатели, pgx корректно обрабатывает NULL.
func scanMovie(row pgx.Row) (domain.Movie, error) {
	var m domain.Movie
	err := row.Scan(
		&m.ID, &m.Title, &m.Year, &m.Director,
		&m.Genre, &m.DurationMinutes, &m.WikidataID, &m.PosterImageURL, &m.Ratings,
	)
	return m, err
}

// scanMovies сканирует строки rows в []domain.Movie.
func scanMovies(rows pgx.Rows) ([]domain.Movie, error) {
	var out []domain.Movie
	for rows.Next() {
		var m domain.Movie
		if err := rows.Scan(
			&m.ID, &m.Title, &m.Year, &m.Director,
			&m.Genre, &m.DurationMinutes, &m.WikidataID, &m.PosterImageURL, &m.Ratings,
		); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	return out, nil
}

// Upsert вставляет фильм или обновляет, если id уже есть.
func (r *moviesRepo) Upsert(ctx context.Context, m domain.Movie) error {
	if r.pool == nil {
		return fmt.Errorf("database is unavailable")
	}
	if _, err := r.pool.Exec(ctx, upsertQuery,
		m.ID, m.Title, m.Year, m.Director,
		m.Genre, m.DurationMinutes, m.WikidataID, m.PosterImageURL, m.Ratings,
	); err != nil {
		return fmt.Errorf("upsert id=%d: %w", m.ID, err)
	}
	return nil
}

// UpsertMany — пачками по 500, чтобы не отправлять гигантский batch.
func (r *moviesRepo) UpsertMany(ctx context.Context, ms []domain.Movie) error {
	if r.pool == nil {
		return fmt.Errorf("database is unavailable")
	}
	const chunkSize = 500
	for start := 0; start < len(ms); start += chunkSize {
		end := start + chunkSize
		if end > len(ms) {
			end = len(ms)
		}
		if err := r.upsertChunk(ctx, ms[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func (r *moviesRepo) upsertChunk(ctx context.Context, ms []domain.Movie) error {
	if len(ms) == 0 {
		return nil
	}
	if r.pool == nil {
		return fmt.Errorf("database is unavailable")
	}
	batch := &pgx.Batch{}
	for _, m := range ms {
		batch.Queue(upsertQuery,
			m.ID, m.Title, m.Year, m.Director,
			m.Genre, m.DurationMinutes, m.WikidataID, m.PosterImageURL, m.Ratings,
		)
	}
	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range ms {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("upsert batch: %w", err)
		}
	}
	return nil
}

// GetRange возвращает фильмы с id в [from; to], сортировка по id.
func (r *moviesRepo) GetRange(ctx context.Context, from, to int) ([]domain.Movie, error) {
	if r.pool == nil {
		return nil, fmt.Errorf("database is unavailable")
	}
	q := `SELECT ` + selectColumns + ` FROM movies WHERE id BETWEEN $1 AND $2 ORDER BY id`
	rows, err := r.pool.Query(ctx, q, from, to)
	if err != nil {
		return nil, fmt.Errorf("query range: %w", err)
	}
	defer rows.Close()
	return scanMovies(rows)
}

// GetMax возвращает фильм с максимальным id.
func (r *moviesRepo) GetMax(ctx context.Context) (domain.Movie, error) {
	if r.pool == nil {
		return domain.Movie{}, fmt.Errorf("database is unavailable")
	}
	q := `SELECT ` + selectColumns + ` FROM movies ORDER BY id DESC LIMIT 1`
	m, err := scanMovie(r.pool.QueryRow(ctx, q))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Movie{}, domain.ErrMovieNotFound
		}
		return domain.Movie{}, fmt.Errorf("query max: %w", err)
	}
	return m, nil
}

// GetAll возвращает все фильмы (используется для построения индекса).
func (r *moviesRepo) GetAll(ctx context.Context) ([]domain.Movie, error) {
	if r.pool == nil {
		return nil, fmt.Errorf("database is unavailable")
	}
	q := `SELECT ` + selectColumns + ` FROM movies`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("query all: %w", err)
	}
	defer rows.Close()
	return scanMovies(rows)
}

// GetByIDs возвращает фильмы по списку id.
func (r *moviesRepo) GetByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	if r.pool == nil {
		return nil, fmt.Errorf("database is unavailable")
	}
	if len(ids) == 0 {
		return []domain.Movie{}, nil
	}
	q := `SELECT ` + selectColumns + ` FROM movies WHERE id = ANY($1)`
	rows, err := r.pool.Query(ctx, q, ids)
	if err != nil {
		return nil, fmt.Errorf("query by ids: %w", err)
	}
	defer rows.Close()
	return scanMovies(rows)
}

func (r *moviesRepo) Ping(ctx context.Context) error {
	if r.pool == nil {
		return fmt.Errorf("database is unavailable")
	}
	return r.pool.Ping(ctx)
}
