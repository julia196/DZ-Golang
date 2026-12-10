package docs

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSwaggerInfoInitialized(t *testing.T) {
	assert.NotNil(t, SwaggerInfo)
	assert.NotEmpty(t, SwaggerInfo.Title)
	assert.Equal(t, "1.0", SwaggerInfo.Version)
	assert.Equal(t, "/", SwaggerInfo.BasePath)
}
