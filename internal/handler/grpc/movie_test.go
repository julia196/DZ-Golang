package grpchandler_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"mygo/internal/domain"
	grpchandler "mygo/internal/handler/grpc"
	"mygo/internal/testutil"
	"mygo/internal/testutil/ucfake"
	"mygo/internal/usecase"
	"mygo/movie"
)

func setup(t *testing.T, uc usecase.MovieUseCase) movie.MovieServiceClient {
	t.Helper()
	return testutil.MustMovieClient(t, func(s *grpc.Server) {
		movie.RegisterMovieServiceServer(s, grpchandler.NewMovieServer(uc))
	})
}

func TestGRPC_LoadMovies_OK(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return &usecase.LoadResult{
				Movies:     []domain.Movie{{ID: 1, Title: "A", Year: 2000, Director: "D"}},
				MissingIDs: []int{2, 3},
				FailedIDs:  []usecase.FailedID{{ID: 4, Reason: "boom"}},
			}, nil
		},
	}
	resp, err := setup(t, uc).LoadMovies(context.Background(), &movie.LoadMoviesRequest{From: 1, To: 4})
	require.NoError(t, err)
	require.Len(t, resp.Movies, 1)
	assert.Equal(t, int32(1), resp.Movies[0].Num)
	assert.Equal(t, []int32{2, 3}, resp.MissingIds)
	require.Len(t, resp.FailedIds, 1)
	assert.Equal(t, "boom", resp.FailedIds[0].Reason)
}

func TestGRPC_LoadMovies_InvalidRange(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return nil, domain.ErrInvalidRange
		},
	}
	_, err := setup(t, uc).LoadMovies(context.Background(), &movie.LoadMoviesRequest{From: 5, To: 1})
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestGRPC_LoadMovies_Internal(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LoadFunc: func(ctx context.Context, from, to int) (*usecase.LoadResult, error) {
			return nil, errors.New("db down")
		},
	}
	_, err := setup(t, uc).LoadMovies(context.Background(), &movie.LoadMoviesRequest{From: 1, To: 5})
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestGRPC_GetLastMovie_OK(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}, nil
		},
	}
	m, err := setup(t, uc).GetLastMovie(context.Background(), &movie.GetLastMovieRequest{})
	require.NoError(t, err)
	assert.Equal(t, int32(42), m.Num)
	assert.Equal(t, "Solaris", m.Title)
}

func TestGRPC_GetLastMovie_NotFound(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, domain.ErrMovieNotFound
		},
	}
	_, err := setup(t, uc).GetLastMovie(context.Background(), &movie.GetLastMovieRequest{})
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestGRPC_GetLastMovie_DeadlineExceeded(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, context.DeadlineExceeded
		},
	}
	_, err := setup(t, uc).GetLastMovie(context.Background(), &movie.GetLastMovieRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.Unavailable, status.Code(err))
}

func TestGRPC_GetLastMovie_Unavailable(t *testing.T) {
	uc := &ucfake.FakeUseCase{
		LastFunc: func(ctx context.Context) (domain.Movie, error) {
			return domain.Movie{}, errors.New("connection refused")
		},
	}
	_, err := setup(t, uc).GetLastMovie(context.Background(), &movie.GetLastMovieRequest{})
	assert.Equal(t, codes.Unavailable, status.Code(err))
}
