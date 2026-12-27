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
	Class       string
	Stem        string
	Freq        int
	Form        string
	Academic    string
	Simple      string
	Phonetic    string
	Translation string
}

var glossaryHeader = []string{"lemma", "class", "stem", "freq", "hebrew", "academic", "simple", "phonetic", "translated"}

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
			Form: r[4], Academic: r[5], Simple: r[6], Phonetic: r[7], Translation: r[8],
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

// UpdateGlossary adds new words and refreshes the computed columns, never discarding translations.
func UpdateGlossary(path string, tokens []Token, phonetic bible.ChunkTransliterator) error {
	existing, err := ReadGlossary(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	translations := translationsByKey(existing)

	entries := buildEntries(tokens, phonetic)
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

	rows := make([][]string, len(entries))
	for i, e := range entries {
		rows[i] = []string{
			e.Lemma, e.Class, e.Stem, strconv.Itoa(e.Freq),
			e.Form, e.Academic, e.Simple, e.Phonetic, e.Translation,
		}
	}
	return writeTSV(path, glossaryHeader, rows)
}

func translationsByKey(entries []GlossaryEntry) map[glossaryKey]string {
	translations := map[glossaryKey]string{}
	for _, e := range entries {
		if e.Translation != "" {
			translations[e.key()] = e.Translation
		}
	}
	return translations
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
	forms := map[glossaryKey]map[form]int{}
	for start, end := 0, 0; start < len(tokens); start = end {
		var word []string
		for end = start; end < len(tokens) && wordRef(tokens[end].Ref) == wordRef(tokens[start].Ref); end++ {
			word = append(word, tokens[end].Text)
		}
		for i, t := range tokens[start:end] {
			if t.KQ == Ketiv {
				continue
			}
			if forms[t.key()] == nil {
				forms[t.key()] = map[form]int{}
			}
			sound := phonetic.TransliterateChunk(word, i, i+1)
			forms[t.key()][form{stripCantillation(t.Text), sound, t.TranslitSimple, t.TranslitAcademic}]++
		}
	}

	var entries []GlossaryEntry
	for key, counts := range forms {
		var best form
		var total int
		for f, n := range counts {
			total += n
			if n > counts[best] || n == counts[best] && compare(f, best) < 0 {
				best = f
			}
		}
		entries = append(entries, GlossaryEntry{
			Lemma: key.lemma, Class: key.class, Stem: key.stem, Freq: total,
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
