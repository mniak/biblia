// Package macula reads the word table of the MACULA Hebrew Linguistic Datasets.
package macula

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
)

// Books are the Old Testament books of the table.
var Books = []bible.BookCode{
	"GEN", "EXO", "LEV", "NUM", "DEU", "JOS", "JDG", "RUT", "1SA", "2SA", "1KI", "2KI", "1CH", "2CH", "EZR",
	"NEH", "EST", "JOB", "PSA", "PRO", "ECC", "SNG", "ISA", "JER", "LAM", "EZK", "DAN", "HOS", "JOL", "AMO",
	"OBA", "JON", "MIC", "NAM", "HAB", "ZEP", "HAG", "ZEC", "MAL",
}

// Only these columns are read. The word senses of the table derive from a dictionary under a share-alike
// license, so they are deliberately left out.
var columns = []string{"xml:id", "ref", "text", "strongnumberx", "stronglemma", "english", "morph", "lang"}

// Parse returns the morphemes of a book.
func Parse(r io.Reader, book bible.BookCode) ([]pipeline.Token, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	if !scanner.Scan() {
		return nil, fmt.Errorf("empty table: %w", scanner.Err())
	}
	position := map[string]int{}
	for i, name := range strings.Split(scanner.Text(), "\t") {
		position[name] = i
	}
	for _, name := range columns {
		if _, ok := position[name]; !ok {
			return nil, fmt.Errorf("missing column %q", name)
		}
	}

	var tokens []pipeline.Token
	var word []pipeline.Token
	var current string
	flush := func() {
		texts := make([]string, len(word))
		for i, t := range word {
			texts[i] = t.Text
		}
		for i := range word {
			word[i].TranslitSimple = hebrew.SimpleTransliterator().TransliterateChunk(texts, i, i+1)
			word[i].TranslitAcademic = hebrew.AcademicTransliterator().TransliterateChunk(texts, i, i+1)
		}
		tokens = append(tokens, word...)
		word = nil
	}

	prefix := "\t" + string(book) + " "
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, prefix) {
			continue
		}
		fields := strings.Split(line, "\t")
		field := func(name string) string {
			if i := position[name]; i < len(fields) {
				return strings.TrimSpace(fields[i])
			}
			return ""
		}

		// a reference looks like "RUT 1:1!2"
		ref, ok := strings.CutPrefix(field("ref"), string(book)+" ")
		if !ok {
			continue
		}
		chapter, rest, ok1 := strings.Cut(ref, ":")
		verse, number, ok2 := strings.Cut(rest, "!")
		if !ok1 || !ok2 {
			return nil, fmt.Errorf("invalid ref: %q", field("ref"))
		}
		if field("morph") == "" || field("strongnumberx") == "" {
			return nil, fmt.Errorf("%s: missing morphology or number", field("ref"))
		}

		wordRef := fmt.Sprintf("%s.%s.%s.%s", book, chapter, verse, number)
		if wordRef != current {
			flush()
			current = wordRef
		}
		word = append(word, pipeline.Token{
			Ref:         fmt.Sprintf("%s.%d", wordRef, len(word)+1),
			WordID:      field("xml:id"),
			Lang:        field("lang"),
			Text:        field("text"),
			Lemma:       strings.TrimLeft(field("strongnumberx"), "0"),
			LemmaHebrew: field("stronglemma"),
			Morph:       field("morph"),
			English:     field("english"),
		})
	}
	flush()
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("book not found: %s", book)
	}
	return tokens, nil
}
