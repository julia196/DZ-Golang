package movie

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestMovieGetters(t *testing.T) {
	m := &Movie{Num: 1, Title: "Solaris", Img: "https://example.com/p.jpg"}
	assert.Equal(t, int32(1), m.GetNum())
	assert.Equal(t, "Solaris", m.GetTitle())
	assert.Equal(t, "https://example.com/p.jpg", m.GetImg())
}

func TestMovieGetters_Nil(t *testing.T) {
	var m *Movie
	assert.Equal(t, int32(0), m.GetNum())
	assert.Equal(t, "", m.GetTitle())
	assert.Equal(t, "", m.GetImg())
}

func TestFailedIDGetters(t *testing.T) {
	f := &FailedID{Id: 5, Reason: "boom"}
	assert.Equal(t, int32(5), f.GetId())
	assert.Equal(t, "boom", f.GetReason())

	var nilF *FailedID
	assert.Equal(t, int32(0), nilF.GetId())
	assert.Equal(t, "", nilF.GetReason())
}

func TestLoadMoviesRequestGetters(t *testing.T) {
	r := &LoadMoviesRequest{From: 1, To: 10}
	assert.Equal(t, int32(1), r.GetFrom())
	assert.Equal(t, int32(10), r.GetTo())

	var nilR *LoadMoviesRequest
	assert.Equal(t, int32(0), nilR.GetFrom())
	assert.Equal(t, int32(0), nilR.GetTo())
}

func TestLoadMoviesResponseGetters(t *testing.T) {
	resp := &LoadMoviesResponse{
		Movies:     []*Movie{{Num: 1}, {Num: 2}},
		MissingIds: []int32{3, 4},
		FailedIds:  []*FailedID{{Id: 5, Reason: "x"}},
	}
	assert.Len(t, resp.GetMovies(), 2)
	assert.Equal(t, []int32{3, 4}, resp.GetMissingIds())
	assert.Len(t, resp.GetFailedIds(), 1)

	var nilResp *LoadMoviesResponse
	assert.Nil(t, nilResp.GetMovies())
	assert.Nil(t, nilResp.GetMissingIds())
	assert.Nil(t, nilResp.GetFailedIds())
}

func TestMarshalUnmarshal_Movie(t *testing.T) {
	m := &Movie{Num: 1, Title: "X", Img: "img"}
	b, err := proto.Marshal(m)
	require.NoError(t, err)

	var got Movie
	require.NoError(t, proto.Unmarshal(b, &got))
	assert.Equal(t, m.Num, got.Num)
	assert.Equal(t, m.Title, got.Title)
	assert.Equal(t, m.Img, got.Img)
}

func TestMarshalUnmarshal_LoadMoviesResponse(t *testing.T) {
	resp := &LoadMoviesResponse{
		Movies:     []*Movie{{Num: 1, Title: "A"}},
		MissingIds: []int32{2},
		FailedIds:  []*FailedID{{Id: 3, Reason: "r"}},
	}
	b, err := proto.Marshal(resp)
	require.NoError(t, err)

	var got LoadMoviesResponse
	require.NoError(t, proto.Unmarshal(b, &got))
	assert.Len(t, got.Movies, 1)
	assert.Equal(t, int32(1), got.Movies[0].Num)
}

func TestStringResetProtoReflect(t *testing.T) {
	m := &Movie{Num: 1, Title: "X"}
	assert.NotEmpty(t, m.String())
	assert.Contains(t, m.String(), "X")
	assert.NotNil(t, m.ProtoReflect())

	m.Reset()
	assert.Equal(t, int32(0), m.Num)
	assert.Empty(t, m.Title)
}

func TestFileDescriptor(t *testing.T) {
	fd := File_movie_proto
	require.NotNil(t, fd)
	assert.Equal(t, "movie.proto", fd.Path())
}
