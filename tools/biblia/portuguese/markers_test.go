package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/stretchr/testify/assert"
)

func TestOmitMarker(t *testing.T) {
	assert.True(t, OmitMarker(hebrew.ObjectMarker))
	assert.True(t, OmitMarker(hebrew.ParagogicHe))
	assert.False(t, OmitMarker(hebrew.NoMarker))
	assert.False(t, OmitMarker(hebrew.Marker(255)))
}
