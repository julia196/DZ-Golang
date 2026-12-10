package testutil

import (
	"context"
	"sync"

	"mygo/internal/domain"
	"mygo/internal/repository"
)

// FakeRepo — in-memory реализация repository.MoviesRepository.
type FakeRepo struct {
	mu      sync.Mutex
	movies  map[int]domain.Movie
	FailOn  string           // одиночный метод, который всегда падает
	FailMap map[string]error // набор методов, которые падают с заданной ошибкой
	Err     error            // ошибка для FailOn (если nil — ErrMovieNotFound)
}

var _ repository.MoviesRepository = (*FakeRepo)(nil)

func NewFakeRepo() *FakeRepo {
	return &FakeRepo{movies: make(map[int]domain.Movie)}
}

func (f *FakeRepo) failOn(op string) error {
	if f.FailMap != nil {
		if err, ok := f.FailMap[op]; ok {
			return err
		}
	}
	if f.FailOn == op {
		if f.Err != nil {
			return f.Err
		}
		return domain.ErrMovieNotFound
	}
	return nil
}

func (f *FakeRepo) Upsert(ctx context.Context, m domain.Movie) error {
	if err := f.failOn("upsert"); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.movies[m.ID] = m
	return nil
}

func (f *FakeRepo) UpsertMany(ctx context.Context, ms []domain.Movie) error {
	if err := f.failOn("upsert"); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, m := range ms {
		f.movies[m.ID] = m
	}
	return nil
}

func (f *FakeRepo) GetRange(ctx context.Context, from, to int) ([]domain.Movie, error) {
	if err := f.failOn("getrange"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []domain.Movie{}
	for id := from; id <= to; id++ {
		if m, ok := f.movies[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *FakeRepo) GetMax(ctx context.Context) (domain.Movie, error) {
	if err := f.failOn("getmax"); err != nil {
		return domain.Movie{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var max domain.Movie
	found := false
	for _, m := range f.movies {
		if !found || m.ID > max.ID {
			max, found = m, true
		}
	}
	if !found {
		return domain.Movie{}, domain.ErrMovieNotFound
	}
	return max, nil
}

func (f *FakeRepo) GetAll(ctx context.Context) ([]domain.Movie, error) {
	if err := f.failOn("getall"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]domain.Movie, 0, len(f.movies))
	for _, m := range f.movies {
		out = append(out, m)
	}
	return out, nil
}

func (f *FakeRepo) GetByIDs(ctx context.Context, ids []int) ([]domain.Movie, error) {
	if err := f.failOn("getbyids"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := []domain.Movie{}
	for _, id := range ids {
		if m, ok := f.movies[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *FakeRepo) Ping(ctx context.Context) error {
	return f.failOn("ping")
}

func (f *FakeRepo) Count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.movies)
}
