package domain

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrorsWrapping(t *testing.T) {
	assert.ErrorIs(t, fmt.Errorf("ctx: %w", ErrMovieNotFound), ErrMovieNotFound)
	assert.ErrorIs(t, fmt.Errorf("ctx: %w", ErrInvalidRange), ErrInvalidRange)
	assert.False(t, errors.Is(ErrMovieNotFound, ErrInvalidRange))
}
