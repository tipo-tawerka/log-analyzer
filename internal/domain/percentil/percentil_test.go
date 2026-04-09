package percentil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPercentile(t *testing.T) {
	t.Parallel()

	p := NewPercentile()
	assert.NotNil(t, p)
	assert.Equal(t, 0.0, p.GetPercentile(95))
}

func TestAddAndGetPercentile(t *testing.T) {
	t.Parallel()

	p := NewPercentile()
	p.Add(100)
	p.Add(200)
	p.Add(300)
	p.Add(400)
	p.Add(500)

	assert.Equal(t, 100.0, p.GetPercentile(0))
	assert.Equal(t, 300.0, p.GetPercentile(50))
	assert.Equal(t, 500.0, p.GetPercentile(100))
}

func TestGetPercentileSingle(t *testing.T) {
	t.Parallel()

	p := NewPercentile()
	p.Add(42.5)

	assert.Equal(t, 42.5, p.GetPercentile(50))
	assert.Equal(t, 42.5, p.GetPercentile(95))
}
