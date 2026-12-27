package pipeline

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type GlossaryEntry struct {
	Lemma       string
	Form        string
	Translit    string
	Freq        int
	Translation string
}

var glossaryHeader = []string{"lemma", "form", "translit", "freq", "translation"}

func ReadGlossary(path string) ([]GlossaryEntry, error) {
	rows, err := readTSV(path, glossaryHeader)
	if err != nil {
		return nil, err
	}
	entries := make([]GlossaryEntry, len(rows))
	filled := map[string]string{}
	for i, r := range rows {
		if lemma, translation := r[0], r[4]; translation != "" {
			if previous := filled[lemma]; previous != "" && previous != translation {
				return nil, fmt.Errorf("%s: lemma %q has two translations: %q and %q", path, lemma, previous, translation)
			}
			filled[lemma] = translation
		}
		freq, err := strconv.Atoi(r[3])
		if err != nil {
			return nil, err
		}
		entries[i] = GlossaryEntry{r[0], r[1], r[2], freq, r[4]}
	}
	return entries, nil
}

// UpdateGlossary adds new lemmas and refreshes the computed columns, never discarding translations.
func UpdateGlossary(path string, tokens []Token) error {
	existing, err := ReadGlossary(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	translations := map[string]string{}
	for _, e := range existing {
		if e.Translation != "" {
			translations[e.Lemma] = e.Translation
		}
	}

	entries := buildEntries(tokens)
	for i := range entries {
		entries[i].Translation = translations[entries[i].Lemma]
		delete(translations, entries[i].Lemma)
	}
	for _, e := range existing {
		if translation, ok := translations[e.Lemma]; ok {
			e.Freq, e.Translation = 0, translation
			entries = append(entries, e)
			delete(translations, e.Lemma)
		}
	}

	slices.SortFunc(entries, func(a, b GlossaryEntry) int {
		return cmp.Or(
			cmp.Compare(b.Freq, a.Freq),
			cmp.Compare(alphabeticalKey(a.Form), alphabeticalKey(b.Form)),
			cmp.Compare(a.Form, b.Form),
			cmp.Compare(a.Lemma, b.Lemma),
		)
	})

	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{e.Lemma, e.Form, e.Translit, strconv.Itoa(e.Freq), e.Translation}
	}
	return writeTSV(path, glossaryHeader, rows)
}

func buildEntries(tokens []Token) []GlossaryEntry {
	type form struct{ text, translit string }
	forms := map[string]map[form]int{}
	for _, t := range tokens {
		if t.KQ == Ketiv {
			continue
		}
		if forms[t.Lemma] == nil {
			forms[t.Lemma] = map[form]int{}
		}
		forms[t.Lemma][form{stripCantillation(t.Text), t.TranslitSimple}]++
	}

	var entries []GlossaryEntry
	for lemma, counts := range forms {
		var best form
		var total int
		for f, n := range counts {
			total += n
			if n > counts[best] || n == counts[best] && cmp.Or(cmp.Compare(f.text, best.text), cmp.Compare(f.translit, best.translit)) < 0 {
				best = f
			}
		}
		entries = append(entries, GlossaryEntry{Lemma: lemma, Form: best.text, Translit: best.translit, Freq: total})
	}
	return entries
}

var finalLetters = strings.NewReplacer("ך", "כ", "ם", "מ", "ן", "נ", "ף", "פ", "ץ", "צ")

// alphabeticalKey keeps only the consonants, so that vowels do not affect the Hebrew alphabetical order.
func alphabeticalKey(s string) string {
	return finalLetters.Replace(strings.Map(func(r rune) rune {
		if r >= 'א' && r <= 'ת' {
			return r
		}
		return -1
	}, s))
}

func stripCantillation(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '\u0591' && r <= '\u05af' || r == '\u05bd' || unicode.Is(unicode.Cf, r) || r == '\u034f' {
			return -1
		}
		return r
	}, s)
}
