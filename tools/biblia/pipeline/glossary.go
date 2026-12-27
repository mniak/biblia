package pipeline

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type GlossaryEntry struct {
	Lemma    string
	Class    string
	Stem     string
	Freq     int
	Form     string
	Academic string
	// English lists the most common glosses of the word, and Strong its dictionary definition.
	English     string
	Strong      string
	Translation string
}

var glossaryHeader = []string{"lemma", "class", "stem", "freq", "original", "academic", "english", "strong", "translated"}

func ReadGlossary(path string) ([]GlossaryEntry, error) {
	rows, err := readTSV(path, glossaryHeader)
	if err != nil {
		return nil, err
	}
	entries := make([]GlossaryEntry, len(rows))
	filled := map[glossaryKey]string{}
	for i, r := range rows {
		freq, err := strconv.Atoi(r[3])
		if err != nil {
			return nil, err
		}
		e := GlossaryEntry{
			Lemma: r[0], Class: r[1], Stem: r[2], Freq: freq,
			Form: r[4], Academic: r[5], English: r[6], Strong: r[7], Translation: r[8],
		}
		if e.Translation != "" {
			if previous := filled[e.key()]; previous != "" && previous != e.Translation {
				return nil, fmt.Errorf("%s: %q has two translations: %q and %q",
					path, strings.TrimSpace(e.Lemma+" "+e.Class+" "+e.Stem), previous, e.Translation)
			}
			filled[e.key()] = e.Translation
		}
		entries[i] = e
	}
	return entries, nil
}

// Definer returns the dictionary definition of a lemma, or nothing.
type Definer func(lemma, hebrew string) string

// UpdateGlossary adds new words and refreshes the computed columns, never discarding translations.
func UpdateGlossary(path string, tokens []Token, define Definer) error {
	existing, err := ReadGlossary(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	translations := translationsByKey(existing)

	entries := buildEntries(tokens, define)
	for i := range entries {
		entries[i].Translation = translations[entries[i].key()]
		delete(translations, entries[i].key())
	}
	for _, e := range existing {
		if translation, ok := translations[e.key()]; ok {
			e.Freq, e.Translation = 0, translation
			entries = append(entries, e)
			delete(translations, e.key())
		}
	}

	slices.SortFunc(entries, func(a, b GlossaryEntry) int {
		return cmp.Or(
			cmp.Compare(b.Freq, a.Freq),
			cmp.Compare(alphabeticalKey(a.Form), alphabeticalKey(b.Form)),
			cmp.Compare(a.Form, b.Form),
			cmp.Compare(a.Lemma, b.Lemma),
			cmp.Compare(a.Class, b.Class),
			cmp.Compare(a.Stem, b.Stem),
		)
	})

	return writeGlossary(path, entries)
}

func writeGlossary(path string, entries []GlossaryEntry) error {
	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{
			e.Lemma, e.Class, e.Stem, strconv.Itoa(e.Freq),
			e.Form, e.Academic, e.English, e.Strong, e.Translation,
		}
	}
	return writeTSV(path, glossaryHeader, rows)
}

// FillGlossary writes a suggestion in the translations that are blank, leaving the filled ones untouched. It
// returns the rows that it filled.
func FillGlossary(path string, suggest func(GlossaryEntry) string) ([]GlossaryEntry, error) {
	entries, err := ReadGlossary(path)
	if err != nil {
		return nil, err
	}
	var filled []GlossaryEntry
	for i := range entries {
		if entries[i].Translation != "" {
			continue
		}
		if entries[i].Translation = suggest(entries[i]); entries[i].Translation != "" {
			filled = append(filled, entries[i])
		}
	}
	if len(filled) == 0 {
		return nil, nil
	}
	return filled, writeGlossary(path, entries)
}

// Passive reports whether a blank translation of the stem is already built from the qal.
func Passive(stem string) bool { return passiveStems[stem] }

func translationsByKey(entries []GlossaryEntry) map[glossaryKey]string {
	translations := map[glossaryKey]string{}
	for _, e := range entries {
		if e.Translation != "" {
			translations[e.key()] = e.Translation
		}
	}
	return translations
}

func buildEntries(tokens []Token, define Definer) []GlossaryEntry {
	type form struct{ text, academic string }
	forms := map[glossaryKey]map[form]int{}
	english := map[glossaryKey]map[string]int{}
	lemmas := map[glossaryKey]string{}
	for _, t := range tokens {
		lemmas[t.key()] = t.LemmaHebrew
		if english[t.key()] == nil {
			english[t.key()] = map[string]int{}
		}
		if t.English != "" {
			english[t.key()][t.English]++
		}
		if forms[t.key()] == nil {
			forms[t.key()] = map[form]int{}
		}
		forms[t.key()][form{stripCantillation(t.Text), t.TranslitAcademic}]++
	}

	var entries []GlossaryEntry
	for key, counts := range forms {
		var best form
		var total int
		for f, n := range counts {
			total += n
			if total == n || preferred(f.text, f.academic, n, best.text, best.academic, counts[best]) {
				best = f
			}
		}
		entries = append(entries, GlossaryEntry{
			Lemma: key.lemma, Class: key.class, Stem: key.stem, Freq: total,
			Form: best.text, Academic: best.academic,
			English: mostCommon(english[key], 3), Strong: define(key.lemma, lemmas[key]),
		})
	}
	return entries
}

// preferred reports whether a form is a better example than the best one so far. An elided article has no
// letters, so any written form is better than it.
func preferred(text, academic string, n int, bestText, bestAcademic string, bestN int) bool {
	if (text == "") != (bestText == "") {
		return text != ""
	}
	return cmp.Or(cmp.Compare(bestN, n), cmp.Compare(text, bestText), cmp.Compare(academic, bestAcademic)) < 0
}

func mostCommon(counts map[string]int, limit int) string {
	words := slices.Sorted(maps.Keys(counts))
	slices.SortStableFunc(words, func(a, b string) int { return cmp.Compare(counts[b], counts[a]) })
	return strings.Join(words[:min(limit, len(words))], "; ")
}

var finalLetters = strings.NewReplacer("ך", "כ", "ם", "מ", "ן", "נ", "ף", "פ", "ץ", "צ")

// alphabeticalKey keeps only the letters that define the order: the Hebrew consonants and the Greek letters,
// without accents.
func alphabeticalKey(s string) string {
	return finalLetters.Replace(strings.Map(func(r rune) rune {
		if r == 'ς' {
			return 'σ'
		}
		if r >= 'א' && r <= 'ת' || r >= 'α' && r <= 'ω' {
			return r
		}
		return -1
	}, strings.ToLower(norm.NFD.String(s))))
}

func stripCantillation(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '\u0591' && r <= '\u05af' || r == '\u05bd' || unicode.Is(unicode.Cf, r) || r == '\u034f' {
			return -1
		}
		return r
	}, s)
}
