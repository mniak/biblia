package translate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/macula"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func motionTestTables(t *testing.T) portuguese.Tables {
	t.Helper()
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	return tables
}

func descentTokens() []pipeline.Token {
	return []pipeline.Token{
		{Ref: "EXO.2.3.8.1", WordID: "prefix", Lang: "H", Lemma: "2050b", Morph: "C", Text: "וְ"},
		{Ref: "EXO.2.3.8.2", WordID: "verb", Lang: "H", Lemma: "3381", Morph: "Vqq2fs", Text: "יָרַדְתְּ"},
		{Ref: "EXO.2.3.9.1", WordID: "article", Lang: "H", Lemma: "1886a", Morph: "Td", Text: "הַ"},
		{Ref: "EXO.2.3.9.2", WordID: "noun", Lang: "H", Lemma: "1637", Morph: "Ncbsa", Text: "גֹּ֑רֶן"},
	}
}

func descentGlossary(base, article, noun, prefix string) map[string][]pipeline.GlossaryEntry {
	return map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: {
		{Lemma: "3381", Class: pipeline.ClassVerb, Stem: "qal", Translation: base},
		{Lemma: "1886a", Class: pipeline.ClassParticle, Translation: article},
		{Lemma: "1637", Class: pipeline.ClassNoun, Translation: noun},
		{Lemma: "2050b", Class: pipeline.ClassParticle, Translation: prefix},
	}}
}

func syntheticMotionLoader(book string, chapter int, tokens []pipeline.Token) ([]hebrew.MotionEvidence, error) {
	return []hebrew.MotionEvidence{{VerbID: "verb", ArticleID: "article", NounID: "noun"}}, nil
}

func TestMotionGlossJointGuards(t *testing.T) {
	c, negative := markerConjugator(t)
	tokens := descentTokens()
	plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
	require.NoError(t, err)
	require.Len(t, plan.matches, 1)
	for _, base := range []string{"cair", "descer", "", "-", "caiu", "Cair", "cair cedo"} {
		for _, article := range []string{"o", "a", "para a", "", "-", "O", "custom phrase"} {
			for _, noun := range []string{"eira", "", "-", "Eira", "a eira"} {
				glossaries := descentGlossary(base, article, noun, "e")
				original := slices.Clone(tokens)
				entries := slices.Clone(glossaries[pipeline.Hebrew])
				baseline := requireGlossTokens(t, tokens, glossaries, c, negative)
				want := slices.Clone(baseline)
				if (base == "cair" || base == "descer") && (article == "o" || article == "a" || article == "para a") && noun == "eira" {
					want[1].Translation = "descerás"
					want[2].Translation = "para a"
				}
				got, err := glossTokens(tokens, glossaries, c, negative, motionTestTables(t), plan)
				require.NoError(t, err)
				assert.Equal(t, want, got)
				assert.Equal(t, original, tokens)
				assert.Equal(t, entries, glossaries[pipeline.Hebrew])
				again, err := glossTokens(tokens, glossaries, c, negative, motionTestTables(t), plan)
				require.NoError(t, err)
				assert.Equal(t, got, again)
			}
		}
	}
	for _, missing := range []string{"3381", "1886a", "1637"} {
		g := descentGlossary("cair", "o", "eira", "e")
		g[pipeline.Hebrew] = slices.DeleteFunc(g[pipeline.Hebrew], func(e pipeline.GlossaryEntry) bool { return e.Lemma == missing })
		got, err := glossTokens(tokens, g, c, negative, motionTestTables(t), plan)
		require.NoError(t, err)
		assert.Equal(t, requireGlossTokens(t, tokens, g, c, negative), got)
	}
	noEvidence, err := prepareMotion(tokens, "../../../tables", func(string, int, []pipeline.Token) ([]hebrew.MotionEvidence, error) { return nil, nil })
	require.NoError(t, err)
	g := descentGlossary("cair", "o", "eira", "e")
	got, err := glossTokens(tokens, g, c, negative, motionTestTables(t), noEvidence)
	require.NoError(t, err)
	assert.Equal(t, requireGlossTokens(t, tokens, g, c, negative), got)
}

func TestMotionGlossFormsPausesAndFormats(t *testing.T) {
	c, negative := markerConjugator(t)
	for _, morph := range []string{"Vqq2fs", "Vqw3fs"} {
		for _, pause := range []int{0, 1, 3} {
			for _, prefix := range []string{"e", "", "-", "custom prefix"} {
				for _, following := range []bool{false, true} {
					tokens := descentTokens()
					tokens[1].Morph = morph
					tokens[3].Text = "גֹּרֶן"
					tokens[pause].Text += "֑"
					if following {
						tokens = append(tokens, pipeline.Token{Ref: "EXO.2.3.10.1", WordID: "after", Lang: "H", Lemma: "other", Morph: "Ncmsa", Text: "אָב"})
					}
					plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
					require.NoError(t, err)
					g := descentGlossary("cair", "o", "eira", prefix)
					g[pipeline.Hebrew] = append(g[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "other", Class: pipeline.ClassNoun, Translation: "casa"})
					got, err := glossTokens(tokens, g, c, negative, motionTestTables(t), plan)
					require.NoError(t, err)
					want := pipeline.Gloss(tokens, g, c)
					verb := "descerás"
					if morph == "Vqw3fs" {
						verb = "desceu"
					}
					want[1].Translation = verb
					want[2].Translation = "para a"
					assert.Equal(t, want, got)
					file := filepath.Join(t.TempDir(), "glossed.tsv")
					require.NoError(t, pipeline.WriteGlossed(file, got))
					read, err := pipeline.ReadGlossed(file)
					require.NoError(t, err)
					assert.Equal(t, got, read)
					book, cov, err := pipeline.Assemble(read, portuguese.PhoneticTransliterator())
					require.NoError(t, err)
					control, controlCov, err := pipeline.Assemble(want, portuguese.PhoneticTransliterator())
					require.NoError(t, err)
					assert.Equal(t, control, book)
					assert.Equal(t, controlCov, cov)
					text := book.Chapters[0].Verses[0].Text
					assert.Contains(t, strings.ToLower(text), "para a eira")
					assert.NotContains(t, text, "para para")
					assert.NotContains(t, text, "  ")
					if prefix == "e" && pause == 3 {
						expected := "E " + verb + " para a eira."
						if following {
							expected = "E " + verb + " para a eira; casa."
						}
						assert.Equal(t, expected, text)
					}
					assert.Contains(t, pipeline.USFM(book), text)
					assert.Contains(t, pipeline.PlainText(book, "Capítulo"), text)
					assert.Contains(t, pipeline.DebugMarkdown(book, "Capítulo"), book.Chapters[0].Verses[0].Debug)
					stable := descentGlossary("descer", "para a", "eira", prefix)
					stable[pipeline.Hebrew] = append(stable[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "other", Class: pipeline.ClassNoun, Translation: "casa"})
					again, err := glossTokens(tokens, stable, c, negative, motionTestTables(t), plan)
					require.NoError(t, err)
					assert.Equal(t, got, again)
				}
			}
		}
	}
	tables, err := portuguese.ReadTables("../../../tables")
	require.NoError(t, err)
	explicit, err := portuguese.Conjugator(tables, bible.VerbForm{Verb: "descer", Form: "perfect", Person: "3s", Translated: "desceu explicitamente"})
	require.NoError(t, err)
	tokens := descentTokens()
	tokens[1].Morph = "Vqw3fs"
	plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
	require.NoError(t, err)
	got, err := glossTokens(tokens, descentGlossary("cair", "o", "eira", "e"), explicit, func(s string) pipeline.Conjugator { return explicit.WithNegativeJussive(s) }, motionTestTables(t), plan)
	require.NoError(t, err)
	assert.Equal(t, "desceu explicitamente", got[1].Translation)
}

func TestMotionPreflightAndPersistence(t *testing.T) {
	c, negative := markerConjugator(t)
	tokens := descentTokens()
	g := descentGlossary("cair", "o", "eira", "e")
	for _, message := range []string{"source unavailable", "checksum mismatch", "unaligned leaf"} {
		file := filepath.Join(t.TempDir(), "glossed.tsv")
		require.NoError(t, os.WriteFile(file, []byte("old sentinel"), 0o644))
		err := glossBookData(tokens, g, c, negative, "../../../tables", file, func(string, int, []pipeline.Token) ([]hebrew.MotionEvidence, error) { return nil, errors.New(message) })
		require.ErrorContains(t, err, message)
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		assert.Equal(t, "old sentinel", string(data))
	}
	file := filepath.Join(t.TempDir(), "glossed.tsv")
	require.NoError(t, os.WriteFile(file, []byte("old sentinel"), 0o644))
	err := glossBookData(tokens, g, c, negative, t.TempDir(), file, syntheticMotionLoader)
	require.Error(t, err)
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "old sentinel", string(data))
	called := false
	_, err = prepareMotion(tokens, "../../../tables", func(book string, ch int, ts []pipeline.Token) ([]hebrew.MotionEvidence, error) {
		called = true
		assert.Equal(t, "EXO", book)
		assert.Equal(t, 2, ch)
		return syntheticMotionLoader(book, ch, ts)
	})
	require.NoError(t, err)
	assert.True(t, called)
	called = false
	other := slices.Clone(tokens)
	other[1].Lemma = "5307"
	p, err := prepareMotion(other, "../../../tables", func(string, int, []pipeline.Token) ([]hebrew.MotionEvidence, error) {
		called = true
		return nil, errors.New("unexpected")
	})
	require.NoError(t, err)
	assert.Empty(t, p.matches)
	assert.False(t, called)
	cs, err := hebrew.ReadMotionConstructions("../../../tables/hebrew/motion_constructions.tsv")
	require.NoError(t, err)
	for _, morph := range []string{"Vqc", "Vqj2fs", "Vqrmsa"} {
		ts := slices.Clone(tokens)
		ts[1].Morph = morph
		chapters, err := motionChapters(ts, cs)
		require.NoError(t, err)
		assert.Equal(t, []motionChapter{{"EXO", 2}}, chapters)
	}
	other = slices.Clone(tokens)
	other[3].Ref = "EXO.2.4.9.2"
	chapters, err := motionChapters(other, cs)
	require.NoError(t, err)
	assert.Empty(t, chapters)
}

type refusingMotionConjugator struct{ pipeline.Conjugator }

func (c refusingMotionConjugator) Conjugate(base, morph string) (string, bool) {
	if base == "descer" {
		return "", false
	}
	return c.Conjugator.Conjugate(base, morph)
}

func TestMotionConflictsAndFailure(t *testing.T) {
	c, negative := markerConjugator(t)
	tokens := descentTokens()
	g := descentGlossary("cair", "o", "eira", "e")
	plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
	require.NoError(t, err)
	duplicate := *plan
	duplicate.matches = append(slices.Clone(plan.matches), plan.matches[0])
	got, err := glossTokens(tokens, g, c, negative, motionTestTables(t), &duplicate)
	require.ErrorContains(t, err, "conflicting motion")
	assert.Nil(t, got)
	bad := *plan
	bad.matches = []hebrew.MotionMatch{{Verb: -1, Article: 2, Noun: 3, Sense: "descend", Relation: "destination"}}
	got, err = glossTokens(tokens, g, c, negative, motionTestTables(t), &bad)
	require.ErrorContains(t, err, "out of range")
	assert.Nil(t, got)
	got, err = glossTokens(tokens, g, refusingMotionConjugator{c}, negative, motionTestTables(t), plan)
	require.ErrorContains(t, err, "cannot realize")
	assert.Nil(t, got)
	ts := slices.Clone(tokens)
	ts[2].Lemma, ts[2].Morph = "853", "To"
	entries := append(slices.Clone(g[pipeline.Hebrew]), pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "o"})
	got, err = glossTokens(ts, map[string][]pipeline.GlossaryEntry{pipeline.Hebrew: entries}, c, negative, motionTestTables(t), plan)
	require.ErrorContains(t, err, "conflicting translation")
	assert.Nil(t, got)
	stable := descentGlossary("descer", "para a", "eira", "e")
	got, err = glossTokens(tokens, stable, c, negative, motionTestTables(t), &duplicate)
	require.Error(t, err)
	assert.Nil(t, got)
}

func TestMotionWithPreviousRulesAndGlobalFallback(t *testing.T) {
	c, negative := markerConjugator(t)
	tokens := descentTokens()
	g := descentGlossary("cair", "o", "eira", "e")
	extra := []pipeline.Token{
		{Lemma: "853", Morph: "To"}, {Lemma: "3381", Morph: "VHp3ms"}, {Lemma: "5307", Morph: "Vqw3fs"},
		{Lemma: "7788", Morph: "Vqw3fs"}, {Lemma: "408", Morph: "Tn"}, {Lemma: "guard", Morph: "Vqj2fs"},
	}
	for i, tok := range extra {
		tok.Ref = fmt.Sprintf("EXO.2.3.%d.1", 10+i)
		tok.WordID = fmt.Sprintf("other-%d", i)
		tok.Lang = "H"
		tok.Text = "א"
		tokens = append(tokens, tok)
	}
	word := 16
	for _, parts := range [][]pipeline.Token{
		{{Lemma: "host", Morph: "Ncfsc"}, {Lemma: "1886d", Morph: "Sp3fs"}},
		{{Lemma: "413", Morph: "R"}, {Lemma: "2050c", Morph: "Sp3ms"}},
		{{Lemma: "413", Morph: "R"}, {Lemma: "2967a", Morph: "Sp1cs"}},
		{{Lemma: "3807a", Morph: "R"}, {Lemma: "2967a", Morph: "Sp1cs"}},
		{{Lemma: "2050b", Morph: "C"}, {Lemma: "5978", Morph: "R"}, {Lemma: "2967a", Morph: "Sp1cs"}},
		{{Lemma: "871a", Morph: "R"}, {Lemma: "2967a", Morph: "Sp1cs"}},
		{{Lemma: "996", Morph: "R"}, {Lemma: "2967a", Morph: "Sp1cs"}},
	} {
		for i, tok := range parts {
			tok.Ref = fmt.Sprintf("EXO.2.3.%d.%d", word, i+1)
			tok.WordID = tok.Ref
			tok.Lang = "H"
			tok.Text = "א"
			tokens = append(tokens, tok)
		}
		word++
	}
	g[pipeline.Hebrew] = append(g[pipeline.Hebrew],
		pipeline.GlossaryEntry{Lemma: "host", Class: pipeline.ClassNoun, Translation: "casa"},
		pipeline.GlossaryEntry{Lemma: "1886d", Class: pipeline.ClassParticle, Translation: "ela"},
		pipeline.GlossaryEntry{Lemma: "2050c", Class: pipeline.ClassParticle, Translation: "dele"},
		pipeline.GlossaryEntry{Lemma: "2967a", Class: pipeline.ClassParticle, Translation: "meu"},
		pipeline.GlossaryEntry{Lemma: "413", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "3807a", Class: pipeline.ClassParticle, Translation: "para"},
		pipeline.GlossaryEntry{Lemma: "5978", Class: pipeline.ClassParticle, Translation: "com"},
		pipeline.GlossaryEntry{Lemma: "871a", Class: pipeline.ClassParticle, Translation: "em"},
		pipeline.GlossaryEntry{Lemma: "996", Class: pipeline.ClassParticle, Translation: "entre"})
	g[pipeline.Hebrew] = append(g[pipeline.Hebrew], pipeline.GlossaryEntry{Lemma: "853", Class: pipeline.ClassParticle, Translation: "com"}, pipeline.GlossaryEntry{Lemma: "5307", Class: pipeline.ClassVerb, Stem: "qal", Translation: "cair"}, pipeline.GlossaryEntry{Lemma: "7788", Class: pipeline.ClassVerb, Stem: "qal", Translation: "descer"}, pipeline.GlossaryEntry{Lemma: "408", Class: pipeline.ClassParticle, Translation: "não"}, pipeline.GlossaryEntry{Lemma: "guard", Class: pipeline.ClassVerb, Stem: "qal", Translation: "guardar"})
	plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
	require.NoError(t, err)
	baseline := requireGlossTokens(t, tokens, g, c, negative)
	want := slices.Clone(baseline)
	want[1].Translation = "descerás"
	want[2].Translation = "para a"
	got, err := glossTokens(tokens, g, c, negative, motionTestTables(t), plan)
	require.NoError(t, err)
	assert.Equal(t, want, got)
	assert.Equal(t, baseline[5].Translation, got[5].Translation)
	assert.Contains(t, got[5].Translation, "caido")
	assert.Equal(t, "caiu", got[6].Translation)
	assert.Equal(t, "desceu", got[7].Translation)
	assert.Equal(t, "guardes", got[9].Translation)
	assert.Equal(t, "dela", got[11].Translation)
	assert.Equal(t, "ele", got[13].Translation)
	assert.Equal(t, "mim", got[15].Translation)
	assert.Equal(t, "mim", got[17].Translation)
	assert.Equal(t, pipeline.Omit, got[19].Translation)
	assert.Equal(t, "comigo", got[20].Translation)
	assert.Equal(t, "mim", got[22].Translation)
	assert.Equal(t, "mim", got[24].Translation)
}

func TestMotionBuildFailurePreservesBookOutputs(t *testing.T) {
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	old, err := os.Getwd()
	require.NoError(t, err)
	for _, failure := range []string{"data", "uncatalogued", "cache hash"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name string, data []byte) {
				t.Helper()
				path := filepath.Join(dir, name)
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				require.NoError(t, os.WriteFile(path, data, 0o644))
			}
			for _, name := range []string{"hebrew/motion_constructions.tsv", "portuguese/verb_senses.tsv", "portuguese/relations.tsv", "portuguese/nouns.tsv", "portuguese/articles.tsv"} {
				data, err := os.ReadFile(filepath.Join(root, "tables", name))
				require.NoError(t, err)
				write("tables/"+name, data)
			}
			book, ch := "EXO", "2"
			if failure == "cache hash" {
				book, ch = "RUT", "3"
				write("assets/macula-hebrew/lowfat/"+macula.HebrewRevision+"/08-Rut-003-lowfat.xml", []byte("corrupt"))
			}
			write("tables/booknames.tsv", []byte("code\thebrew\tacademic\tsimple\tphonetic\ttranslated\n"+book+"\t\t\t\t\tBook\n"))
			for _, language := range pipeline.Languages {
				write("tables/"+language+"/glossary.tsv", []byte("lemma\tclass\tstem\tfreq\toriginal\tacademic\ttranslated\n3381\tverb\tqal\t1\t\t\tcair\n1886a\tparticle\t\t1\t\t\to\n1637\tnoun\t\t1\t\t\teira\n"))
			}
			write("assets/macula-hebrew/macula-hebrew.tsv", []byte("xml:id\tref\ttext\tstrongnumberx\tstronglemma\tenglish\tmorph\tlang\n"+
				"v\t"+book+" "+ch+":3!8\tא\t3381\tא\tverb\tVqq2fs\tH\n"+
				"a\t"+book+" "+ch+":3!9\tה\t1886a\tה\tthe\tTd\tH\n"+
				"n\t"+book+" "+ch+":3!9\tג\t1637\tג\tnoun\tNcbsa\tH\n"))
			if failure == "data" {
				write("tables/portuguese/nouns.tsv", []byte("bad header\n"))
			}
			files := []string{"gen/intermediate/2-glossed/" + book + ".tsv", "gen/output/plaintext/" + book + ".txt", "gen/output/usfm/" + book + ".usfm", "gen/output/debug/" + book + ".md", "gen/output/site/index.html"}
			for _, name := range files {
				write(name, []byte("old sentinel"))
			}
			require.NoError(t, os.Chdir(dir))
			defer func() { require.NoError(t, os.Chdir(old)) }()
			err = build(&cobra.Command{})
			require.Error(t, err)
			if failure == "uncatalogued" {
				assert.Contains(t, err.Error(), "not catalogued")
			}
			if failure == "cache hash" {
				assert.Contains(t, err.Error(), "checksum mismatch")
			}
			for _, name := range files {
				data, err := os.ReadFile(name)
				require.NoError(t, err)
				assert.Equal(t, "old sentinel", string(data), name)
			}
			_, err = os.Stat("gen/intermediate/1-tokens/" + book + ".tsv")
			require.NoError(t, err)
		})
	}
}

func TestMotionReservesStableTargetsAgainstOtherWrites(t *testing.T) {
	c, negative := markerConjugator(t)
	tokens := descentTokens()
	plan, err := prepareMotion(tokens, "../../../tables", syntheticMotionLoader)
	require.NoError(t, err)
	baseline := requireGlossTokens(t, tokens, descentGlossary("descer", "para a", "eira", "e"), c, negative)
	for _, index := range []int{1, 2} {
		snapshot := slices.Clone(baseline)
		err := applyTranslationChanges(snapshot, []translationChange{{1, baseline[1].Translation}, {2, "para a"}, {index, baseline[index].Translation}})
		require.Error(t, err)
		assert.Equal(t, baseline, snapshot)
	}
	got, err := glossTokens(tokens, descentGlossary("descer", "para a", "eira", "e"), c, negative, motionTestTables(t), plan)
	require.NoError(t, err)
	assert.Equal(t, baseline, got)
}
