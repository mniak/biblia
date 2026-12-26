package pipeline

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/mniak/biblia/tools/biblia/hebrew"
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

// Assemble builds the verses, writing the simple transliteration wherever a translation is missing.
func Assemble(glossed []Glossed) (Book, Coverage, error) {
	var book Book
	var coverage Coverage
	var word, untranslated string
	var words []string

	transliterator := hebrew.SimpleTransliterator()
	flushUntranslated := func() {
		if untranslated != "" {
			words = append(words, cmp.Or(transliterator.TransliterateWord(untranslated), untranslated))
			untranslated = ""
		}
	}
	flushVerse := func() {
		flushUntranslated()
		if len(book.Chapters) > 0 {
			verses := book.Chapters[len(book.Chapters)-1].Verses
			verses[len(verses)-1].Text = strings.Join(words, " ")
		}
		words = nil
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
		if g.KQ == Ketiv {
			continue
		}
		if w := strings.Join(parts[:4], "."); w != word {
			flushUntranslated()
			word = w
		}

		coverage.Total++
		if g.Translation == "" {
			// consecutive untranslated segments are transliterated as a single word
			untranslated += stripCantillation(g.Text)
			continue
		}
		flushUntranslated()
		if g.Translation != Omit {
			words = append(words, g.Translation)
		}
		coverage.Translated++
	}
	flushVerse()
	book.Name = book.Code
	return book, coverage, nil
}

func WriteText(path, text string) error {
	return writeFile(path, text)
}
