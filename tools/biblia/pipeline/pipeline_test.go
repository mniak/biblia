package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/portuguese"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateGlossary_KeepsTranslations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	require.NoError(t, UpdateGlossary(path, []Token{{Lemma: "c", Text: "וְ"}, {Lemma: "1961", Text: "הָיָה"}}, undefined))
	require.NoError(t, os.WriteFile(path, []byte("lemma\tclass\tstem\tfreq\toriginal\tacademic\tenglish\tstrong\ttranslated\nc\tparticle\t\t1\t\t\t\t\te\n1961\tparticle\t\t1\t\t\t\t\tser\n"), 0o644))

	require.NoError(t, UpdateGlossary(path, []Token{{Lemma: "c"}, {Lemma: "c"}, {Lemma: "559"}}, undefined))

	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	assert.Equal(t, []GlossaryEntry{
		{Lemma: "c", Class: ClassParticle, Freq: 2, Translation: "e"},
		{Lemma: "559", Class: ClassParticle, Freq: 1},
		{Lemma: "1961", Class: ClassParticle, Freq: 0, Translation: "ser"},
	}, entries)
}

func TestUpdateGlossary_FrequencyThenHebrewAlphabeticalOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	require.NoError(t, UpdateGlossary(path, []Token{
		{Lemma: "1", Text: "בָּא"},
		{Lemma: "2", Text: "אָם"},
		{Lemma: "3", Text: "אֵמָה"},
		{Lemma: "4", Text: "אָב"},
		{Lemma: "5", Text: "תָּו"},
		{Lemma: "5", Text: "תָּו"},
	}, undefined))

	entries, err := ReadGlossary(path)

	require.NoError(t, err)
	var lemmas []string
	for _, e := range entries {
		lemmas = append(lemmas, e.Lemma)
	}
	assert.Equal(t, []string{"5", "4", "2", "3", "1"}, lemmas)
}

func assemble(t *testing.T, glossed []Glossed) (Book, Coverage) {
	book, coverage, err := Assemble(glossed, hebrew.SimpleTransliterator())
	require.NoError(t, err)
	return book, coverage
}

func TestGlossAndAssemble(t *testing.T) {
	tokens := []Token{
		{Ref: "RUT.1.1.1.1", Lemma: "c"},
		{Ref: "RUT.1.1.2.1", Lemma: "853"},
		{Ref: "RUT.1.1.3.1", Lemma: "7458", Text: "רָעָ֖ב"},
		{Ref: "RUT.1.2.2.1", Lemma: "c"},
	}
	glossary := []GlossaryEntry{{Lemma: "c", Class: ClassParticle, Translation: "e"}, {Lemma: "853", Class: ClassParticle, Translation: Omit}}

	book, coverage := assemble(t, Gloss(tokens, map[string][]GlossaryEntry{Hebrew: glossary}, conjugator(t)))

	assert.Equal(t, []Chapter{{Number: 1, Verses: []Verse{{1, "e raav", "e `raav`"}, {2, "e", "e"}}}}, book.Chapters)
	assert.Equal(t, Coverage{Translated: 3, Total: 4}, coverage)
}

func TestAssemble_Chapters(t *testing.T) {
	book, _ := assemble(t, []Glossed{
		{Ref: "RUT.1.1.1.1", Translation: "a"},
		{Ref: "RUT.2.1.1.1", Translation: "b"},
	})

	assert.Equal(t, []Chapter{
		{Number: 1, Verses: []Verse{{1, "a", "a"}}},
		{Number: 2, Verses: []Verse{{1, "b", "b"}}},
	}, book.Chapters)
}

func TestAssemble_UntranslatedSegmentsRebuildTheWord(t *testing.T) {
	book, _ := assemble(t, []Glossed{
		{Ref: "RUT.1.1.1.1", Text: "וַ"},
		{Ref: "RUT.1.1.1.2", Text: "יְהִ֗י"},
		{Ref: "RUT.1.1.2.1", Text: "בִּ", Translation: "em"},
		{Ref: "RUT.1.1.2.2", Text: "ימֵי֙"},
		{Ref: "RUT.1.1.3.1", Text: "\u05e9\u05c1\u05b0\u05e4\u05b9\u05a3\u05d8"},
	})

	assert.Equal(t, "vayhi em yeme shefot", book.Chapters[0].Verses[0].Text)
}

func TestFormats(t *testing.T) {
	book := Book{Code: "RUT", Name: "Rute", Chapters: []Chapter{{Number: 2, Verses: []Verse{{1, "a", "a"}, {2, "b", "`b`"}}}}}

	assert.Equal(t, "\\id RUT\n\\usfm 3.0\n\\h Rute\n\\mt1 Rute\n\\c 2\n\\p\n\\v 1 a\n\\v 2 b\n", USFM(book))
	assert.Equal(t, "Rute\n\nCapítulo 2\n\n1. a\n2. b\n", PlainText(book, "Capítulo"))
	assert.Equal(t, "# Rute\n\n## Capítulo 2\n\n1. a\n2. `b`\n", DebugMarkdown(book, "Capítulo"))
}

func TestUpdateGlossary_DuplicatedLemmasNeverLoseTranslations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	header := "lemma\tclass\tstem\tfreq\toriginal\tacademic\tenglish\tstrong\ttranslated\n"
	require.NoError(t, os.WriteFile(path, []byte(header+"c\tparticle\t\t1\t\t\t\t\te\nc\tparticle\t\t1\t\t\t\t\t\n9\tparticle\t\t1\t\t\t\t\tnove\n9\tparticle\t\t1\t\t\t\t\t\n"), 0o644))

	require.NoError(t, UpdateGlossary(path, []Token{{Lemma: "c"}}, undefined))

	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	assert.Equal(t, []GlossaryEntry{{Lemma: "c", Class: ClassParticle, Freq: 1, Translation: "e"}, {Lemma: "9", Class: ClassParticle, Translation: "nove"}}, entries)

	conflicting := []byte(header + "c\tparticle\t\t1\t\t\t\t\te\nc\tparticle\t\t1\t\t\t\t\tmas\n")
	require.NoError(t, os.WriteFile(path, conflicting, 0o644))
	assert.Error(t, UpdateGlossary(path, []Token{{Lemma: "c"}}, undefined))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, conflicting, data)
}

func TestUpdateGlossary_Columns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")

	require.NoError(t, UpdateGlossary(path, []Token{
		{Ref: "RUT.1.1.1.1", Lemma: "b", Text: "בִּ", TranslitAcademic: "bi"},
		{Ref: "RUT.1.1.1.2", Lemma: "3117", Text: "ימֵי֙", TranslitAcademic: "mê"},
	}, undefined))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "lemma\tclass\tstem\tfreq\toriginal\tacademic\tenglish\tstrong\ttranslated\n"+
		"b\tparticle\t\t1\tבִּ\tbi\t\t\t\n3117\tparticle\t\t1\tימֵי\tmê\t\t\t\n", string(data))
}

func TestAssemble_ProperNamesAreCapitalized(t *testing.T) {
	book, _, err := Assemble([]Glossed{
		{Ref: "RUT.1.1.1.1", Morph: "C", Text: "וְ"},
		{Ref: "RUT.1.1.1.2", Morph: "Np", Text: "נָעֳמִ֑י"},
		{Ref: "RUT.1.1.2.1", Morph: "Np", Text: "ר֑וּת"},
		{Ref: "RUT.1.1.3.1", Morph: "C", Text: "וְ", Translation: "e"},
		{Ref: "RUT.1.1.3.2", Morph: "Np", Text: "ר֑וּת"},
		{Ref: "RUT.1.1.4.1", Morph: "Np", Text: "נָעֳמִ֑י", Translation: "noemi"},
		{Ref: "RUT.1.1.5.1", Morph: "Ncfsa", Text: "שָׂדֶ֑ה"},
	}, portuguese.PhoneticTransliterator())

	require.NoError(t, err)
	assert.Equal(t, "ve-Noomí Ṙut e Ṙut Noemi sadê", book.Chapters[0].Verses[0].Text)
	assert.Equal(t, "`ve-Noomí` `Ṙut` e `Ṙut` Noemi `sadê`", book.Chapters[0].Verses[0].Debug)
}

func TestUpdateGlossary_OneRowPerClassAndStem(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	tokens := []Token{
		{Lemma: "7200", Lang: "H", Morph: "Vqp3ms"},
		{Lemma: "7200", Lang: "H", Morph: "Vqw3ms"},
		{Lemma: "7200", Lang: "H", Morph: "VNi3ms"},
		{Lemma: "2896 a", Lang: "H", Morph: "Aamsa"},
		{Lemma: "2896 a", Lang: "H", Morph: "Vqp3ms"},
		{Lemma: "5", Lang: "A", Morph: "Vqp3ms"},
		{Lemma: "7", Lang: "H", Morph: "Npm"},
		{Lemma: "8", Lang: "H", Morph: "Ncmsa"},
		{Lemma: "+Sp3ms", Lang: "H", Morph: "Sp3ms"},
	}

	require.NoError(t, UpdateGlossary(path, tokens, undefined))

	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	var keys []string
	for _, e := range entries {
		keys = append(keys, fmt.Sprintf("%s|%s|%s|%d", e.Lemma, e.Class, e.Stem, e.Freq))
	}
	assert.ElementsMatch(t, []string{
		"7200|verb|qal|2", "7200|verb|niphal|1", "2896 a|adjective||1", "2896 a|verb|qal|1", "5|verb||1",
		"7|name||1", "8|noun||1", "+Sp3ms|particle||1",
	}, keys)
}

func TestGloss_Verbs(t *testing.T) {
	tokens := []Token{
		{Lemma: "8104", Lang: "H", Morph: "Vqw3ms"},
		{Lemma: "8104", Lang: "H", Morph: "VNp3ms"},
		{Lemma: "1", Lang: "H", Morph: "Vqp3ms"},
		{Lemma: "2", Lang: "H", Morph: "Ncmsa"},
	}
	glossary := []GlossaryEntry{
		{Lemma: "8104", Class: ClassVerb, Stem: "qal", Translation: "guardar"},
		{Lemma: "1", Class: ClassVerb, Stem: "qal", Translation: "haja"},
		{Lemma: "2", Class: ClassNoun, Translation: "lar"},
	}

	var got []string
	for _, g := range Gloss(tokens, map[string][]GlossaryEntry{Hebrew: glossary}, conjugator(t)) {
		got = append(got, g.Translation)
	}

	assert.Equal(t, []string{"guardou", "foi guardado", "haja", "lar"}, got)
}

func conjugator(t *testing.T) Conjugator {
	exceptions, err := verbtable.ReadDir("../../../tables/verbs")
	require.NoError(t, err)
	c, err := portuguese.Conjugator(exceptions...)
	require.NoError(t, err)
	return c
}

func undefined(string, string) string { return "" }

func TestUpdateGlossary_Dictionaries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "glossary.tsv")
	var tokens []Token
	for _, english := range []string{"earth", "land", "land", "country", "ground", ""} {
		tokens = append(tokens, Token{Lemma: "776", LemmaHebrew: "אֶרֶץ", English: english})
	}
	tokens[2].Text = "אֶרֶץ"
	define := func(lemma, hebrew string) string { return "the " + lemma + " " + hebrew }

	require.NoError(t, UpdateGlossary(path, tokens, define))

	entries, err := ReadGlossary(path)
	require.NoError(t, err)
	assert.Equal(t, []GlossaryEntry{{
		Lemma: "776", Class: ClassParticle, Freq: 6, Form: "אֶרֶץ",
		English: "land; country; earth", Strong: "the 776 אֶרֶץ",
	}}, entries)
}
