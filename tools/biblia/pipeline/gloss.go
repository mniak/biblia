package pipeline

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type Glossed struct {
	Ref         string
	KQ          string
	Lemma       string
	Morph       string
	Text        string
	Translation string
}

var glossedHeader = []string{"ref", "kq", "lemma", "morph", "text", "translation"}

func Gloss(tokens []Token, glossary []GlossaryEntry) []Glossed {
	translations := map[string]string{}
	for _, e := range glossary {
		if e.Translation != "" {
			translations[e.Lemma] = e.Translation
		}
	}
	glossed := make([]Glossed, len(tokens))
	for i, t := range tokens {
		glossed[i] = Glossed{Ref: t.Ref, KQ: t.KQ, Lemma: t.Lemma, Morph: t.Morph, Text: t.Text, Translation: translations[t.Lemma]}
	}
	return glossed
}

func WriteGlossed(path string, glossed []Glossed) error {
	rows := make([][]string, len(glossed))
	for i, g := range glossed {
		rows[i] = []string{g.Ref, g.KQ, g.Lemma, g.Morph, g.Text, g.Translation}
	}
	return writeTSV(path, glossedHeader, rows)
}

func ReadGlossed(path string) ([]Glossed, error) {
	rows, err := readTSV(path, glossedHeader)
	if err != nil {
		return nil, err
	}
	glossed := make([]Glossed, len(rows))
	for i, r := range rows {
		glossed[i] = Glossed{r[0], r[1], r[2], r[3], r[4], r[5]}
	}
	return glossed, nil
}

func (g Glossed) properName() bool { return strings.HasPrefix(g.Morph, "Np") }

func capitalize(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
}
