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

func nominalTokens(morphs ...string) []pipeline.Token {
	var tokens []pipeline.Token
	for i, morph := range morphs {
		lemma := "host"
		switch morph {
		case "C", "R", "Td", "Rd":
			lemma = morph
		case "Sp3fs":
			lemma = "1886d"
		case "Sp3ms":
			lemma = "2050c"
		case "Sp3mp":
			lemma = "3963a"
		case "Sp3fp":
			lemma = "2004"
		case "To":
			lemma = "853"
		}
		tokens = append(tokens, pipeline.Token{
			Ref: fmt.Sprintf("EXO.2.3.1.%d", i+1), Lang: "H", Lemma: lemma, Morph: morph, Text: "אָב",
			WordID: "same-id", LemmaHebrew: "lemma", English: "source", TranslitAcademic: "academic", TranslitSimple: "simple",
		})
	}
	return tokens
}

func nominalGlossary(host, suffix, prefix string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "host", Class: pipeline.ClassNoun, Translation: host},
		{Lemma: "1886d", Class: pipeline.ClassParticle, Translation: suffix},
		{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: suffix},
		{Lemma: "3963a", Class: pipeline.ClassParticle, Translation: suffix},
		{Lemma: "2004", Class: pipeline.ClassParticle, Translation: suffix},
		{Lemma: "C", Class: pipeline.ClassParticle, Translation: prefix},
		{Lemma: "R", Class: pipeline.ClassParticle, Translation: prefix},
		{Lemma: "Td", Class: pipeline.ClassParticle, Translation: prefix},
		{Lemma: "Rd", Class: pipeline.ClassParticle, Translation: prefix},
		{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
	}}
}

func TestNominalGlossGuardsAndPreservation(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, host := range []string{"filho", "Arbitrária", "Deus", "ma\u0303e", "", "-", "sogra dela", "a mãe", "guarda-chuva", " mãe", "mãe ", "mãe2"} {
		for _, suffix := range []string{"ela", "dela", "", "-", "dele", "seu", "de ela", "Ana", "ela ", "Ela"} {
			t.Run(host+"/"+suffix, func(t *testing.T) {
				tokens := nominalTokens("C", "R", "Ncmpc", "Sp3fs")
				original := slices.Clone(tokens)
				glossaries := nominalGlossary(host, suffix, "custom prefix")
				originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
				want := pipeline.Gloss(tokens, glossaries, c)
				if (host == "filho" || host == "Arbitrária" || host == "Deus" || host == "ma\u0303e") && suffix == "ela" {
					want[3].Translation = "dela"
				}
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got)
				assert.Equal(t, original, tokens)
				assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
				assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
				if suffix == "ela" && got[3].Translation == "dela" {
					ready := nominalGlossary(host, "dela", "custom prefix")
					assert.Equal(t, got, requireGlossTokens(t, tokens, ready, c, contextual))
				}
			})
		}
	}
	for _, missing := range []string{"host", "1886d"} {
		tokens := nominalTokens("Ncfsc", "Sp3fs")
		glossaries := nominalGlossary("mãe", "ela", "")
		glossaries[pipeline.Hebrew] = slices.DeleteFunc(glossaries[pipeline.Hebrew], func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
		assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
	}
}

func TestNominalGlossReferentsAndPrefixes(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, test := range []struct{ nounMorph, host, suffixMorph, suffix, want string }{
		{"Ncfsc", "mulher", "Sp3ms", "ele", "dele"},
		{"Ncmpc", "filho", "Sp3fs", "ela", "dela"},
		{"Ncmsc", "voz", "Sp3fp", "eles", "delas"},
		{"Ncbdc", "olho", "Sp3mp", "eles", "deles"},
		{"Ncbpc", "presença", "Sp3fp", "elas", "delas"},
		{"Ncfpc", "rapariga", "Sp3ms", "dele", "dele"},
	} {
		for _, prefixes := range [][]string{nil, {"C"}, {"R"}, {"C", "R"}} {
			for _, prefixTranslation := range []string{"", "-", "para", "custom prefix"} {
				morphs := append(slices.Clone(prefixes), test.nounMorph, test.suffixMorph)
				tokens := nominalTokens(morphs...)
				glossaries := nominalGlossary(test.host, test.suffix, prefixTranslation)
				want := pipeline.Gloss(tokens, glossaries, c)
				want[len(want)-1].Translation = test.want
				assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual), "%+v prefixes=%v prefix=%q", test, prefixes, prefixTranslation)
			}
		}
	}
}

func TestNominalGlossExclusions(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, morphs := range [][]string{
		{"R", "Sp3fs"}, {"Acfpc", "Sp3fs"}, {"Vqp3ms", "Sp3fs"}, {"Vqc", "Sp3fs"}, {"Vpc", "Sp3fs"},
		{"Vqrmsc", "Sp3fs"}, {"Vqsmsc", "Sp3fs"}, {"Np", "Sp3fs"}, {"Ncmsa", "Sp3fs"},
		{"Ncfsc", "Sp3fs", "C"}, {"Ncfsc", "To", "Sp3fs"}, {"Ncfsc", "C", "Sp3fs"},
		{"Td", "Ncfsc", "Sp3fs"}, {"Rd", "Ncfsc", "Sp3fs"}, {"R", "C", "Ncfsc", "Sp3fs"},
	} {
		t.Run(fmt.Sprint(morphs), func(t *testing.T) {
			tokens := nominalTokens(morphs...)
			glossaries := nominalGlossary("casa", "ela", "-")
			glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassVerb, Stem: "piel", Translation: "guardar"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassAdjective, Translation: "dois"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassName, Translation: "ana"})
			want := pipeline.Gloss(tokens, glossaries, c)
			for i, token := range tokens {
				if token.Morph == "To" {
					want[i].Translation = pipeline.Omit
				}
			}
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
		})
	}
	first := nominalTokens("Ncmsc", "Sp3fs")
	second := nominalTokens("Ncmsc", "Sp3fs")
	for i := range second {
		second[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
	}
	tokens := append(append(slices.Clone(first), second...), first...)
	glossaries := nominalGlossary("casa", "ela", "")
	want := pipeline.Gloss(tokens, glossaries, c)
	want[3].Translation = "dela"
	assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestNominalGlossCyclesRemainIndependent(t *testing.T) {
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	c, err := portuguese.Conjugator(tables, bible.VerbForm{Verb: "guardar", Form: "jussive", Person: "3s", Translated: "que permaneça"})
	require.NoError(t, err)
	contextual := func(translation string) pipeline.Conjugator { return c.WithNegativeJussive(translation) }
	tokens := []pipeline.Token{
		{Ref: "GEN.1.1.1.1", Lang: "H", Lemma: "853", Morph: "To", Text: "אֵת"},
		{Ref: "GEN.1.1.2.1", Lang: "H", Lemma: "host", Morph: "Ncfsc", Text: "אָב"},
		{Ref: "GEN.1.1.2.2", Lang: "H", Lemma: "1886d", Morph: "Sp3fs", Text: "ה"},
		{Ref: "GEN.1.1.3.1", Lang: "H", Lemma: "408", Morph: "Tn", Text: "אַל"},
		{Ref: "GEN.1.1.4.1", Lang: "H", Lemma: "regular", Morph: "Vqj2fs", Text: "א"},
		{Ref: "GEN.1.1.5.1", Lang: "H", Lemma: "408", Morph: "Tn", Text: "אַל"},
		{Ref: "GEN.1.1.6.1", Lang: "H", Lemma: "filled", Morph: "Vqj3ms", Text: "א"},
		{Ref: "GEN.1.1.7.1", Lang: "H", Lemma: "regular", Morph: "Vqj2fs", Text: "א"},
		{Ref: "GEN.1.1.8.1", Lang: "H", Lemma: "filled", Morph: "Vqv2ms", Text: "א"},
		{Ref: "GEN.1.1.8.2", Lang: "H", Lemma: "1886j", Morph: "Sh", Text: "ה"},
		{Ref: "GEN.1.1.9.1", Lang: "H", Lemma: "host", Morph: "Ncbdc", Text: "אָב"},
		{Ref: "GEN.1.1.9.2", Lang: "H", Lemma: "2004", Morph: "Sp3fp", Text: "ה"},
	}
	glossaries := nominalGlossary("casa", "ela", "para")
	for i := range glossaries[pipeline.Hebrew] {
		if glossaries[pipeline.Hebrew][i].Lemma == "2004" {
			glossaries[pipeline.Hebrew][i].Translation = "eles"
		}
	}
	glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
		pipeline.GlossaryEntry{Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"},
		pipeline.GlossaryEntry{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "regular", Class: pipeline.ClassVerb, Stem: "qal", Translation: "levantar-se para que veja"},
		pipeline.GlossaryEntry{Lemma: "filled", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"})
	original := slices.Clone(tokens)
	originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
	baseline := pipeline.Gloss(tokens, glossaries, c)
	baseline[0].Translation, baseline[9].Translation = pipeline.Omit, pipeline.Omit
	baseline[4].Translation = "te levantes para que veja"
	want := slices.Clone(baseline)
	want[2].Translation, want[11].Translation = "dela", "delas"
	got := requireGlossTokens(t, tokens, glossaries, c, contextual)
	assert.Equal(t, want, got)
	assert.Equal(t, "que permaneça", got[6].Translation)
	assert.Equal(t, "que te levantes para que veja", got[7].Translation)
	assert.Equal(t, original, tokens)
	assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
	assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestNominalGlossPausesAndFormats(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, pause := range []int{0, 1, 2} {
		for _, maqaf := range []bool{false, true} {
			t.Run(fmt.Sprintf("pause=%d/maqaf=%v", pause, maqaf), func(t *testing.T) {
				tokens := nominalTokens("R", "Ncfsc", "Sp3fs")
				tokens[pause].Text += "֑"
				if maqaf {
					tokens[2].Text += "־"
				}
				tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"})
				glossaries := nominalGlossary("mãe", "ela", "para")
				want := pipeline.Gloss(tokens, glossaries, c)
				want[2].Translation = "dela"
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got)
				assert.True(t, got[pause].Pause)
				path := filepath.Join(t.TempDir(), "nominal.tsv")
				require.NoError(t, pipeline.WriteGlossed(path, got))
				reloaded, err := pipeline.ReadGlossed(path)
				require.NoError(t, err)
				assert.Equal(t, got, reloaded)
				book, coverage, err := pipeline.Assemble(reloaded, portuguese.PhoneticTransliterator())
				require.NoError(t, err)
				assert.Equal(t, "Para mãe dela; mãe.", book.Chapters[0].Verses[0].Text)
				assert.Equal(t, book.Chapters[0].Verses[0].Text, book.Chapters[0].Verses[0].Debug)
				assert.Equal(t, pipeline.Coverage{Translated: 4, Total: 4}, coverage)
				assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. Para mãe dela; mãe.\n", pipeline.PlainText(book, "Capítulo"))
				assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. Para mãe dela; mãe.\n", pipeline.DebugMarkdown(book, "Capítulo"))
				assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 Para mãe dela; mãe.\n", pipeline.USFM(book))
			})
		}
	}
}
