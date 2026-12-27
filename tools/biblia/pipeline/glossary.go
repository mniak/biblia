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

	"github.com/mniak/biblia/tools/biblia/bible"
)

type GlossaryEntry struct {
	Lemma       string
	Freq        int
	Form        string
	Academic    string
	Simple      string
	Phonetic    string
	Translation string
}

var glossaryHeader = []string{"lemma", "freq", "hebrew", "academic", "simple", "phonetic", "translated"}

func ReadGlossary(path string) ([]GlossaryEntry, error) {
	rows, err := readTSV(path, glossaryHeader)
	if err != nil {
		return nil, err
	}
	entries := make([]GlossaryEntry, len(rows))
	filled := map[string]string{}
	for i, r := range rows {
		if lemma, translation := r[0], r[6]; translation != "" {
			if previous := filled[lemma]; previous != "" && previous != translation {
				return nil, fmt.Errorf("%s: lemma %q has two translations: %q and %q", path, lemma, previous, translation)
			}
			filled[lemma] = translation
		}
		freq, err := strconv.Atoi(r[1])
		if err != nil {
			return nil, err
		}
		entries[i] = GlossaryEntry{Lemma: r[0], Freq: freq, Form: r[2], Academic: r[3], Simple: r[4], Phonetic: r[5], Translation: r[6]}
	}
	return entries, nil
}

// UpdateGlossary adds new lemmas and refreshes the computed columns, never discarding translations.
func UpdateGlossary(path string, tokens []Token, phonetic bible.ChunkTransliterator) error {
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

	entries := buildEntries(tokens, phonetic)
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
		rows[i] = []string{e.Lemma, strconv.Itoa(e.Freq), e.Form, e.Academic, e.Simple, e.Phonetic, e.Translation}
	}
	return writeTSV(path, glossaryHeader, rows)
}

func buildEntries(tokens []Token, phonetic bible.ChunkTransliterator) []GlossaryEntry {
	type form struct{ text, phonetic, simple, academic string }
	compare := func(a, b form) int {
		return cmp.Or(
			cmp.Compare(a.text, b.text),
			cmp.Compare(a.phonetic, b.phonetic),
			cmp.Compare(a.simple, b.simple),
			cmp.Compare(a.academic, b.academic),
		)
	}
	forms := map[string]map[form]int{}
	for start, end := 0, 0; start < len(tokens); start = end {
		var word []string
		for end = start; end < len(tokens) && wordRef(tokens[end].Ref) == wordRef(tokens[start].Ref); end++ {
			word = append(word, tokens[end].Text)
		}
		for i, t := range tokens[start:end] {
			if t.KQ == Ketiv {
				continue
			}
			if forms[t.Lemma] == nil {
				forms[t.Lemma] = map[form]int{}
			}
			sound := phonetic.TransliterateChunk(word, i, i+1)
			forms[t.Lemma][form{stripCantillation(t.Text), sound, t.TranslitSimple, t.TranslitAcademic}]++
		}
	}

	var entries []GlossaryEntry
	for lemma, counts := range forms {
		var best form
		var total int
		for f, n := range counts {
			total += n
			if n > counts[best] || n == counts[best] && compare(f, best) < 0 {
				best = f
			}
		}
		entries = append(entries, GlossaryEntry{
			Lemma: lemma, Freq: total,
			Form: best.text, Phonetic: best.phonetic, Simple: best.simple, Academic: best.academic,
		})
	}
	return entries
}

// wordRef drops the segment number from a token reference.
func wordRef(ref string) string {
	return ref[:max(strings.LastIndex(ref, "."), 0)]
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
