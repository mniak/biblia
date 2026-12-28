package pipeline

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/mniak/biblia/tools/biblia/bible"
)

const Omit = "-"

type Book struct {
	Code     string
	Name     string
	Chapters []Chapter
}

type Chapter struct {
	Number int
	Verses []Verse
}

type Verse struct {
	Number int
	Text   string
	// Debug is the text as Markdown, with the transliterated words as code.
	Debug string
}

type Coverage struct {
	Translated int
	Total      int
}

func (c Coverage) Percent() float64 {
	if c.Total == 0 {
		return 0
	}
	return 100 * float64(c.Translated) / float64(c.Total)
}

// Assemble builds the verses, writing the transliteration wherever a translation is missing.
func Assemble(glossed []Glossed, transliterator bible.ChunkTransliterator) (Book, Coverage, error) {
	var book Book
	var coverage Coverage
	var word string
	var segments []Glossed
	var words, debug []string
	addWord := func(plain, marked string) {
		words = append(words, plain)
		debug = append(debug, marked)
	}

	flushWord := func() {
		texts := make([]string, len(segments))
		for i, g := range segments {
			texts[i] = g.Text
		}
		start := 0
		// consecutive untranslated segments are transliterated as a single word
		transliterate := func(end int) {
			if start >= end {
				return
			}
			// untranslated prefixes are hyphenated to a proper name, which starts with a capital
			name := start
			for name < end && !properName(segments[name]) {
				name++
			}
			var parts []string
			if s := transliterator.TransliterateChunk(texts, start, name); name > start && s != "" {
				parts = append(parts, s)
			}
			if name < end {
				if s := transliterator.TransliterateChunk(texts, name, end); s != "" {
					parts = append(parts, capitalize(s))
				}
			}
			if len(parts) > 0 {
				joined := strings.Join(parts, "-")
				addWord(joined, "`"+joined+"`")
			}
		}
		for i, g := range segments {
			if g.Translation == "" {
				continue
			}
			transliterate(i)
			start = i + 1
			if g.Translation != Omit {
				translation := g.Translation
				if properName(g) {
					translation = capitalize(translation)
				}
				addWord(translation, translation)
			}
			coverage.Translated++
		}
		transliterate(len(segments))
		coverage.Total += len(segments)
		if len(words) > 0 && slices.ContainsFunc(segments, func(g Glossed) bool { return g.Pause }) {
			words[len(words)-1] += ";"
			debug[len(debug)-1] += ";"
		}
		segments = nil
	}
	hebrew := false
	flushVerse := func() {
		flushWord()
		if hebrew && len(words) > 0 {
			last := len(words) - 1
			words[last] = strings.TrimSuffix(words[last], ";") + "."
			debug[last] = strings.TrimSuffix(debug[last], ";") + "."
		}
		if len(words) > 0 {
			words[0] = capitalize(words[0])
			if rest, ok := strings.CutPrefix(debug[0], "`"); ok {
				debug[0] = "`" + capitalize(rest)
			} else {
				debug[0] = capitalize(debug[0])
			}
		}
		hebrew = false
		if len(book.Chapters) > 0 {
			verses := book.Chapters[len(book.Chapters)-1].Verses
			verses[len(verses)-1].Text = strings.Join(words, " ")
			verses[len(verses)-1].Debug = strings.Join(debug, " ")
		}
		words, debug = nil, nil
	}

	for _, g := range glossed {
		parts := strings.Split(g.Ref, ".")
		if len(parts) != 5 {
			return book, coverage, fmt.Errorf("invalid ref: %q", g.Ref)
		}
		chapter, err := strconv.Atoi(parts[1])
		if err != nil {
			return book, coverage, fmt.Errorf("invalid ref: %q", g.Ref)
		}
		verse, err := strconv.Atoi(parts[2])
		if err != nil {
			return book, coverage, fmt.Errorf("invalid ref: %q", g.Ref)
		}

		n := len(book.Chapters)
		newChapter := n == 0 || book.Chapters[n-1].Number != chapter
		if newChapter || book.Chapters[n-1].Verses[len(book.Chapters[n-1].Verses)-1].Number != verse {
			flushVerse()
			if newChapter {
				book.Code = parts[0]
				book.Chapters = append(book.Chapters, Chapter{Number: chapter})
				n++
			}
			book.Chapters[n-1].Verses = append(book.Chapters[n-1].Verses, Verse{Number: verse})
		}
		if w := strings.Join(parts[:4], "."); w != word {
			flushWord()
			word = w
		}
		segments = append(segments, g)
		hebrew = hebrew || strings.ContainsFunc(g.Text, func(r rune) bool { return unicode.Is(unicode.Hebrew, r) })
	}
	flushVerse()
	book.Name = book.Code
	return book, coverage, nil
}

func WriteText(path, text string) error {
	return writeFile(path, text)
}
