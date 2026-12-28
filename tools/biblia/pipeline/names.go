package pipeline

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

const (
	atnah  = "\u0591"
	dagesh = '\u05bc'
)

type nameKey struct{ lemma, consonants string }

// names holds one spelling for each proper name, so that it is always transliterated the same way.
type names map[nameKey]string

func keyOfName(t Token) nameKey { return nameKey{t.Lemma, alphabeticalKey(t.Text)} }

// nameForms chooses the most common spelling of each name, preferring the ones with a dagesh in the first letter,
// which is how the name is said at the start of a phrase.
func nameForms(tokens []Token) names {
	type spelling struct {
		count int
		text  string
	}
	spellings := map[nameKey]map[string]*spelling{}
	for _, t := range tokens {
		if !strings.HasPrefix(t.Morph, "Np") {
			continue
		}
		key := keyOfName(t)
		if spellings[key] == nil {
			spellings[key] = map[string]*spelling{}
		}
		plain := stripCantillation(t.Text)
		s := spellings[key][plain]
		if s == nil {
			s = &spelling{}
			spellings[key][plain] = s
		}
		s.count++
		if s.text == "" || strings.Contains(s.text, atnah) {
			s.text = t.Text
		}
	}
	chosen := names{}
	for key, byPlain := range spellings {
		best := slices.MaxFunc(slices.Sorted(maps.Keys(byPlain)), func(a, b string) int {
			return cmp.Or(cmp.Compare(initialDagesh(a), initialDagesh(b)), cmp.Compare(byPlain[a].count, byPlain[b].count))
		})
		chosen[key] = strings.ReplaceAll(byPlain[best].text, atnah, "")
	}
	return chosen
}

func initialDagesh(s string) int {
	runes := []rune(s)
	for _, r := range runes[min(1, len(runes)):] {
		if r >= 'א' && r <= 'ת' {
			break
		}
		if r == dagesh {
			return 1
		}
	}
	return 0
}

// text is how the token is written.
func (n names) text(t Token) string {
	if form, ok := n[keyOfName(t)]; ok && strings.HasPrefix(t.Morph, "Np") {
		return form
	}
	return t.Text
}
