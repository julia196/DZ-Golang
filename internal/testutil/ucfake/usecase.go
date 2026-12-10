package ucfake

import (
	"context"

	"mygo/internal/domain"
	"mygo/internal/usecase"
)

// FakeUseCase — фейковый usecase.MovieUseCase для тестов handler'ов.
type FakeUseCase struct {
	LoadFunc   func(ctx context.Context, from, to int) (*usecase.LoadResult, error)
	LastFunc   func(ctx context.Context) (domain.Movie, error)
	SearchFunc func(ctx context.Context, q string) ([]domain.Movie, error)
}

func (f *FakeUseCase) LoadMovies(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
	if f.LoadFunc != nil {
		return f.LoadFunc(ctx, from, to)
	}
	return &usecase.LoadResult{Movies: []domain.Movie{}}, nil
}

func (f *FakeUseCase) GetLastMovie(ctx context.Context) (domain.Movie, error) {
	if f.LastFunc != nil {
		return f.LastFunc(ctx)
	}
	return domain.Movie{}, domain.ErrMovieNotFound
}

func (f *FakeUseCase) Search(ctx context.Context, q string) ([]domain.Movie, error) {
	if f.SearchFunc != nil {
		return f.SearchFunc(ctx, q)
	}
	return []domain.Movie{}, nil
}
