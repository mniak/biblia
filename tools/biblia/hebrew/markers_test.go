package hebrew

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkerOfObject(t *testing.T) {
	for _, ref := range []string{"", "GEN.2.3.4.1", "EXO.5.6.7.3", "invalid"} {
		current := SourceSegment{Ref: ref, Lang: "H", Lemma: "853", Morph: "To"}
		assert.Equal(t, ObjectMarker, MarkerOf(current, SourceSegment{}), ref)
		assert.Equal(t, ObjectMarker, MarkerOf(current, SourceSegment{Lang: "G", Morph: "N"}), ref)
	}
	for _, test := range []struct{ lang, lemma, morph string }{
		{"H", "854", "To"}, {"H", "854", "R"}, {"H", "853", "R"}, {"H", "1", "To"},
		{"H", "853", "ToX"}, {"H", "853", ""}, {"H", "0853", "To"},
		{"A", "853", "To"}, {"G", "853", "To"}, {"", "853", "To"}, {"X", "853", "To"}, {"h", "853", "To"},
	} {
		current := SourceSegment{Lang: test.lang, Lemma: test.lemma, Morph: test.morph}
		assert.Equal(t, NoMarker, MarkerOf(current, SourceSegment{}), "%+v", test)
	}
}

func TestMarkerOfParagogicHe(t *testing.T) {
	current := SourceSegment{Ref: "GEN.2.3.4.3", Lang: "H", Lemma: "1886j", Morph: "Sh"}
	previous := SourceSegment{Ref: "GEN.2.3.4.2", Lang: "H", Lemma: "123", Morph: "Vqv2ms"}
	for _, stem := range strings.Fields("q N p P h H t Q o O r m M k K i l L f D j u c v z") {
		for _, ending := range []string{"2ms", "2fs", "2mp", "2fp"} {
			previous.Morph = "V" + stem + "v" + ending
			assert.Equal(t, ParagogicHe, MarkerOf(current, previous), previous.Morph)
		}
	}
	for _, morph := range []string{
		"", "Ncmsa", "R", "Vqj2ms", "Vqp2ms", "Vvp2ms", "V", "Vqv", "Vqv2m", "Vqv2msx",
		"Vxv2ms", "V v2ms", "Vqv1ms", "Vqv3ms", "Vqv2cs", "Vqv2cp", "Vqv2xs", "Vqv2md",
		"HVqv2ms", "vqv2ms", "VqV2ms", "Vqv2ms ", " Vqv2ms", "Vév2ms",
	} {
		previous.Morph = morph
		assert.Equal(t, NoMarker, MarkerOf(current, previous), morph)
	}
	previous.Morph = "Vqv2ms"
	assert.Equal(t, NoMarker, MarkerOf(current, SourceSegment{}))
	for _, lang := range []string{"A", "G", "", "X", "h"} {
		changed := current
		changed.Lang = lang
		assert.Equal(t, NoMarker, MarkerOf(changed, previous), "current language %q", lang)
		changed = previous
		changed.Lang = lang
		assert.Equal(t, NoMarker, MarkerOf(current, changed), "previous language %q", lang)
	}
	for _, test := range []struct{ lemma, morph string }{
		{"1886c", "Sd"}, {"1886c", "Sh"}, {"1886j", "Sd"}, {"1886j", "ShX"}, {"1886j", ""}, {"", "Sh"},
	} {
		changed := current
		changed.Lemma, changed.Morph = test.lemma, test.morph
		assert.Equal(t, NoMarker, MarkerOf(changed, previous), "%+v", test)
	}
}

func TestMarkerOfParagogicHeReferences(t *testing.T) {
	current := SourceSegment{Ref: "GEN.2.3.4.3", Lang: "H", Lemma: "1886j", Morph: "Sh"}
	previous := SourceSegment{Ref: "GEN.2.3.4.2", Lang: "H", Morph: "Vqv2ms"}
	for _, ref := range []string{
		"EXO.2.3.4.2", "GEN.1.3.4.2", "GEN.2.2.4.2", "GEN.2.3.5.2",
		"GEN.2.3.4.3", "GEN.2.3.4.4", "GEN.2.3.4.1", "GEN.02.3.4.2",
	} {
		changed := previous
		changed.Ref = ref
		assert.Equal(t, NoMarker, MarkerOf(current, changed), ref)
	}
	invalid := []string{"", "GEN", "GEN.2.3.4", "GEN.2.3.4.2.1", ".2.3.4.2"}
	for part := 1; part < 5; part++ {
		for _, value := range []string{"", "0", "-1", "+2", " 2", "2 ", "x", "２", "2.0", "999999999999999999999999999999"} {
			parts := []string{"GEN", "2", "3", "4", "2"}
			parts[part] = value
			invalid = append(invalid, strings.Join(parts, "."))
		}
	}
	for _, ref := range invalid {
		changed := previous
		changed.Ref = ref
		assert.Equal(t, NoMarker, MarkerOf(current, changed), "previous %q", ref)
		changed = current
		changed.Ref = ref
		assert.Equal(t, NoMarker, MarkerOf(changed, previous), "current %q", ref)
	}
	current.Ref, previous.Ref = "EXO.01.02.03.03", "EXO.01.02.03.02"
	assert.Equal(t, ParagogicHe, MarkerOf(current, previous))
}
