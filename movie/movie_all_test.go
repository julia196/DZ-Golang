package movie

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAllMessageTypes_Descriptor покрывает Descriptor() на всех message-типах
// и, как следствие, file_movie_proto_rawDescGZIP (его вызывает Descriptor).
func TestAllMessageTypes_Descriptor(t *testing.T) {
	types := []struct {
		name string
		msg  interface{ Descriptor() ([]byte, []int) }
	}{
		{"LoadMoviesRequest", &LoadMoviesRequest{}},
		{"LoadMoviesResponse", &LoadMoviesResponse{}},
		{"FailedID", &FailedID{}},
		{"GetLastMovieRequest", &GetLastMovieRequest{}},
		{"Movie", &Movie{}},
	}
	for _, tc := range types {
		t.Run(tc.name, func(t *testing.T) {
			bytes, idx := tc.msg.Descriptor()
			assert.NotEmpty(t, bytes, "raw descriptor bytes должны быть непустыми")
			assert.NotNil(t, idx, "индекс сообщения должен быть не nil")
		})
	}
}

// TestAllMessageTypes_ResetStringProtoMessage покрывает Reset/String/ProtoMessage/ProtoReflect
// на всех типах, у которых они есть.
func TestAllMessageTypes_ResetStringProtoMessage(t *testing.T) {
	t.Run("LoadMoviesRequest", func(t *testing.T) {
		m := &LoadMoviesRequest{From: 1, To: 2}
		assert.NotEmpty(t, m.String())
		m.ProtoMessage()
		assert.NotNil(t, m.ProtoReflect())
		m.Reset()
		assert.Equal(t, int32(0), m.From)
		assert.Equal(t, int32(0), m.To)
	})

	t.Run("LoadMoviesResponse", func(t *testing.T) {
		m := &LoadMoviesResponse{Movies: []*Movie{{Num: 1, Title: "X"}}}
		assert.NotEmpty(t, m.String())
		m.ProtoMessage()
		assert.NotNil(t, m.ProtoReflect())
	})

	t.Run("FailedID", func(t *testing.T) {
		m := &FailedID{Id: 1, Reason: "boom"}
		assert.NotEmpty(t, m.String())
		m.ProtoMessage()
		assert.NotNil(t, m.ProtoReflect())
		m.Reset()
		assert.Equal(t, int32(0), m.Id)
		assert.Empty(t, m.Reason)
	})

	t.Run("GetLastMovieRequest", func(t *testing.T) {
		m := &GetLastMovieRequest{}
		_ = m.String()
		m.ProtoMessage()
		assert.NotNil(t, m.ProtoReflect())
		m.Reset()
	})

	t.Run("Movie", func(t *testing.T) {
		m := &Movie{Num: 1, Title: "X"}
		m.ProtoMessage()
	})
}
