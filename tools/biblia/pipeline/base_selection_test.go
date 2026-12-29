package pipeline

import (
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGlossWithBaseSelection(t *testing.T) {
	c := conjugator(t)
	tokens := []Token{{Lang: "H", Lemma: "3381", Morph: "Vqw3fs"}, {Lang: "H", Lemma: "3381", Morph: "VHp3ms"}, {Lang: "H", Lemma: "5307", Morph: "Vqw3fs"}, {Lang: "H", Lemma: "7788", Morph: "Vqw3fs"}}
	entries := []GlossaryEntry{{Lemma: "3381", Class: ClassVerb, Stem: "qal", Translation: "cair"}, {Lemma: "5307", Class: ClassVerb, Stem: "qal", Translation: "cair"}, {Lemma: "7788", Class: ClassVerb, Stem: "qal", Translation: "descer"}}
	glossaries := map[string][]GlossaryEntry{Hebrew: entries}
	original := slices.Clone(entries)
	source := slices.Clone(tokens)
	selectC := func(int, Glossed) Conjugator { return c }
	identity, err := GlossWithBaseSelection(tokens, glossaries, selectC, func(b []string) ([]string, error) {
		assert.Equal(t, []string{"cair", "", "cair", "descer"}, b)
		return b, nil
	})
	require.NoError(t, err)
	assert.Equal(t, Gloss(tokens, glossaries, c), identity)
	got, err := GlossWithBaseSelection(tokens, glossaries, selectC, func(b []string) ([]string, error) { b[0] = "descer"; return b, nil })
	require.NoError(t, err)
	want := slices.Clone(identity)
	want[0].Translation = "desceu"
	assert.Equal(t, want, got)
	assert.Contains(t, got[1].Translation, "caído")
	assert.Equal(t, "caiu", got[2].Translation)
	assert.Equal(t, "desceu", got[3].Translation)
	assert.Equal(t, original, entries)
	assert.Equal(t, source, tokens)
	got, err = GlossWithBaseSelection(tokens, glossaries, selectC, func([]string) ([]string, error) { return nil, errors.New("selection failed") })
	require.ErrorContains(t, err, "selection failed")
	assert.Nil(t, got)
	got, err = GlossWithBaseSelection(tokens, glossaries, selectC, func(b []string) ([]string, error) { return b[:1], nil })
	require.ErrorContains(t, err, "entries")
	assert.Nil(t, got)
}
