// Package wordnet suggests words of one language for English glosses, matching the meanings shared by two
// wordnets in the WN-LMF format.
package wordnet

import (
	"archive/tar"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ulikunitz/xz"
)

const maxSenses = 4

type word struct{ text, pos string }

// Lexicon holds the words of a wordnet and their meanings, the most frequent first.
type Lexicon struct {
	meanings map[word][]string
	words    map[string][]string
	forms    map[word]string
}

// the identifiers of both wordnets end with the number of the meaning in Princeton WordNet 3.0
var meaningID = regexp.MustCompile(`(\d{8})-([nvasr])$`)

// adjective satellites are adjectives
func normalize(pos string) string {
	if pos == "s" {
		return "a"
	}
	return pos
}

// ReadArchive reads the lexicon of a .tar.xz file.
func ReadArchive(r io.Reader) (Lexicon, error) {
	decompressed, err := xz.NewReader(r)
	if err != nil {
		return Lexicon{}, err
	}
	archive := tar.NewReader(decompressed)
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return Lexicon{}, errors.New("no lexicon in the archive")
		}
		if err != nil {
			return Lexicon{}, err
		}
		// archives made on macOS carry hidden metadata files with the same extension
		if name := path.Base(header.Name); strings.HasSuffix(name, ".xml") && !strings.HasPrefix(name, ".") {
			return Parse(archive)
		}
	}
}

func Parse(r io.Reader) (Lexicon, error) {
	type entry struct {
		Lemma struct {
			Text string `xml:"writtenForm,attr"`
			POS  string `xml:"partOfSpeech,attr"`
		} `xml:"Lemma"`
		Forms []struct {
			Text string `xml:"writtenForm,attr"`
		} `xml:"Form"`
		Senses []struct {
			Synset string `xml:"synset,attr"`
			Count  []int  `xml:"Count"`
		} `xml:"Sense"`
	}

	lexicon := Lexicon{map[word][]string{}, map[string][]string{}, map[word]string{}}
	counts := map[word]map[string]int{}
	decoder := xml.NewDecoder(r)
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return lexicon, err
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "LexicalEntry" {
			continue
		}
		var e entry
		if err := decoder.DecodeElement(&e, &start); err != nil {
			return lexicon, err
		}
		key := word{strings.ToLower(e.Lemma.Text), normalize(e.Lemma.POS)}
		for _, form := range e.Forms {
			lexicon.forms[word{strings.ToLower(form.Text), key.pos}] = key.text
		}
		for _, sense := range e.Senses {
			match := meaningID.FindStringSubmatch(sense.Synset)
			if match == nil {
				return lexicon, fmt.Errorf("invalid synset: %s", strconv.Quote(sense.Synset))
			}
			meaning := match[1] + "-" + normalize(match[2])
			if counts[key] == nil {
				counts[key] = map[string]int{}
			}
			if _, seen := counts[key][meaning]; !seen {
				lexicon.meanings[key] = append(lexicon.meanings[key], meaning)
				lexicon.words[meaning] = append(lexicon.words[meaning], e.Lemma.Text)
			}
			for _, n := range sense.Count {
				counts[key][meaning] += n
			}
		}
	}
	for key, meanings := range lexicon.meanings {
		slices.SortStableFunc(meanings, func(a, b string) int { return cmp.Compare(counts[key][b], counts[key][a]) })
	}
	return lexicon, nil
}

var ignored = map[string]bool{
	"a": true, "an": true, "the": true, "to": true, "of": true, "and": true, "or": true, "then": true, "so": true,
	"he": true, "she": true, "it": true, "they": true, "i": true, "you": true, "we": true,
	"his": true, "her": true, "its": true, "their": true, "my": true, "your": true, "our": true,
	"was": true, "were": true, "is": true, "are": true, "am": true, "be": true, "been": true,
	"will": true, "shall": true, "let": true, "has": true, "have": true, "had": true,
}

// baseForm finds the dictionary form of an inflected English word.
func (l Lexicon) baseForm(text, pos string) (string, bool) {
	if base, ok := l.forms[word{text, pos}]; ok {
		return base, true
	}
	suffixes := map[string][][2]string{
		"n": {{"s", ""}, {"es", ""}, {"ies", "y"}},
		"v": {{"s", ""}, {"es", ""}, {"ies", "y"}, {"ed", ""}, {"ed", "e"}, {"ied", "y"}, {"ing", ""}, {"ing", "e"}},
	}
	// an inflected form goes before a homonym: "ruled" is the past of "rule"
	for _, s := range suffixes[pos] {
		if stem, ok := strings.CutSuffix(text, s[0]); ok {
			if base := stem + s[1]; len(l.meanings[word{base, pos}]) > 0 {
				return base, true
			}
		}
	}
	_, ok := l.meanings[word{text, pos}]
	return text, ok
}

// gloss reduces a gloss such as "and.he.said" to a single dictionary word.
func (l Lexicon) gloss(text, pos string) (string, bool) {
	fields := strings.Fields(strings.ToLower(strings.ReplaceAll(text, ".", " ")))
	if len(fields) > 1 {
		if phrase := strings.Join(fields, " "); len(l.meanings[word{phrase, pos}]) > 0 {
			return phrase, true
		}
		fields = slices.DeleteFunc(fields, func(f string) bool { return ignored[f] })
	}
	if len(fields) != 1 {
		return "", false
	}
	return l.baseForm(fields[0], pos)
}

// Suggest returns the word of the target lexicon that best matches the glosses, the most important first, or
// nothing. The accept function filters out words that cannot be used.
func Suggest(english, target Lexicon, glosses []string, pos string, accept func(word, pos string) bool) string {
	scores := map[string]float64{}
	for i, text := range glosses {
		base, ok := english.gloss(text, pos)
		if !ok {
			continue
		}
		rank := 0
		for _, meaning := range english.meanings[word{base, pos}] {
			if rank++; rank > maxSenses {
				break
			}
			for _, candidate := range target.words[meaning] {
				if accept(candidate, pos) {
					scores[candidate] += 1 / float64((i+1)*rank*rank)
				}
			}
		}
	}
	if len(scores) == 0 {
		return ""
	}
	// among equals, a word with more meanings is usually a more common one
	return slices.MinFunc(slices.Sorted(maps.Keys(scores)), func(a, b string) int {
		return cmp.Or(
			cmp.Compare(scores[b], scores[a]),
			cmp.Compare(len(target.meanings[word{strings.ToLower(b), pos}]), len(target.meanings[word{strings.ToLower(a), pos}])),
		)
	})
}
