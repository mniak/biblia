package hebrew

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNegativeJussiveMorphology(t *testing.T) {
	negative := SourceSegment{Ref: "EXO.2.3.4.1", Lang: "H", Lemma: "408", Morph: "Tn"}
	current := SourceSegment{Ref: "EXO.2.3.5.1", Lang: "H"}
	for _, lemma := range []string{"123", "456"} {
		current.Lemma = lemma
		for _, stem := range strings.Fields("q N p P h H t Q o O r m M k K i l L f D j u c v z") {
			for _, ending := range []string{"2ms", "2fs", "2mp", "2fp", "3ms", "3fs", "3mp", "3fp"} {
				current.Morph = "V" + stem + "j" + ending
				assert.True(t, NegativeJussive(current, negative, nil, false), current.Morph)
			}
		}
	}
	for _, morph := range []string{"", "V", "Vqj2m", "Vqj2msx", "HVqj2ms", "Vqj1ms", "Vqj1cs", "Vqj2cs", "Vqj3cp", "Vqj3md", "Vxj2ms", "Vqv2ms", "Vqi2fs", "Vqh1cs", "Vjp2ms", "vqj2ms", "VqJ2ms", "Vqj2ms ", " Véj2ms", "Véj2s", "Ncmsa"} {
		current.Morph = morph
		assert.False(t, NegativeJussive(current, negative, nil, false), morph)
	}
	current.Morph = "Vqj2ms"
	for _, lang := range []string{"", "A", "G", "h", "unknown"} {
		changed := current
		changed.Lang = lang
		assert.False(t, NegativeJussive(changed, negative, nil, false), lang)
		changed = negative
		changed.Lang = lang
		assert.False(t, NegativeJussive(current, changed, nil, false), lang)
	}
	for _, lemma := range []string{"", "3808", "0408", "408 "} {
		changed := negative
		changed.Lemma = lemma
		assert.False(t, NegativeJussive(current, changed, nil, false), lemma)
	}
	for _, morph := range []string{"", "R", "TnX", "tn"} {
		changed := negative
		changed.Morph = morph
		assert.False(t, NegativeJussive(current, changed, nil, false), morph)
	}
	assert.False(t, NegativeJussive(current, negative, nil, true))
}

func TestNegativeJussiveReferences(t *testing.T) {
	current := SourceSegment{Ref: "EXO.2.3.5.1", Lang: "H", Morph: "Vqj2ms"}
	negative := SourceSegment{Ref: "EXO.2.3.4.1", Lang: "H", Lemma: "408", Morph: "Tn"}
	for _, ref := range []string{"GEN.2.3.5.1", "EXO.1.3.5.1", "EXO.2.2.5.1", "EXO.02.3.5.1", "EXO.2.03.5.1", "EXO.2.3.4.1", "EXO.2.3.3.1", "EXO.2.3.6.1", "EXO.2.3.5.2"} {
		changed := current
		changed.Ref = ref
		assert.False(t, NegativeJussive(changed, negative, nil, false), ref)
	}
	changed := negative
	changed.Ref = "EXO.2.3.4.2"
	assert.False(t, NegativeJussive(current, changed, nil, false))
	invalid := []string{"", "EXO", "EXO.2.3.4", "EXO.2.3.4.1.1", ".2.3.4.1"}
	for part := 1; part < 5; part++ {
		for _, value := range []string{"", "0", "-1", "+1", " 1", "1 ", "x", "１", "99999999999999999999999999"} {
			parts := []string{"EXO", "2", "3", "4", "1"}
			parts[part] = value
			invalid = append(invalid, strings.Join(parts, "."))
		}
	}
	for _, ref := range invalid {
		changed := current
		changed.Ref = ref
		assert.False(t, NegativeJussive(changed, negative, nil, false), "current %q", ref)
		changed = negative
		changed.Ref = ref
		assert.False(t, NegativeJussive(current, changed, nil, false), "negative %q", ref)
		assert.False(t, NegativeJussive(current, negative, &changed, false), "before %q", ref)
	}
	for _, ref := range []string{"EXO.2.3.4.1", "EXO.2.3.4.2"} {
		before := SourceSegment{Ref: ref}
		assert.False(t, NegativeJussive(current, negative, &before, false), ref)
	}
	for _, ref := range []string{"EXO.2.3.3.1", "GEN.1.1.1.1", "EXO.2.2.4.1"} {
		before := SourceSegment{Ref: ref, Lang: "G"}
		assert.True(t, NegativeJussive(current, negative, &before, false), ref)
	}
	current.Ref, negative.Ref = "EXO.02.03.05.01", "EXO.02.03.04.01"
	assert.True(t, NegativeJussive(current, negative, nil, false))
}
