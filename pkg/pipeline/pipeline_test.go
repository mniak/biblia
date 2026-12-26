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
		{Lemma: "1961", Freq: 0, Translation: "ser"},
		{Lemma: "559", Freq: 1},
		{Lemma: "c", Freq: 2, Translation: "e"},
	}, entries)
}

func TestUpdateGlossary_HebrewAlphabeticalOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	require.NoError(t, UpdateGlossary(path, []Token{
		{Lemma: "1", Text: "בָּא"},
		{Lemma: "2", Text: "אָם"},
		{Lemma: "3", Text: "אֵמָה"},
		{Lemma: "4", Text: "אָב"},
	}))

	entries, err := ReadGlossary(path)

	require.NoError(t, err)
	var lemmas []string
	for _, e := range entries {
		lemmas = append(lemmas, e.Lemma)
	}
	assert.Equal(t, []string{"4", "2", "3", "1"}, lemmas)
}

func TestGlossAndRender(t *testing.T) {
	tokens := []Token{
		{Ref: "RUT.1.1.1.1", Lemma: "c"},
		{Ref: "RUT.1.1.2.1", Lemma: "853"},
		{Ref: "RUT.1.1.3.1", Lemma: "7458", Text: "רָעָ֖ב"},
		{Ref: "RUT.1.2.1.1", Lemma: "c", KQ: Ketiv},
		{Ref: "RUT.1.2.2.1", Lemma: "c", KQ: Qere},
	}
	glossary := []GlossaryEntry{{Lemma: "c", Translation: "e"}, {Lemma: "853", Translation: Omit}}

	text, coverage, err := Render(Gloss(tokens, glossary))

	require.NoError(t, err)
	assert.Equal(t, "RUT 1:1\te raab\nRUT 1:2\te\n", text)
	assert.Equal(t, Coverage{Translated: 3, Total: 4}, coverage)
}

func TestRender_UntranslatedSegmentsRebuildTheWord(t *testing.T) {
	text, _, err := Render([]Glossed{
		{Ref: "RUT.1.1.1.1", Text: "וַ"},
		{Ref: "RUT.1.1.1.2", Text: "יְהִ֗י"},
		{Ref: "RUT.1.1.2.1", Text: "בִּ", Translation: "em"},
		{Ref: "RUT.1.1.2.2", Text: "ימֵי֙"},
		{Ref: "RUT.1.1.3.1", Text: "\u05e9\u05c1\u05b0\u05e4\u05b9\u05a3\u05d8"},
	})

	require.NoError(t, err)
	assert.Equal(t, "RUT 1:1\twayᵉhi em yme shᵉpot\n", text)
}
