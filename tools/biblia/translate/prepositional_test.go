package translate

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func prepositionalTokens(lemma, suffixLemma, morph string) []pipeline.Token {
	return []pipeline.Token{
		{Ref: "EXO.2.3.1.1", Lang: "H", Lemma: lemma, Morph: "R", Text: "לְ", WordID: "shared", English: "source", TranslitSimple: "simple"},
		{Ref: "EXO.2.3.1.2", Lang: "H", Lemma: suffixLemma, Morph: morph, Text: "וֹ", WordID: "shared", English: "suffix", TranslitAcademic: "academic"},
	}
}

func TestPrepositionalGlossGuards(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"3807a", "413", "5973", "854"} {
		for _, prep := range []string{"para", "com", "", "-", "em", "de", "junto de", "depois", "para ele", "Para", "com ", "custom"} {
			for _, suffix := range []string{"dele", "ele", "", "-", "dela", "seu", "de ele", "Ana", "Dele", "dele "} {
				tokens := prepositionalTokens(lemma, "2050c", "Sp3ms")
				glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
					{Lemma: lemma, Class: pipeline.ClassParticle, Translation: prep},
					{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: suffix},
				}}
				original := slices.Clone(tokens)
				originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
				want := pipeline.Gloss(tokens, glossaries, c)
				eligible := ((lemma == "3807a" || lemma == "413") && prep == "para") || ((lemma == "5973" || lemma == "854") && prep == "com")
				if eligible && suffix == "dele" {
					want[1].Translation = "ele"
				}
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got, "lemma=%s prep=%q suffix=%q", lemma, prep, suffix)
				assert.Equal(t, original, tokens)
				assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
				assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
			}
		}
	}
	for _, missing := range []string{"3807a", "2050c"} {
		tokens := prepositionalTokens("3807a", "2050c", "Sp3ms")
		entries := []pipeline.GlossaryEntry{{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"}, {Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"}}
		entries = slices.DeleteFunc(entries, func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
		glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: entries}
		assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
	}
}

func TestPrepositionalGlossCyclesAndExclusions(t *testing.T) {
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	c, err := portuguese.Conjugator(tables, bible.VerbForm{Verb: "guardar", Form: "jussive", Person: "3s", Translated: "que permaneça"})
	require.NoError(t, err)
	contextual := func(s string) pipeline.Conjugator { return c.WithNegativeJussive(s) }
	var tokens []pipeline.Token
	word := 0
	add := func(parts ...pipeline.Token) int {
		word++
		for i, p := range parts {
			p.Ref = fmt.Sprintf("GEN.1.1.%d.%d", word, i+1)
			p.Lang, p.Text = "H", "אָב"
			tokens = append(tokens, p)
		}
		return len(tokens) - 1
	}
	p := func(lemma, morph string) pipeline.Token { return pipeline.Token{Lemma: lemma, Morph: morph} }
	ms, fs := p("2050c", "Sp3ms"), p("1886d", "Sp3fs")
	prep, noun := p("3807a", "R"), p("host", "Ncfsc")
	changesC3 := map[int]string{}
	changesC4 := map[int]string{}
	changesC1 := map[int]string{}
	changesC3[add(prep, noun, fs)] = "dela"
	changesC4[add(prep, ms)] = "ele"
	changesC3[add(noun, ms)] = "dele"
	changesC3[add(p("host", "Ncmsc"), fs)] = "dela"
	changesC4[add(p("5973", "R"), fs)] = "ela"
	changesC4[add(prep, p("2004", "Sp3fp"))] = "elas"
	changesC4[add(p("854", "R"), p("3963a", "Sp3mp"))] = "eles"
	for _, hostMorph := range []string{"Vqp3ms", "Vqc", "Vqrmsc", "Acmsc", "Pp3ms"} {
		add(p("verb", hostMorph), ms)
	}
	for _, suffixMorph := range []string{"Sp1cs", "Sp2ms"} {
		add(prep, p("personal", suffixMorph))
	}
	add(p("C", "C"), prep, ms)
	add(prep, p("verb", "Vqc"), ms)
	interposed := add(prep, p("853", "To"), ms)
	changesC1[interposed-1] = pipeline.Omit
	add(prep, p("C", "C"), ms)
	add(prep, p("blank", "C"), ms)
	add(prep, ms, p("C", "C"))
	add(p("854", "To"), ms)
	add(p("408", "Tn"))
	negativeIndex := add(p("reflexive", "Vqj2fs"))
	add(p("408", "Tn"))
	filledIndex := add(p("verb", "Vqj3ms"))
	changesC1[add(p("verb", "Vqv2ms"), p("1886j", "Sh"))] = pipeline.Omit
	add(p("name", "Np"))
	glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"},
		{Lemma: "5973", Class: pipeline.ClassParticle, Translation: "com"},
		{Lemma: "854", Class: pipeline.ClassParticle, Translation: "com"},
		{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"},
		{Lemma: "1886d", Class: pipeline.ClassParticle, Translation: "ela"},
		{Lemma: "2004", Class: pipeline.ClassParticle, Translation: "eles"},
		{Lemma: "3963a", Class: pipeline.ClassParticle, Translation: "deles"},
		{Lemma: "host", Class: pipeline.ClassNoun, Translation: "sogra"},
		{Lemma: "verb", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
		{Lemma: "verb", Class: pipeline.ClassAdjective, Translation: "dois"},
		{Lemma: "verb", Class: pipeline.ClassParticle, Translation: "ele"},
		{Lemma: "personal", Class: pipeline.ClassParticle, Translation: "meu"},
		{Lemma: "C", Class: pipeline.ClassParticle, Translation: "-"},
		{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
		{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
		{Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"},
		{Lemma: "reflexive", Class: pipeline.ClassVerb, Stem: "qal", Translation: "levantar-se"},
	}}
	original := slices.Clone(tokens)
	originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
	baseline := pipeline.Gloss(tokens, glossaries, c)
	for i, translation := range changesC1 {
		baseline[i].Translation = translation
	}
	baseline[negativeIndex].Translation = "te levantes"
	for i, translation := range changesC3 {
		baseline[i].Translation = translation
	}
	want := slices.Clone(baseline)
	for i, translation := range changesC4 {
		want[i].Translation = translation
	}
	got := requireGlossTokens(t, tokens, glossaries, c, contextual)
	assert.Equal(t, want, got)
	assert.Equal(t, "que permaneça", got[filledIndex].Translation)
	assert.Equal(t, original, tokens)
	assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
	assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestPrepositionalGlossBlocks(t *testing.T) {
	c, contextual := markerConjugator(t)
	first := prepositionalTokens("3807a", "2050c", "Sp3ms")
	second := slices.Clone(first)
	for i := range second {
		second[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
	}
	tokens := append(append(slices.Clone(first), second...), first...)
	glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"},
		{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"},
	}}
	want := pipeline.Gloss(tokens, glossaries, c)
	want[3].Translation = "ele"
	assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestPrepositionalGlossPausesAndFormats(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, pause := range []int{0, 1} {
		for _, maqaf := range []bool{false, true} {
			for _, suffix := range []string{"dele", "ele"} {
				tokens := prepositionalTokens("3807a", "2050c", "Sp3ms")
				tokens[pause].Text += "֑"
				if maqaf {
					tokens[1].Text += "־"
				}
				tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"})
				glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
					{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"},
					{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: suffix},
					{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"},
				}}
				want := pipeline.Gloss(tokens, glossaries, c)
				want[1].Translation = "ele"
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got)
				path := filepath.Join(t.TempDir(), "prepositional.tsv")
				require.NoError(t, pipeline.WriteGlossed(path, got))
				reloaded, err := pipeline.ReadGlossed(path)
				require.NoError(t, err)
				assert.Equal(t, got, reloaded)
				book, coverage, err := pipeline.Assemble(reloaded, portuguese.PhoneticTransliterator())
				require.NoError(t, err)
				assert.Equal(t, "Para ele; casa.", book.Chapters[0].Verses[0].Text)
				assert.Equal(t, book.Chapters[0].Verses[0].Text, book.Chapters[0].Verses[0].Debug)
				assert.Equal(t, pipeline.Coverage{Translated: 3, Total: 3}, coverage)
				assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. Para ele; casa.\n", pipeline.PlainText(book, "Capítulo"))
				assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. Para ele; casa.\n", pipeline.DebugMarkdown(book, "Capítulo"))
				assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 Para ele; casa.\n", pipeline.USFM(book))
			}
		}
	}
}
