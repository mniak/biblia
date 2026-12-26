package pipeline

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/mniak/biblia/tools/biblia/hebrew"
)

const Omit = "-"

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

// Render produces USFM, writing the simple transliteration wherever a translation is missing.
func Render(translation string, glossed []Glossed) (string, Coverage, error) {
	var b strings.Builder
	var coverage Coverage
	var verse, chapter, word string
	var words []string
	var untranslated string

	transliterator := hebrew.SimpleTransliterator()

	flushUntranslated := func() {
		if untranslated != "" {
			words = append(words, cmp.Or(transliterator.TransliterateWord(untranslated), untranslated))
			untranslated = ""
		}
	}

	flush := func() {
		flushUntranslated()
		if verse != "" {
			fmt.Fprintf(&b, "\\v %s %s\n", verse, strings.Join(words, " "))
		}
		words = nil
	}

	for _, g := range glossed {
		parts := strings.Split(g.Ref, ".")
		if len(parts) != 5 {
			return "", coverage, fmt.Errorf("invalid ref: %q", g.Ref)
		}
		if parts[1] != chapter || parts[2] != verse {
			flush()
			if chapter == "" {
				fmt.Fprintf(&b, "\\id %s %s\n\\usfm 3.0\n", parts[0], translation)
			}
			if parts[1] != chapter {
				fmt.Fprintf(&b, "\\c %s\n\\p\n", parts[1])
			}
			chapter, verse = parts[1], parts[2]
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
	flush()
	return b.String(), coverage, nil
}

func WriteText(path, text string) error {
	return writeFile(path, text)
}
