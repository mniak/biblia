package pipeline

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFillGlossary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	require.NoError(t, writeGlossary(path, []GlossaryEntry{
		{Lemma: "1", Translation: "meu"},
		{Lemma: "2", Translation: Omit},
		{Lemma: "3"},
		{Lemma: "4"},
	}))
	suggest := func(e GlossaryEntry) string {
		if e.Lemma == "4" {
			return ""
		}
		return "sugestão"
	}

	filled, err := FillGlossary(path, suggest)

	require.NoError(t, err)
	require.Len(t, filled, 1)
	assert.Equal(t, "3", filled[0].Lemma)
	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	var got []string
	for _, e := range entries {
		got = append(got, e.Translation)
	}
	assert.Equal(t, []string{"meu", "-", "sugestão", ""}, got)
}
