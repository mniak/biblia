package pipeline

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/bible"
)

// Conjugator inflects a verb of the translation as asked by the morphology of the original one.
type Conjugator interface {
	Conjugate(base, morph string) (string, bool)
	Passive(base, morph string) (string, bool)
	Relative(base, morph string) (string, bool)
}

var passiveStems = map[string]bool{"niphal": true, "pual": true, "hophal": true}

type Glossed = bible.Segment

var glossedHeader = []string{"ref", "lemma", "morph", "text", "translation", "pause"}

// Gloss translates each token with the glossary of its language.
func Gloss(tokens []Token, glossaries map[string][]GlossaryEntry, conjugator Conjugator) []Glossed {
	return GlossWithConjugator(tokens, glossaries, func(int, Glossed) Conjugator { return conjugator })
}

func GlossWithConjugator(tokens []Token, glossaries map[string][]GlossaryEntry, selectConjugator func(index int, previous Glossed) Conjugator) []Glossed {
	glossed, _ := GlossWithBaseSelection(tokens, glossaries, selectConjugator, func(bases []string) ([]string, error) { return bases, nil })
	return glossed
}

func GlossWithBaseSelection(tokens []Token, glossaries map[string][]GlossaryEntry, selectConjugator func(int, Glossed) Conjugator,
	selectBases func([]string) ([]string, error)) ([]Glossed, error) {
	byLanguage := map[string]map[glossaryKey]string{}
	for language, glossary := range glossaries {
		byLanguage[language] = translationsByKey(glossary)
	}
	names := nameForms(tokens)
	bases := make([]string, len(tokens))
	for i, t := range tokens {
		bases[i] = byLanguage[t.Language()][t.key()]
	}
	selected, err := selectBases(slices.Clone(bases))
	if err != nil {
		return nil, err
	}
	if len(selected) != len(tokens) {
		return nil, fmt.Errorf("base selection returned %d entries for %d tokens", len(selected), len(tokens))
	}
	glossed := make([]Glossed, len(tokens))
	for i, t := range tokens {
		var previous Glossed
		if i > 0 {
			previous = glossed[i-1]
		}
		conjugator := selectConjugator(i, previous)
		key := t.key()
		translations := byLanguage[t.Language()]
		translation := selected[i]
		if translation == "" && passiveStems[key.stem] {
			// a passive left blank is built from the qal of the same verb
			if qal := translations[glossaryKey{t.Lemma, ClassVerb, "qal"}]; qal != "" && qal != Omit {
				translation, _ = conjugator.Passive(qal, t.Morph)
			}
		} else if key.class == ClassVerb && translation != "" && translation != Omit {
			// what is not an infinitive is written as it was filled
			conjugate := conjugator.Conjugate
			if i > 0 && tokens[i-1].Morph == "Td" {
				if relative, ok := conjugator.Relative(translation, t.Morph); ok {
					conjugate = func(string, string) (string, bool) { return relative, true }
				}
			}
			if conjugated, ok := conjugate(translation, t.Morph); ok {
				translation = conjugated
			}
		}
		glossed[i] = Glossed{Ref: t.Ref, Lemma: t.Lemma, Morph: t.Morph, Text: names.text(t), Translation: translation, Pause: strings.Contains(t.Text, atnah)}
	}
	return glossed, nil
}

func WriteGlossed(path string, glossed []Glossed) error {
	rows := make([][]string, len(glossed))
	for i, g := range glossed {
		rows[i] = []string{g.Ref, g.Lemma, g.Morph, g.Text, g.Translation, strconv.FormatBool(g.Pause)}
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
		glossed[i] = Glossed{
			Ref: r[0], Lemma: r[1], Morph: r[2], Text: r[3], Translation: r[4], Pause: r[5] == "true",
		}
	}
	return glossed, nil
}

func properName(g Glossed) bool { return strings.HasPrefix(g.Morph, "Np") }

func capitalize(s string) string {
	first, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(unicode.ToUpper(first)) + s[size:]
}
