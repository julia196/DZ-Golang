package movie

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUnimplementedMovieServiceServer(t *testing.T) {
	u := UnimplementedMovieServiceServer{}

	_, err := u.LoadMovies(context.Background(), &LoadMoviesRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.Unimplemented, status.Code(err))

	_, err = u.GetLastMovie(context.Background(), &GetLastMovieRequest{})
	require.Error(t, err)
	assert.Equal(t, codes.Unimplemented, status.Code(err))
}

func TestUnsafeMovieServiceServer(t *testing.T) {
	u := UnimplementedMovieServiceServer{}
	var s MovieServiceServer = &u
	unsafe := UnsafeMovieServiceServer(s)
	assert.NotNil(t, unsafe)
}

func TestRegisterMovieServiceServer(t *testing.T) {
	s := grpc.NewServer()
	defer s.Stop()
	RegisterMovieServiceServer(s, &UnimplementedMovieServiceServer{})
	assert.NotNil(t, s)
}
