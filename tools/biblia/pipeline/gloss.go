package pipeline

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Conjugator inflects a verb of the translation as asked by the morphology of the original one.
type Conjugator interface {
	Conjugate(base, morph string) (string, bool)
	Passive(base, morph string) (string, bool)
}

var passiveStems = map[string]bool{"niphal": true, "pual": true, "hophal": true}

type Glossed struct {
	Ref         string
	KQ          string
	Lemma       string
	Morph       string
	Text        string
	Translation string
}

var glossedHeader = []string{"ref", "kq", "lemma", "morph", "text", "translation"}

func Gloss(tokens []Token, glossary []GlossaryEntry, conjugator Conjugator) []Glossed {
	translations := translationsByKey(glossary)
	glossed := make([]Glossed, len(tokens))
	for i, t := range tokens {
		key := t.key()
		translation := translations[key]
		if translation == "" && passiveStems[key.stem] {
			// a passive left blank is built from the qal of the same verb
			if qal := translations[glossaryKey{t.Lemma, ClassVerb, "qal"}]; qal != "" && qal != Omit {
				translation, _ = conjugator.Passive(qal, t.Morph)
			}
		} else if key.class == ClassVerb && translation != "" && translation != Omit {
			// what is not an infinitive is written as it was filled
			if conjugated, ok := conjugator.Conjugate(translation, t.Morph); ok {
				translation = conjugated
			}
		}
		glossed[i] = Glossed{Ref: t.Ref, KQ: t.KQ, Lemma: t.Lemma, Morph: t.Morph, Text: t.Text, Translation: translation}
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
