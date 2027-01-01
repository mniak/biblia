package translate

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func comitativeTokens(lemma string, prefix bool) []pipeline.Token {
	tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
	if prefix {
		tokens = append([]pipeline.Token{{Lang: "H", Lemma: "2050b", Morph: "C", Text: "וְ", WordID: "shared"}}, tokens...)
	}
	for i := range tokens {
		tokens[i].Ref = fmt.Sprintf("EXO.2.3.1.%d", i+1)
	}
	return tokens
}

func comitativeGlossary(prep, suffix, prefix string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "5973", Class: pipeline.ClassParticle, Translation: prep},
		{Lemma: "5978", Class: pipeline.ClassParticle, Translation: prep},
		{Lemma: "2967a", Class: pipeline.ClassParticle, Translation: suffix},
		{Lemma: "2050b", Class: pipeline.ClassParticle, Translation: prefix},
	}}
}

func TestComitativeGlossJointMatrix(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"5973", "5978"} {
		for _, prefix := range []bool{false, true} {
			for _, prefixText := range []string{"e", "custom conjunction", "", "-"} {
				for _, prep := range []string{"com", "", "-", "Com", " com", "com ", "junto de", "para com", "comigo", "para", "entre", "custom"} {
					for _, suffix := range []string{"meu", "", "-", "Meu", " meu", "meu ", "minha", "eu", "me", "mim", "comigo", "Ana", "custom phrase"} {
						tokens := comitativeTokens(lemma, prefix)
						glossaries := comitativeGlossary(prep, suffix, prefixText)
						original, entries := slices.Clone(tokens), slices.Clone(glossaries[pipeline.Hebrew])
						want := pipeline.Gloss(tokens, glossaries, c)
						if prep == "com" && suffix == "meu" {
							want[len(want)-2].Translation, want[len(want)-1].Translation = pipeline.Omit, "comigo"
						}
						got := requireGlossTokens(t, tokens, glossaries, c, contextual)
						assert.Equal(t, want, got, "lemma=%s prefix=%v prep=%q suffix=%q", lemma, prefix, prep, suffix)
						assert.Equal(t, original, tokens)
						assert.Equal(t, entries, glossaries[pipeline.Hebrew])
						assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
						if prep == "com" && suffix == "meu" {
							assert.Equal(t, got, requireGlossTokens(t, tokens, comitativeGlossary("-", "comigo", prefixText), c, contextual))
						}
					}
				}
			}
		}
	}
	for _, missing := range []string{"5973", "2967a"} {
		tokens := comitativeTokens("5973", false)
		glossaries := comitativeGlossary("com", "meu", "e")
		glossaries[pipeline.Hebrew] = slices.DeleteFunc(glossaries[pipeline.Hebrew], func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
		assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
	}
}

func TestComitativeGlossExclusions(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, morphs := range [][]string{{"R", "To", "Sp1cs"}, {"R", "C", "Sp1cs"}, {"R", "blank", "Sp1cs"}, {"R", "Ncfsc", "Sp1cs"}, {"R", "Vqc", "Sp1cs"}, {"R", "R", "Sp1cs"}, {"R", "Sp1cs", "C"}, {"Vqp3ms", "Sp1cs"}, {"Vqc", "Sp1cs"}, {"Vqrmsc", "Sp1cs"}, {"Acmsc", "Sp1cs"}, {"R", "Sp1cp"}, {"R", "Sp2fs"}, {"R", "Sp3fs"}} {
		var tokens []pipeline.Token
		for i, morph := range morphs {
			lemma := "host"
			switch morph {
			case "R":
				lemma = "5973"
			case "To":
				lemma = "853"
			case "C":
				lemma = "2050b"
			case "Sp1cs":
				lemma = "2967a"
			case "Sp1cp", "Sp2fs", "Sp3fs":
				lemma = "other"
			}
			tokens = append(tokens, pipeline.Token{Ref: fmt.Sprintf("EXO.2.3.1.%d", i+1), Lang: "H", Lemma: lemma, Morph: morph, Text: "אָב"})
		}
		glossaries := comitativeGlossary("com", "meu", "-")
		glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
			pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "rapariga"},
			pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
			pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassAdjective, Translation: "dois"},
			pipeline.GlossaryEntry{Lemma: "other", Class: pipeline.ClassParticle, Translation: "meu"},
			pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"})
		want := pipeline.Gloss(tokens, glossaries, c)
		if slices.Equal(morphs, []string{"R", "Ncfsc", "Sp1cs"}) {
			want[2].Translation = "minha"
		}
		for i, token := range tokens {
			if token.Lemma == "853" {
				want[i].Translation = pipeline.Omit
			}
		}
		assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual), "%v", morphs)
	}
	first := comitativeTokens("5973", true)
	second := comitativeTokens("5978", false)
	for i := range second {
		second[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
	}
	tokens := append(append(slices.Clone(first), second...), first...)
	glossaries := comitativeGlossary("com", "meu", "e")
	want := pipeline.Gloss(tokens, glossaries, c)
	want[3].Translation, want[4].Translation = pipeline.Omit, "comigo"
	assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestComitativeGlossCyclesRemainIndependent(t *testing.T) {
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
	first := add(p("2050b", "C"), p("5978", "R"), p("2967a", "Sp1cs"))
	second := add(p("5973", "R"), p("2967a", "Sp1cs"))
	glossaries := comitativeGlossary("com", "meu", "e")
	glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
		pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
		pipeline.GlossaryEntry{Lemma: "413", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"},
		pipeline.GlossaryEntry{Lemma: "1886d", Class: pipeline.ClassParticle, Translation: "ela"},
		pipeline.GlossaryEntry{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"},
		pipeline.GlossaryEntry{Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"},
		pipeline.GlossaryEntry{Lemma: "verb", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
		pipeline.GlossaryEntry{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"})
	original, entries := slices.Clone(tokens), slices.Clone(glossaries[pipeline.Hebrew])
	baseline := pipeline.Gloss(tokens, glossaries, c)
	for i, text := range previous {
		baseline[i].Translation = text
	}
	want := slices.Clone(baseline)
	for _, i := range []int{first, second} {
		want[i-1].Translation, want[i].Translation = pipeline.Omit, "comigo"
	}
	got := requireGlossTokens(t, tokens, glossaries, c, contextual)
	assert.Equal(t, want, got)
	assert.Equal(t, "que permaneça", got[explicit].Translation)
	assert.Equal(t, original, tokens)
	assert.Equal(t, entries, glossaries[pipeline.Hebrew])
	assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestComitativeGlossPausesAndFormats(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"5973", "5978"} {
		for _, prefix := range []bool{false, true} {
			for pause := 0; pause < len(comitativeTokens(lemma, prefix)); pause++ {
				for _, maqaf := range []bool{false, true} {
					for _, following := range []bool{false, true} {
						tokens := comitativeTokens(lemma, prefix)
						tokens[pause].Text += "֑"
						if maqaf {
							tokens[len(tokens)-1].Text += "־"
						}
						if following {
							tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"})
						}
						glossaries := comitativeGlossary("com", "meu", "e")
						glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"})
						want := pipeline.Gloss(tokens, glossaries, c)
						i := 1
						if prefix {
							i = 2
						}
						want[i-1].Translation, want[i].Translation = pipeline.Omit, "comigo"
						got := requireGlossTokens(t, tokens, glossaries, c, contextual)
						assert.Equal(t, want, got)
						assert.True(t, got[pause].Pause)
						path := filepath.Join(t.TempDir(), "comitative.tsv")
						require.NoError(t, pipeline.WriteGlossed(path, got))
						reloaded, err := pipeline.ReadGlossed(path)
						require.NoError(t, err)
						assert.Equal(t, got, reloaded)
						book, coverage, err := pipeline.Assemble(reloaded, portuguese.PhoneticTransliterator())
						require.NoError(t, err)
						text := "Comigo"
						if prefix {
							text = "E comigo"
						}
						if following {
							text += "; casa."
						} else {
							text += "."
						}
						assert.Equal(t, text, book.Chapters[0].Verses[0].Text)
						assert.Equal(t, text, book.Chapters[0].Verses[0].Debug)
						assert.Equal(t, 1, strings.Count(strings.ToLower(text), "comigo"))
						assert.NotContains(t, text, "  ")
						assert.Equal(t, pipeline.Coverage{Translated: len(tokens), Total: len(tokens)}, coverage)
						assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. "+text+"\n", pipeline.PlainText(book, "Capítulo"))
						assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. "+text+"\n", pipeline.DebugMarkdown(book, "Capítulo"))
						assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 "+text+"\n", pipeline.USFM(book))
					}
				}
			}
		}
	}
}

func TestComitativePrefixEmission(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, prefix := range []string{"e", "custom conjunction", "", "-"} {
		tokens := comitativeTokens("5978", true)
		got := requireGlossTokens(t, tokens, comitativeGlossary("com", "meu", prefix), c, contextual)
		control := pipeline.Gloss(tokens, comitativeGlossary("-", "comigo", prefix), c)
		assert.Equal(t, control, got)
		book, coverage, err := pipeline.Assemble(got, portuguese.PhoneticTransliterator())
		require.NoError(t, err)
		want, wantCoverage, err := pipeline.Assemble(control, portuguese.PhoneticTransliterator())
		require.NoError(t, err)
		assert.Equal(t, want, book)
		assert.Equal(t, wantCoverage, coverage)
		if prefix == "" {
			assert.Contains(t, book.Chapters[0].Verses[0].Debug, "`")
		} else {
			assert.NotContains(t, book.Chapters[0].Verses[0].Debug, "`")
		}
		assert.Equal(t, 1, strings.Count(strings.ToLower(book.Chapters[0].Verses[0].Text), "comigo"))
	}
}
