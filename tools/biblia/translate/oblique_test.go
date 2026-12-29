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

func obliqueGlossary(lemma, prep, suffix string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: lemma, Class: pipeline.ClassParticle, Translation: prep},
		{Lemma: "2967a", Class: pipeline.ClassParticle, Translation: suffix},
	}}
}

func TestObliqueGlossGuards(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"871a", "996", "4480", "413", "3807a"} {
		for _, prep := range []string{"em", "entre", "para", "com", "de", "contra", "", "-", "Em", "Entre", " em", "entre ", "em mim", "entre nós", "a respeito de", "custom"} {
			for _, suffix := range []string{"meu", "mim", "", "-", "Mim", "Meu", " meu", "mim ", "eu", "me", "minha", "meus", "nós", "de mim", "comigo", "Ana", "custom phrase"} {
				tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
				glossaries := obliqueGlossary(lemma, prep, suffix)
				original, entries := slices.Clone(tokens), slices.Clone(glossaries[pipeline.Hebrew])
				want := pipeline.Gloss(tokens, glossaries, c)
				if suffix == "meu" && ((lemma == "871a" && prep == "em") || (lemma == "996" && prep == "entre") || ((lemma == "413" || lemma == "3807a") && prep == "para")) {
					want[1].Translation = "mim"
				}
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got, "%s/%q/%q", lemma, prep, suffix)
				assert.Equal(t, original, tokens)
				assert.Equal(t, entries, glossaries[pipeline.Hebrew])
				assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
			}
		}
	}
	for lemma, prep := range map[string]string{"871a": "em", "996": "entre"} {
		for _, missing := range []string{lemma, "2967a"} {
			tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
			glossaries := obliqueGlossary(lemma, prep, "meu")
			glossaries[pipeline.Hebrew] = slices.DeleteFunc(glossaries[pipeline.Hebrew], func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
			assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
		}
	}
}

func TestObliqueGlossExclusionsAndBlocks(t *testing.T) {
	c, contextual := markerConjugator(t)
	for lemma, prep := range map[string]string{"871a": "em", "996": "entre"} {
		for _, morphs := range [][]string{{"C", "R", "Sp1cs"}, {"R", "R", "Sp1cs"}, {"R", "Ncmsc", "Sp1cs"}, {"R", "Vqc", "Sp1cs"}, {"R", "Td", "Sp1cs"}, {"R", "To", "Sp1cs"}, {"R", "C", "Sp1cs"}, {"R", "blank", "Sp1cs"}, {"R", "Sp1cs", "C"}, {"Ncmsc", "Sp1cs"}, {"Vqp3ms", "Sp1cs"}, {"Vqc", "Sp1cs"}, {"Vqrmsc", "Sp1cs"}, {"Acmsc", "Sp1cs"}, {"Pp1cs"}, {"R", "Sp1cp"}, {"R", "Sp2fs"}, {"R", "Sp3fs"}} {
			var tokens []pipeline.Token
			for i, morph := range morphs {
				id := "host"
				switch morph {
				case "R":
					id = lemma
				case "Sp1cs":
					id = "2967a"
				case "To":
					id = "853"
				case "C":
					id = "2050b"
				case "Sp1cp", "Sp2fs", "Sp3fs", "Pp1cs":
					id = "other"
				}
				tokens = append(tokens, pipeline.Token{Ref: fmt.Sprintf("GEN.1.1.1.%d", i+1), Lang: "H", Lemma: id, Morph: morph, Text: "אָב"})
			}
			glossaries := obliqueGlossary(lemma, prep, "meu")
			glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "corpo"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassAdjective, Translation: "dois"},
				pipeline.GlossaryEntry{Lemma: "2050b", Class: pipeline.ClassParticle, Translation: "-"},
				pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
				pipeline.GlossaryEntry{Lemma: "other", Class: pipeline.ClassParticle, Translation: "ela"})
			want := pipeline.Gloss(tokens, glossaries, c)
			for i, token := range tokens {
				if token.Lemma == "853" {
					want[i].Translation = pipeline.Omit
				}
			}
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual), "%s %v", lemma, morphs)
		}
		first := prepositionalTokens(lemma, "2967a", "Sp1cs")
		second := slices.Clone(first)
		for i := range second {
			second[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
		}
		tokens := append(append(slices.Clone(first), second...), first...)
		glossaries := obliqueGlossary(lemma, prep, "meu")
		want := pipeline.Gloss(tokens, glossaries, c)
		want[3].Translation = "mim"
		assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
	}
}

func TestObliqueGlossAllCycles(t *testing.T) {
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
			p.Ref, p.Lang, p.Text = fmt.Sprintf("GEN.1.1.%d.%d", word, i+1), "H", "אָב"
			tokens = append(tokens, p)
		}
		return len(tokens) - 1
	}
	p := func(lemma, morph string) pipeline.Token { return pipeline.Token{Lemma: lemma, Morph: morph} }
	previous := map[int]string{}
	previous[add(p("853", "To"))] = pipeline.Omit
	previous[add(p("413", "R"), p("host", "Ncfsc"), p("1886d", "Sp3fs"))] = "dela"
	previous[add(p("5973", "R"), p("2050c", "Sp3ms"))] = "ele"
	previous[add(p("413", "R"), p("2967a", "Sp1cs"))] = "mim"
	previous[add(p("3807a", "R"), p("2967a", "Sp1cs"))] = "mim"
	add(p("408", "Tn"))
	previous[add(p("verb", "Vqj2fs"))] = "guardes"
	add(p("408", "Tn"))
	explicit := add(p("verb", "Vqj3ms"))
	previous[add(p("verb", "Vqv2ms"), p("1886j", "Sh"))] = pipeline.Omit
	fusion := add(p("2050b", "C"), p("5978", "R"), p("2967a", "Sp1cs"))
	previous[fusion-1], previous[fusion] = pipeline.Omit, "comigo"
	first := add(p("871a", "R"), p("2967a", "Sp1cs"))
	add(p("verb", "Vqp3ms"))
	second := add(p("996", "R"), p("2967a", "Sp1cs"))
	add(p("4480", "R"), p("2967a", "Sp1cs"))
	add(p("verb", "Vqc"), p("5204a", "Sp1cs"))
	add(p("name", "Np"))
	glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"}, {Lemma: "413", Class: pipeline.ClassParticle, Translation: "para"},
		{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"}, {Lemma: "5973", Class: pipeline.ClassParticle, Translation: "com"},
		{Lemma: "5978", Class: pipeline.ClassParticle, Translation: "com"}, {Lemma: "2050b", Class: pipeline.ClassParticle, Translation: "e"},
		{Lemma: "871a", Class: pipeline.ClassParticle, Translation: "em"}, {Lemma: "996", Class: pipeline.ClassParticle, Translation: "entre"},
		{Lemma: "4480", Class: pipeline.ClassParticle, Translation: "de"}, {Lemma: "2967a", Class: pipeline.ClassParticle, Translation: "meu"},
		{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"}, {Lemma: "1886d", Class: pipeline.ClassParticle, Translation: "ela"},
		{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"}, {Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"},
		{Lemma: "verb", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"}, {Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
		{Lemma: "5204a", Class: pipeline.ClassParticle, Translation: "eu"},
	}}
	original, entries := slices.Clone(tokens), slices.Clone(glossaries[pipeline.Hebrew])
	baseline := pipeline.Gloss(tokens, glossaries, c)
	for i, text := range previous {
		baseline[i].Translation = text
	}
	want := slices.Clone(baseline)
	want[first].Translation, want[second].Translation = "mim", "mim"
	got := requireGlossTokens(t, tokens, glossaries, c, contextual)
	assert.Equal(t, want, got)
	assert.Equal(t, "que permaneça", got[explicit].Translation)
	assert.Equal(t, original, tokens)
	assert.Equal(t, entries, glossaries[pipeline.Hebrew])
	assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
	for _, conflict := range []translationChange{{first, "mim"}, {fusion - 1, "-"}, {fusion, "different"}, {len(baseline), "invalid"}} {
		snapshot := slices.Clone(baseline)
		changes := []translationChange{{first, "mim"}, {fusion - 1, "-"}, {fusion, "comigo"}, conflict}
		require.Error(t, applyTranslationChanges(snapshot, changes))
		assert.Equal(t, baseline, snapshot)
	}
}

func TestObliqueGlossPausesAndFormats(t *testing.T) {
	c, contextual := markerConjugator(t)
	for lemma, prep := range map[string]string{"871a": "em", "996": "entre"} {
		for _, pause := range []int{0, 1} {
			for _, maqaf := range []bool{false, true} {
				for _, suffix := range []string{"meu", "mim"} {
					for _, following := range []bool{false, true} {
						tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
						tokens[pause].Text += "֑"
						if maqaf {
							tokens[1].Text += "־"
						}
						if following {
							tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"})
						}
						glossaries := obliqueGlossary(lemma, prep, suffix)
						glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"})
						original, entries := slices.Clone(tokens), slices.Clone(glossaries[pipeline.Hebrew])
						want := pipeline.Gloss(tokens, glossaries, c)
						want[1].Translation = "mim"
						got := requireGlossTokens(t, tokens, glossaries, c, contextual)
						assert.Equal(t, want, got)
						assert.True(t, got[pause].Pause)
						assert.Equal(t, original, tokens)
						assert.Equal(t, entries, glossaries[pipeline.Hebrew])
						path := filepath.Join(t.TempDir(), "oblique.tsv")
						require.NoError(t, pipeline.WriteGlossed(path, got))
						reloaded, err := pipeline.ReadGlossed(path)
						require.NoError(t, err)
						assert.Equal(t, got, reloaded)
						book, coverage, err := pipeline.Assemble(reloaded, portuguese.PhoneticTransliterator())
						require.NoError(t, err)
						text := "Em mim"
						if prep == "entre" {
							text = "Entre mim"
						}
						if following {
							text += "; casa."
						} else {
							text += "."
						}
						assert.Equal(t, text, book.Chapters[0].Verses[0].Text)
						assert.Equal(t, text, book.Chapters[0].Verses[0].Debug)
						assert.Equal(t, pipeline.Coverage{Translated: len(tokens), Total: len(tokens)}, coverage)
						assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. "+text+"\n", pipeline.PlainText(book, "Capítulo"))
						assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. "+text+"\n", pipeline.DebugMarkdown(book, "Capítulo"))
						assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 "+text+"\n", pipeline.USFM(book))
						assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
					}
				}
			}
		}
	}
}
