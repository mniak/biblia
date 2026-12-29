package pipeline

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

type occurrenceConjugator struct {
	index int
	calls *[]string
}

func (c occurrenceConjugator) Conjugate(base, morph string) (string, bool) {
	*c.calls = append(*c.calls, fmt.Sprintf("%d:conjugate:%s:%s", c.index, base, morph))
	return "inflected", true
}

func (c occurrenceConjugator) Passive(base, morph string) (string, bool) {
	*c.calls = append(*c.calls, fmt.Sprintf("%d:passive:%s:%s", c.index, base, morph))
	return "passive", true
}

func (c occurrenceConjugator) Relative(base, morph string) (string, bool) {
	*c.calls = append(*c.calls, fmt.Sprintf("%d:relative:%s:%s", c.index, base, morph))
	return "relative", true
}

func TestGlossWithConjugatorSelection(t *testing.T) {
	tokens := []Token{
		{Ref: "GEN.1.1.1.1", Lang: "H", Lemma: "1", Morph: "Tn", Text: "א֑"},
		{Ref: "GEN.1.1.2.1", Lang: "H", Lemma: "2", Morph: "Vqj2ms"},
		{Ref: "GEN.1.1.3.1", Lang: "H", Lemma: "2", Morph: "VNj2ms"},
		{Ref: "GEN.1.1.4.1", Lang: "H", Lemma: "3", Morph: "Td"},
		{Ref: "GEN.1.1.4.2", Lang: "H", Lemma: "2", Morph: "Vqrmsa"},
	}
	glossaries := map[string][]GlossaryEntry{Hebrew: {
		{Lemma: "1", Class: ClassParticle, Translation: "literal"},
		{Lemma: "2", Class: ClassVerb, Stem: "qal", Translation: "base"},
	}}
	var calls []string
	var indices []int
	var previous []Glossed
	got := GlossWithConjugator(tokens, glossaries, func(i int, p Glossed) Conjugator {
		indices = append(indices, i)
		previous = append(previous, p)
		return occurrenceConjugator{i, &calls}
	})
	assert.Equal(t, []int{0, 1, 2, 3, 4}, indices)
	assert.Equal(t, append([]Glossed{{}}, got[:len(got)-1]...), previous)
	assert.Equal(t, "literal", previous[1].Translation)
	assert.True(t, previous[1].Pause)
	assert.Equal(t, []string{"1:conjugate:base:Vqj2ms", "2:passive:base:VNj2ms", "4:relative:base:Vqrmsa"}, calls)
	constant := occurrenceConjugator{0, &calls}
	assert.Equal(t, Gloss(tokens, glossaries, constant), GlossWithConjugator(tokens, glossaries, func(int, Glossed) Conjugator { return constant }))
	assert.Empty(t, GlossWithConjugator(nil, nil, func(int, Glossed) Conjugator {
		t.Fatal("selection called without tokens")
		return constant
	}))
}
