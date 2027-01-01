package translate

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func markerConjugator(t *testing.T) (pipeline.Conjugator, func(string) pipeline.Conjugator) {
	t.Helper()
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	conjugator, err := portuguese.Conjugator(tables)
	require.NoError(t, err)
	return conjugator, func(translation string) pipeline.Conjugator { return conjugator.WithNegativeJussive(translation) }
}

func requireGlossTokens(t *testing.T, tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator,
	negativeConjugator func(string) pipeline.Conjugator) []pipeline.Glossed {
	t.Helper()
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	glossed, err := glossTokens(tokens, glossaries, conjugator, negativeConjugator, tables)
	require.NoError(t, err)
	return glossed
}

func TestGlossTokensMarkerPrecedenceAndPreservation(t *testing.T) {
	conjugator, negativeConjugator := markerConjugator(t)
	tokens := []pipeline.Token{
		{Ref: "EXO.2.3.1.1", Lang: "H", Lemma: "853", Morph: "To", Text: "אֵ֑ת"},
		{Ref: "EXO.2.3.1.2", Lang: "H", Lemma: "+Sp3ms", Morph: "Sp3ms", Text: "וֹ"},
		{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "8104", Morph: "Vqv2ms", Text: "שְׁמֹר"},
		{Ref: "EXO.2.3.2.2", Lang: "H", Lemma: "1886j", Morph: "Sh", Text: "ה"},
		{Ref: "EXO.2.3.3.1", Lang: "H", Lemma: "1", Morph: "Vhv2fs", Text: "א"},
		{Ref: "EXO.2.3.3.2", Lang: "H", Lemma: "1886j", Morph: "Sh", Text: "ה"},
		{Ref: "EXO.2.3.4.1", Lang: "H", Lemma: "2", Morph: "Np", Text: "ר֑וּת"},
		{Ref: "EXO.2.3.5.1", Lang: "H", Lemma: "3", Morph: "Ncmsa", Text: "א"},
		{Ref: "EXO.2.3.6.1", Lang: "H", Lemma: "4", Morph: "Ncmsa", Text: "אָב"},
		{Ref: "EXO.2.3.7.1", Lang: "H", Lemma: "854", Morph: "To", Text: "אֵת"},
		{Ref: "EXO.2.3.8.1", Lang: "H", Lemma: "854", Morph: "R", Text: "אֵת"},
		{Ref: "EXO.2.3.9.1", Lang: "H", Lemma: "1886c", Morph: "Sd", Text: "ה"},
		{Ref: "EXO.2.3.10.1", Lang: "H", Lemma: "l", Morph: "R", Text: "לְ"},
		{Ref: "EXO.2.3.11.1", Lang: "H", Lemma: "5", Morph: "Ti", Text: "ה"},
		{Ref: "EXO.2.3.12.1", Lang: "H", Lemma: "853", Morph: "R", Text: "אֵת"},
		{Ref: "EXO.2.3.13.1", Lang: "H", Lemma: "1886j", Morph: "Sh", Text: "ה"},
	}
	for i := range tokens {
		tokens[i].WordID = fmt.Sprintf("morpheme-%d", i)
		tokens[i].LemmaHebrew = "lemma"
		tokens[i].English = "source gloss"
		tokens[i].TranslitAcademic = "academic"
		tokens[i].TranslitSimple = "simple"
	}
	original := slices.Clone(tokens)
	for _, translation := range []string{"editorial choice", "com", "para", "", pipeline.Omit} {
		t.Run(fmt.Sprintf("translation=%q", translation), func(t *testing.T) {
			glossary := []pipeline.GlossaryEntry{
				{Lemma: "853", Class: pipeline.ClassParticle, Translation: translation},
				{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: translation},
				{Lemma: "+Sp3ms", Class: pipeline.ClassParticle, Translation: "dele"},
				{Lemma: "8104", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
				{Lemma: "1", Class: pipeline.ClassVerb, Stem: "hiphil", Translation: "escuta"},
				{Lemma: "2", Class: pipeline.ClassName, Translation: "rute"},
				{Lemma: "3", Class: pipeline.ClassNoun, Translation: "com cuidado para casa"},
				{Lemma: "854", Class: pipeline.ClassParticle, Translation: "com"},
				{Lemma: "1886c", Class: pipeline.ClassParticle, Translation: "para"},
				{Lemma: "l", Class: pipeline.ClassParticle, Translation: "para"},
				{Lemma: "5", Class: pipeline.ClassParticle, Translation: pipeline.Omit},
			}
			originalGlossary := slices.Clone(glossary)
			glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: glossary}
			baseline := pipeline.Gloss(tokens, glossaries, conjugator)
			want := slices.Clone(baseline)
			for _, i := range []int{0, 3, 5} {
				want[i].Translation = pipeline.Omit
			}
			got := requireGlossTokens(t, tokens, glossaries, conjugator, negativeConjugator)
			assert.Equal(t, want, got)
			assert.Equal(t, original, tokens)
			assert.Equal(t, originalGlossary, glossary)
			assert.Equal(t, "guarda", got[2].Translation)
			assert.Equal(t, "escuta", got[4].Translation)
			assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, conjugator, negativeConjugator))
			assert.True(t, got[0].Pause)
			assert.NotEqual(t, tokens[6].Text, got[6].Text)
			path := filepath.Join(t.TempDir(), "glossed.tsv")
			require.NoError(t, pipeline.WriteGlossed(path, got))
			reloaded, err := pipeline.ReadGlossed(path)
			require.NoError(t, err)
			assert.Equal(t, got, reloaded)
		})
	}
}

func TestGlossTokensMarkerLanguages(t *testing.T) {
	conjugator, negativeConjugator := markerConjugator(t)
	glossary := []pipeline.GlossaryEntry{
		{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
		{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
	}
	glossaries := map[string][]pipeline.GlossaryEntry{
		pipeline.Hebrew: glossary, pipeline.Aramaic: glossary, pipeline.Greek: glossary,
	}
	for _, lang := range []string{"A", "G", "", "unknown", "h"} {
		t.Run(fmt.Sprintf("language=%q", lang), func(t *testing.T) {
			tokens := []pipeline.Token{
				{Ref: "GEN.1.1.1.1", Lang: lang, Lemma: "853", Morph: "To"},
				{Ref: "GEN.1.1.2.1", Lang: "H", Lemma: "1", Morph: "Vqv2ms"},
				{Ref: "GEN.1.1.2.2", Lang: lang, Lemma: "1886j", Morph: "Sh"},
				{Ref: "GEN.1.1.3.1", Lang: lang, Lemma: "1", Morph: "Vqv2ms"},
				{Ref: "GEN.1.1.3.2", Lang: "H", Lemma: "1886j", Morph: "Sh"},
			}
			assert.Equal(t, pipeline.Gloss(tokens, glossaries, conjugator), requireGlossTokens(t, tokens, glossaries, conjugator, negativeConjugator))
		})
	}
}

func TestGlossTokensImmediateHost(t *testing.T) {
	conjugator, negativeConjugator := markerConjugator(t)
	for _, test := range []struct {
		name        string
		morphs      []string
		translation string
	}{
		{"prefix before verb", []string{"C", "Vqv2ms", "Sh"}, pipeline.Omit},
		{"interposed prefix", []string{"Vqv2ms", "C", "Sh"}, "para"},
		{"interposed omission", []string{"Vqv2ms", "To", "Sh"}, "para"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var tokens []pipeline.Token
			for i, morph := range test.morphs {
				lemma := "1"
				switch morph {
				case "Sh":
					lemma = "1886j"
				case "To":
					lemma = "853"
				}
				tokens = append(tokens, pipeline.Token{Ref: fmt.Sprintf("GEN.1.1.1.%d", i+1), Lang: "H", Lemma: lemma, Morph: morph})
			}
			glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
				{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
			}}
			got := requireGlossTokens(t, tokens, glossaries, conjugator, negativeConjugator)
			assert.Equal(t, test.translation, got[len(got)-1].Translation)
		})
	}
	assert.Empty(t, requireGlossTokens(t, nil, nil, conjugator, negativeConjugator))
}

func TestGlossTokensAssemblePausesAndFormats(t *testing.T) {
	conjugator, negativeConjugator := markerConjugator(t)
	object := pipeline.Token{Lang: "H", Lemma: "853", Morph: "To", Text: "אֵ֑ת"}
	paragogic := pipeline.Token{Lang: "H", Lemma: "1886j", Morph: "Sh", Text: "ה֑"}
	verb := pipeline.Token{Lang: "H", Lemma: "8104", Morph: "Vqv2ms", Text: "שְׁמֹר"}
	noun := pipeline.Token{Lang: "H", Lemma: "1", Morph: "Ncmsa", Text: "בַּיִת"}
	glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "8104", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
		{Lemma: "1", Class: pipeline.ClassNoun, Translation: "casa"},
	}}
	for _, test := range []struct {
		name   string
		tokens []pipeline.Token
		refs   []string
		want   string
	}{
		{"same word", []pipeline.Token{verb, paragogic, noun}, []string{"1.1", "1.2", "2.1"}, "Guarda; casa."},
		{"previous word", []pipeline.Token{verb, object, noun}, []string{"1.1", "2.1", "3.1"}, "Guarda; casa."},
		{"no preceding text", []pipeline.Token{object, noun, verb}, []string{"1.1", "2.1", "3.1"}, "Casa guarda."},
		{"final pause", []pipeline.Token{verb, paragogic}, []string{"1.1", "1.2"}, "Guarda."},
		{"omitted verse", []pipeline.Token{object}, []string{"1.1"}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i := range test.tokens {
				test.tokens[i].Ref = "GEN.1.1." + test.refs[i]
			}
			glossed := requireGlossTokens(t, test.tokens, glossaries, conjugator, negativeConjugator)
			baseline := pipeline.Gloss(test.tokens, glossaries, conjugator)
			for i, segment := range glossed {
				assert.Equal(t, baseline[i].Pause, segment.Pause)
				if segment.Lemma == "853" || segment.Lemma == "1886j" {
					assert.True(t, segment.Pause)
					assert.Equal(t, pipeline.Omit, segment.Translation)
				}
			}
			book, coverage, err := pipeline.Assemble(glossed, portuguese.PhoneticTransliterator())
			require.NoError(t, err)
			verse := book.Chapters[0].Verses[0]
			assert.Equal(t, test.want, verse.Text)
			assert.Equal(t, test.want, verse.Debug)
			assert.Equal(t, pipeline.Coverage{Translated: len(glossed), Total: len(glossed)}, coverage)
			assert.NotContains(t, verse.Text, "  ")
			assert.Equal(t, "GEN\n\nCapítulo 1\n\n1. "+test.want+"\n", pipeline.PlainText(book, "Capítulo"))
			assert.Equal(t, "# GEN\n\n## Capítulo 1\n\n1. "+test.want+"\n", pipeline.DebugMarkdown(book, "Capítulo"))
			assert.Equal(t, "\\id GEN\n\\usfm 3.0\n\\h GEN\n\\mt1 GEN\n\\c 1\n\\p\n\\v 1 "+test.want+"\n", pipeline.USFM(book))
		})
	}
}

func TestGlossTokensAssemblePreservesUntranslatedSuffix(t *testing.T) {
	conjugator, negativeConjugator := markerConjugator(t)
	tokens := []pipeline.Token{
		{Ref: "GEN.1.1.1.1", Lang: "H", Lemma: "853", Morph: "To", Text: "אֵת"},
		{Ref: "GEN.1.1.1.2", Lang: "H", Lemma: "+Sp3ms", Morph: "Sp3ms", Text: "וֹ"},
		{Ref: "GEN.1.1.2.1", Lang: "H", Lemma: "1", Morph: "Ncmsa", Text: "אָב"},
	}
	glossed := requireGlossTokens(t, tokens, nil, conjugator, negativeConjugator)
	assert.Equal(t, pipeline.Omit, glossed[0].Translation)
	assert.Empty(t, glossed[1].Translation)
	assert.Empty(t, glossed[2].Translation)
	book, coverage, err := pipeline.Assemble(glossed, portuguese.PhoneticTransliterator())
	require.NoError(t, err)
	baseline := pipeline.Gloss(tokens, map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "853", Class: pipeline.ClassParticle, Translation: pipeline.Omit},
	}}, conjugator)
	control, _, err := pipeline.Assemble(baseline, portuguese.PhoneticTransliterator())
	require.NoError(t, err)
	assert.Equal(t, control, book)
	assert.Equal(t, pipeline.Coverage{Translated: 1, Total: 3}, coverage)
	assert.Equal(t, "O av.", book.Chapters[0].Verses[0].Text)
	assert.Equal(t, "`O` `av`.", book.Chapters[0].Verses[0].Debug)
	assert.NotContains(t, book.Chapters[0].Verses[0].Text, "  ")
}
