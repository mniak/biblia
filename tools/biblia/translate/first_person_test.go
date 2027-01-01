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

func firstPersonGlossary(prep, suffix string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "413", Class: pipeline.ClassParticle, Translation: prep},
		{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: prep},
		{Lemma: "2967a", Class: pipeline.ClassParticle, Translation: suffix},
	}}
}

func TestFirstPersonGlossGuards(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"413", "3807a"} {
		for _, prep := range []string{"para", "", "-", "Para", " para", "para ", "a", "contra", "até", "com", "entre", "de", "em", "junto de", "para com", "para mim", "custom"} {
			for _, suffix := range []string{"meu", "mim", "", "-", "eu", "me", "minha", "meus", "nosso", "nós", "de mim", "Meu", "Mim", " meu", "mim ", "Ana", "custom phrase"} {
				tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
				glossaries := firstPersonGlossary(prep, suffix)
				original := slices.Clone(tokens)
				originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
				want := pipeline.Gloss(tokens, glossaries, c)
				if prep == "para" && suffix == "meu" {
					want[1].Translation = "mim"
				}
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got, "lemma=%s prep=%q suffix=%q", lemma, prep, suffix)
				assert.Equal(t, original, tokens)
				assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
				assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
			}
		}
	}
	for _, lemma := range []string{"413", "3807a"} {
		for _, missing := range []string{lemma, "2967a"} {
			tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
			glossaries := firstPersonGlossary("para", "meu")
			glossaries[pipeline.Hebrew] = slices.DeleteFunc(glossaries[pipeline.Hebrew], func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
			assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
		}
	}
}

func TestFirstPersonGlossContextAndExclusions(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonGlossContext(t, lemma) })
	}
}

func testFirstPersonGlossContext(t *testing.T, hostLemma string) {
	c, contextual := markerConjugator(t)
	for _, morphs := range [][]string{
		{"R", "Sp1cs"}, {"C", "R", "Sp1cs"}, {"R", "R", "Sp1cs"}, {"R", "Ncmsc", "Sp1cs"},
		{"R", "Vqc", "Sp1cs"}, {"R", "To", "Sp1cs"}, {"R", "C", "Sp1cs"}, {"R", "blank", "Sp1cs"},
		{"R", "Sp1cs", "C"}, {"Ncmsc", "Sp1cs"}, {"Vqp3ms", "Sp1cs"}, {"Vqc", "Sp1cs"},
		{"Vqrmsc", "Sp1cs"}, {"Acmsc", "Sp1cs"}, {"Pp1cs"}, {"R", "Sp1cp"}, {"R", "Sp2ms"},
	} {
		t.Run(fmt.Sprint(morphs), func(t *testing.T) {
			var tokens []pipeline.Token
			for i, morph := range morphs {
				lemma := "host"
				switch morph {
				case "R":
					lemma = hostLemma
				case "Sp1cs":
					lemma = "2967a"
				case "Sp1cp", "Sp2ms", "Pp1cs":
					lemma = "other"
				case "To":
					lemma = "853"
				case "C":
					lemma = "C"
				}
				tokens = append(tokens, pipeline.Token{Ref: fmt.Sprintf("GEN.2.3.1.%d", i+1), Lang: "H", Lemma: lemma, Morph: morph, Text: "אָב"})
			}
			glossaries := firstPersonGlossary("para", "meu")
			glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
				pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassAdjective, Translation: "dois"},
				pipeline.GlossaryEntry{Lemma: "other", Class: pipeline.ClassParticle, Translation: "nós"},
				pipeline.GlossaryEntry{Lemma: "C", Class: pipeline.ClassParticle, Translation: "-"},
				pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"})
			want := pipeline.Gloss(tokens, glossaries, c)
			for i, token := range tokens {
				if token.Morph == "To" {
					want[i].Translation = pipeline.Omit
				}
			}
			if slices.Equal(morphs, []string{"R", "Sp1cs"}) {
				want[1].Translation = "mim"
			}
			if slices.Equal(morphs, []string{"Ncmsc", "Sp1cs"}) || slices.Equal(morphs, []string{"R", "Ncmsc", "Sp1cs"}) {
				want[len(want)-1].Translation = "minha"
			}
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
		})
	}
	for _, morph := range []string{"Vqp3ms", "Vqc"} {
		tokens := []pipeline.Token{
			{Ref: "GEN.1.1.1.1", Lang: "H", Lemma: "verb", Morph: morph},
			{Ref: "GEN.1.1.1.2", Lang: "H", Lemma: "5204a", Morph: "Sp1cs"},
		}
		glossaries := map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
			{Lemma: "verb", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"},
			{Lemma: "5204a", Class: pipeline.ClassParticle, Translation: "eu"},
		}}
		assert.Equal(t, pipeline.Gloss(tokens, glossaries, c), requireGlossTokens(t, tokens, glossaries, c, contextual))
	}
}

func TestFirstPersonGlossCyclesRemainIndependent(t *testing.T) {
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
			p.Ref, p.Lang, p.Text = fmt.Sprintf("EXO.1.1.%d.%d", word, i+1), "H", "אָב"
			tokens = append(tokens, p)
		}
		return len(tokens) - 1
	}
	p := func(lemma, morph string) pipeline.Token { return pipeline.Token{Lemma: lemma, Morph: morph} }
	prep, first := p("413", "R"), p("2967a", "Sp1cs")
	changes := map[int]string{}
	changes[add(prep, p("host", "Ncfsc"), p("1886d", "Sp3fs"))] = "dela"
	changes[add(prep, p("2050c", "Sp3ms"))] = "ele"
	firstIndex := add(prep, first)
	lamedIndex := add(p("3807a", "R"), first)
	add(p("verb", "Vqp3ms"))
	secondIndex := add(prep, first)
	add(p("verb", "Vqi2ms"))
	secondLamedIndex := add(p("3807a", "R"), first)
	changes[add(p("853", "To"))] = pipeline.Omit
	add(p("408", "Tn"))
	changes[add(p("verb", "Vqj2fs"))] = "guardes"
	add(p("408", "Tn"))
	filledIndex := add(p("verb", "Vqj3ms"))
	changes[add(p("verb", "Vqv2ms"), p("1886j", "Sh"))] = pipeline.Omit
	glossaries := firstPersonGlossary("para", "meu")
	glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew],
		pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"},
		pipeline.GlossaryEntry{Lemma: "1886d", Class: pipeline.ClassParticle, Translation: "ela"},
		pipeline.GlossaryEntry{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"},
		pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"},
		pipeline.GlossaryEntry{Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"},
		pipeline.GlossaryEntry{Lemma: "1886j", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "verb", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"})
	original := slices.Clone(tokens)
	originalGlossary := slices.Clone(glossaries[pipeline.Hebrew])
	baseline := pipeline.Gloss(tokens, glossaries, c)
	for i, translation := range changes {
		baseline[i].Translation = translation
	}
	baseline[firstIndex].Translation, baseline[secondIndex].Translation = "mim", "mim"
	want := slices.Clone(baseline)
	want[lamedIndex].Translation, want[secondLamedIndex].Translation = "mim", "mim"
	got := requireGlossTokens(t, tokens, glossaries, c, contextual)
	assert.Equal(t, want, got)
	assert.Equal(t, "que permaneça", got[filledIndex].Translation)
	assert.Equal(t, original, tokens)
	assert.Equal(t, originalGlossary, glossaries[pipeline.Hebrew])
	assert.Equal(t, got, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestFirstPersonGlossBlocks(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonGlossBlocks(t, lemma) })
	}
}

func testFirstPersonGlossBlocks(t *testing.T, hostLemma string) {
	c, contextual := markerConjugator(t)
	first := prepositionalTokens(hostLemma, "2967a", "Sp1cs")
	second := slices.Clone(first)
	for i := range second {
		second[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
	}
	tokens := append(append(slices.Clone(first), second...), first...)
	glossaries := firstPersonGlossary("para", "meu")
	want := pipeline.Gloss(tokens, glossaries, c)
	want[3].Translation = "mim"
	assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
}

func TestFirstPersonGlossPausesAndFormats(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonGlossPausesAndFormats(t, lemma) })
	}
}

func testFirstPersonGlossPausesAndFormats(t *testing.T, hostLemma string) {
	c, contextual := markerConjugator(t)
	for _, pause := range []int{0, 1} {
		for _, maqaf := range []bool{false, true} {
			for _, suffix := range []string{"meu", "mim"} {
				tokens := prepositionalTokens(hostLemma, "2967a", "Sp1cs")
				tokens[pause].Text += "֑"
				if maqaf {
					tokens[1].Text += "־"
				}
				tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.2.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"})
				glossaries := firstPersonGlossary("para", suffix)
				glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"})
				want := pipeline.Gloss(tokens, glossaries, c)
				want[1].Translation = "mim"
				got := requireGlossTokens(t, tokens, glossaries, c, contextual)
				assert.Equal(t, want, got)
				path := filepath.Join(t.TempDir(), "first-person.tsv")
				require.NoError(t, pipeline.WriteGlossed(path, got))
				reloaded, err := pipeline.ReadGlossed(path)
				require.NoError(t, err)
				assert.Equal(t, got, reloaded)
				book, coverage, err := pipeline.Assemble(reloaded, portuguese.PhoneticTransliterator())
				require.NoError(t, err)
				assert.Equal(t, "Para mim; casa.", book.Chapters[0].Verses[0].Text)
				assert.Equal(t, book.Chapters[0].Verses[0].Text, book.Chapters[0].Verses[0].Debug)
				assert.Equal(t, pipeline.Coverage{Translated: 3, Total: 3}, coverage)
				assert.Equal(t, "EXO\n\nCapítulo 2\n\n3. Para mim; casa.\n", pipeline.PlainText(book, "Capítulo"))
				assert.Equal(t, "# EXO\n\n## Capítulo 2\n\n3. Para mim; casa.\n", pipeline.DebugMarkdown(book, "Capítulo"))
				assert.Equal(t, "\\id EXO\n\\usfm 3.0\n\\h EXO\n\\mt1 EXO\n\\c 2\n\\p\n\\v 3 Para mim; casa.\n", pipeline.USFM(book))
			}
		}
	}
}

func TestFirstPersonGlossVerseEdges(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"413", "3807a"} {
		for _, pause := range []int{0, 1} {
			for _, suffix := range []string{"meu", "mim"} {
				for _, preceding := range []bool{false, true} {
					tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
					tokens[pause].Text += "֑"
					wantText := "Para mim."
					if preceding {
						for i := range tokens {
							tokens[i].Ref = fmt.Sprintf("EXO.2.3.2.%d", i+1)
						}
						tokens = append([]pipeline.Token{{Ref: "EXO.2.3.1.1", Lang: "H", Lemma: "host", Morph: "Ncmsa", Text: "אָב"}}, tokens...)
						wantText = "Casa para mim."
					}
					glossaries := firstPersonGlossary("para", suffix)
					glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"})
					got := requireGlossTokens(t, tokens, glossaries, c, contextual)
					want := pipeline.Gloss(tokens, glossaries, c)
					want[len(want)-1].Translation = "mim"
					assert.Equal(t, want, got)
					book, coverage, err := pipeline.Assemble(got, portuguese.PhoneticTransliterator())
					require.NoError(t, err)
					assert.Equal(t, wantText, book.Chapters[0].Verses[0].Text)
					assert.Equal(t, wantText, book.Chapters[0].Verses[0].Debug)
					assert.Equal(t, pipeline.Coverage{Translated: len(tokens), Total: len(tokens)}, coverage)
					assert.Contains(t, pipeline.USFM(book), "\\v 3 "+wantText+"\n")
				}
			}
		}
	}
}

func TestFirstPersonGlossOtherLemmasRespectContextualRules(t *testing.T) {
	c, contextual := markerConjugator(t)
	for _, lemma := range []string{"5973", "854", "871a", "996", "4480", "unknown"} {
		for _, prep := range []string{"para", "com", "entre", "de", "em"} {
			tokens := prepositionalTokens(lemma, "2967a", "Sp1cs")
			glossaries := firstPersonGlossary("para", "meu")
			glossaries[pipeline.Hebrew] = append(glossaries[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: lemma, Class: pipeline.ClassParticle, Translation: prep})
			want := pipeline.Gloss(tokens, glossaries, c)
			if lemma == "5973" && prep == "com" {
				want[0].Translation, want[1].Translation = pipeline.Omit, "comigo"
			}
			if (lemma == "871a" && prep == "em") || (lemma == "996" && prep == "entre") {
				want[1].Translation = "mim"
			}
			assert.Equal(t, want, requireGlossTokens(t, tokens, glossaries, c, contextual))
		}
	}
}
