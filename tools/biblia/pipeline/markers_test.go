package pipeline

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/stretchr/testify/assert"
)

func TestMarkerImperativeStemsMatchClassification(t *testing.T) {
	current := hebrew.SourceSegment{Ref: "GEN.1.1.1.2", Lang: "H", Lemma: "1886j", Morph: "Sh"}
	for stem := 0; stem < 256; stem++ {
		previous := hebrew.SourceSegment{Ref: "GEN.1.1.1.1", Lang: "H", Morph: "V" + string([]byte{byte(stem)}) + "v2ms"}
		_, known := hebrewStems[byte(stem)]
		assert.Equal(t, known, hebrew.MarkerOf(current, previous) == hebrew.ParagogicHe, "stem %q", byte(stem))
	}
}
