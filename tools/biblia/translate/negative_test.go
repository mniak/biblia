package translate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func negativeTokens() []pipeline.Token {
	return []pipeline.Token{
		{Ref: "EXO.2.3.1.1", Lang: "H", Lemma: "408", Morph: "Tn", Text: "אַל"},
		{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "123", Morph: "Vqj2fs", Text: "א֑"},
		{Ref: "EXO.2.3.2.2", Lang: "H", Lemma: "+Sp3ms", Morph: "Sp3ms", Text: "וֹ"},
		{Ref: "EXO.2.3.3.1", Lang: "H", Lemma: "123", Morph: "Vqj2fs", Text: "א"},
	}
}

func negativeGlossary(translation, verb string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "408", Class: pipeline.ClassParticle, Translation: translation},
		{Lemma: "123", Class: pipeline.ClassVerb, Stem: "qal", Translation: verb},
		{Lemma: "+Sp3ms", Class: pipeline.ClassParticle, Translation: "dele"},
	}}
}

func TestNegativeGlossTranslationGuardAndPreservation(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, negative := range []string{"não", "", "-", "Não", "nunca", "de modo algum", " não", "não ", "não\n", "não mesmo"} {
		for _, verb := range []string{"guardar", "levantar-se para que veja", "que fique", "", "-"} {
			t.Run(negative+"/"+verb, func(t *testing.T) {
				tokens := negativeTokens()
				for i := range tokens {
					tokens[i].WordID = tokens[i].Ref
					tokens[i].English = "source gloss"
					tokens[i].TranslitSimple = "simple"
				}
				original := slices.Clone(tokens)
				glossaries := negativeGlossary(negative, verb)
				originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
				want := pipeline.Gloss(tokens, glossaries, c)
				if negative == "não" {
					switch verb {
					case "guardar":
						want[1].Translation = "guardes"
					case "levantar-se para que veja":
						want[1].Translation = "te levantes para que veja"
					}
				}
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got)
				assert.Equal(t, original, tokens)
				assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
				assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
				path := filepath.Join(t.TempDir(), "glossed.tsv")
				if negative == "não\n" {
					assert.Error(t, pipeline.WriteGlossed(path, got))
					return
				}
				require.NoError(t, pipeline.WriteGlossed(path, got))
				reloaded, err := pipeline.ReadGlossed(path)
				require.NoError(t, err)
				assert.Equal(t, got, reloaded)
				assert.True(t, reloaded[1].Pause)
			})
		}
	}
	tokens := negativeTokens()
	glossaries := negativeGlossary("não", "guardar")
	glossaries[pipeline.Hebrew] = glossaries[pipeline.Hebrew][1:]
	assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestNegativeGlossContextBoundaries(t *testing.T) {
	c, contextual := markerConjugator(t)
	glossaries := negativeGlossary("não", "guardar")
	for _, test := range []struct {
		name     string
		change   func([]pipeline.Token) []pipeline.Token
		eligible bool
	}{
		{"suffix and verb pause", func(ts []pipeline.Token) []pipeline.Token { return ts }, true},
		{"maqaf", func(ts []pipeline.Token) []pipeline.Token { ts[0].Text += "־"; return ts }, true},
		{"negative pause", func(ts []pipeline.Token) []pipeline.Token { ts[0].Text += "֑"; return ts }, false},
		{"prefix on verb", func(ts []pipeline.Token) []pipeline.Token {
			ts[1].Ref = "EXO.2.3.2.2"
			return append(append(slices.Clone(ts[:1]), pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "c", Morph: "C"}), ts[1:]...)
		}, false},
		{"interposed omitted token", func(ts []pipeline.Token) []pipeline.Token {
			return append(append(slices.Clone(ts[:1]), pipeline.Token{Ref: "EXO.2.3.1.2", Lang: "H", Lemma: "853", Morph: "To"}), ts[1:]...)
		}, false},
		{"duplicate negative word", func(ts []pipeline.Token) []pipeline.Token {
			return append([]pipeline.Token{{Ref: ts[0].Ref, Lang: "H", Lemma: "c", Morph: "C"}}, ts...)
		}, false},
		{"invalid preceding reference", func(ts []pipeline.Token) []pipeline.Token {
			return append([]pipeline.Token{{Ref: "invalid"}}, ts...)
		}, false},
		{"preceding other language and book", func(ts []pipeline.Token) []pipeline.Token {
			return append([]pipeline.Token{{Ref: "GEN.1.1.1.1", Lang: "G"}}, ts...)
		}, true},
		{"different verse", func(ts []pipeline.Token) []pipeline.Token { ts[1].Ref = "EXO.2.4.2.1"; return ts }, false},
		{"word gap", func(ts []pipeline.Token) []pipeline.Token { ts[1].Ref = "EXO.2.3.3.1"; return ts }, false},
		{"missing language", func(ts []pipeline.Token) []pipeline.Token { ts[1].Lang = ""; return ts }, false},
		{"different negative", func(ts []pipeline.Token) []pipeline.Token { ts[0].Lemma = "3808"; return ts }, false},
		{"cohortative", func(ts []pipeline.Token) []pipeline.Token { ts[1].Morph = "Vqh1cs"; return ts }, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			tokens := test.change(negativeTokens())
			want := pipeline.Gloss(tokens, glossaries, c)
			for i, token := range tokens {
				if token.Lemma == "853" {
					want[i].Translation = pipeline.Omit
				}
				if test.eligible && token.Lemma == "123" && token.Ref == "EXO.2.3.2.1" {
					want[i].Translation = "guardes"
				}
			}
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
		})
	}
}

func TestNegativeGlossPassivePaths(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "words"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "words", "particles.tsv"), []byte("key\tvalue\nsubjunctive\tque\npassive\tguardar\n"), 0o644))
	tables, err := portuguese.ReadTables(dir)
	require.NoError(t, err)
	c, err := portuguese.Conjugator(tables)
	require.NoError(t, err)
	contextual := func(translation string) pipeline.Conjugator { return c.WithNegativeJussive(translation) }
	for _, test := range []struct{ stem, qal, want string }{
		{"", "fechar cedo", "guardes fechada cedo"},
		{"guardar cedo", "fechar", "guardes cedo"},
		{"que seja fechada", "fechar", "que seja fechada"},
		{"-", "fechar", "-"},
		{"", "", ""},
		{"", "-", ""},
		{"", "texto literal", ""},
	} {
		t.Run(test.stem+"/"+test.qal, func(t *testing.T) {
			tokens := negativeTokens()[:2]
			tokens[1].Morph = "VNj2fs"
			glossaries := negativeGlossary("não", test.qal)
			glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{
				Lemma: "123", Class: pipeline.ClassVerb, Stem: "niphal", Translation: test.stem,
			})
			want := pipeline.Gloss(tokens, glossaries, c)
			want[1].Translation = test.want
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
		})
	}
}

func TestNegativeGlossFormats(t *testing.T) {
	c, contextual := markerConjugator(t)
	tokens := negativeTokens()
	glossaries := negativeGlossary("não", "guardar")
	glossed := requireGlossTokens(t, tokens, glossaries, c, contextual)
	book, coverage, err := pipeline.Assemble(glossed, portuguese.PhoneticTransliterator())
	require.NoError(t, err)
	assert.Equal(t, "Não guardes dele; que guardes.", book.Chapters[0].Verses[0].Text)
	assert.Equal(t, book.Chapters[0].Verses[0].Text, book.Chapters[0].Verses[0].Debug)
	assert.Equal(t, pipeline.Coverage{Translated: 4, Total: 4}, coverage)
	assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. Não guardes dele; que guardes.\n", pipeline.PlainText(book, "Capítulo"))
	assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. Não guardes dele; que guardes.\n", pipeline.DebugMarkdown(book, "Capítulo"))
	assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 Não guardes dele; que guardes.\n", pipeline.USFM(book))
}
