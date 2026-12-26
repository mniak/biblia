package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateGlossary_KeepsTranslations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	require.NoError(t, UpdateGlossary(path, []Token{{Lemma: "c", Text: "וְ"}, {Lemma: "1961", Text: "הָיָה"}}))
	require.NoError(t, os.WriteFile(path, []byte("lemma\tform\ttranslit\tfreq\ttranslation\nc\t\t\t1\te\n1961\t\t\t1\tser\n"), 0o644))

	require.NoError(t, UpdateGlossary(path, []Token{{Lemma: "c"}, {Lemma: "c"}, {Lemma: "559"}, {Lemma: "1", KQ: Ketiv}}))

	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	assert.Equal(t, []GlossaryEntry{
		{Lemma: "c", Freq: 2, Translation: "e"},
		{Lemma: "559", Freq: 1},
		{Lemma: "1961", Freq: 0, Translation: "ser"},
	}, entries)
}

func TestGlossAndRender(t *testing.T) {
	tokens := []Token{
		{Ref: "RUT.1.1.1.1", Lemma: "c"},
		{Ref: "RUT.1.1.2.1", Lemma: "853"},
		{Ref: "RUT.1.1.3.1", Lemma: "7458", TranslitSimple: "raav"},
		{Ref: "RUT.1.2.1.1", Lemma: "c", KQ: Ketiv},
		{Ref: "RUT.1.2.2.1", Lemma: "c", KQ: Qere},
	}
	glossary := []GlossaryEntry{{Lemma: "c", Translation: "e"}, {Lemma: "853", Translation: Omit}}

	text, coverage, err := Render(Gloss(tokens, glossary))

	require.NoError(t, err)
	assert.Equal(t, "RUT 1:1\te [raav]\nRUT 1:2\te\n", text)
	assert.Equal(t, Coverage{Translated: 3, Total: 4}, coverage)
}
