package testutil

import (
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// NewTestRedis поднимает in-memory Redis и возвращает клиент.
// Закрывается автоматически через t.Cleanup.
func NewTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	mr := miniredis.RunT(t) // RunT сам вызывает t.Cleanup
	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}
