package translate

import (
	"slices"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyTranslationChanges(t *testing.T) {
	base := []pipeline.Glossed{
		{Ref: "GEN.1.1.1.1", Lemma: "2050b", Morph: "C", Text: "וְ", Translation: "e"},
		{Ref: "GEN.1.1.1.2", Lemma: "5973", Morph: "R", Text: "א", Translation: "com", Pause: true},
		{Ref: "GEN.1.1.1.3", Lemma: "2967a", Morph: "Sp1cs", Text: "א", Translation: "meu"},
	}
	got := slices.Clone(base)
	require.NoError(t, applyTranslationChanges(got, nil))
	assert.Equal(t, base, got)
	require.NoError(t, applyTranslationChanges(got, []translationChange{{1, pipeline.Omit}, {2, "comigo"}}))
	want := slices.Clone(base)
	want[1].Translation, want[2].Translation = pipeline.Omit, "comigo"
	assert.Equal(t, want, got)
	for _, test := range []struct {
		name    string
		changes []translationChange
		message string
	}{
		{"host conflict", []translationChange{{0, "valid"}, {1, "-"}, {2, "comigo"}, {1, "other"}}, "conflicting translation changes at segment 1 (GEN.1.1.1.2)"},
		{"suffix conflict", []translationChange{{0, "valid"}, {1, "-"}, {2, "comigo"}, {2, "other"}}, "conflicting translation changes at segment 2 (GEN.1.1.1.3)"},
		{"identical conflict", []translationChange{{0, "valid"}, {1, "-"}, {2, "comigo"}, {2, "comigo"}}, "conflicting translation changes"},
		{"negative", []translationChange{{1, "-"}, {2, "comigo"}, {-1, "bad"}}, "index out of range: -1"},
		{"past end", []translationChange{{1, "-"}, {2, "comigo"}, {3, "bad"}}, "index out of range: 3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := slices.Clone(base)
			err := applyTranslationChanges(got, test.changes)
			require.ErrorContains(t, err, test.message)
			assert.Equal(t, base, got)
		})
	}
	require.NoError(t, applyTranslationChanges(nil, nil))
	require.Error(t, applyTranslationChanges(nil, []translationChange{{0, "bad"}}))
}
