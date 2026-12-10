package testutil

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	"mygo/movie"
)

const bufSize = 1024 * 1024

// NewBufconnServer поднимает gRPC-сервер в памяти и возвращает клиентский коннект.
// Покрывает код movie.pb.go (Marshal/Unmarshal, регистрацию сервиса).
func NewBufconnServer(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(bufSize)
	srv := grpc.NewServer()
	register(srv)
	go func() {
		_ = srv.Serve(lis)
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// MustMovieClient создаёт клиент movie.MovieServiceClient поверх bufconn.
func MustMovieClient(t *testing.T, register func(*grpc.Server)) movie.MovieServiceClient {
	t.Helper()
	return movie.NewMovieServiceClient(NewBufconnServer(t, register))
}
