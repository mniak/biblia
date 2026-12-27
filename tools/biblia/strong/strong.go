// Package strong reads Strong's Hebrew dictionary, of 1894, as digitized by Open Scriptures.
package strong

import (
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
)

type Entry struct {
	Hebrew     string
	Definition string
}

// Dictionary is indexed by Strong's number.
type Dictionary map[int]Entry

func Parse(r io.Reader) (Dictionary, error) {
	decoder := xml.NewDecoder(r)
	dictionary := Dictionary{}
	var number int
	var entry Entry
	var usage string
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return dictionary, nil
		}
		if err != nil {
			return nil, err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			switch el.Name.Local {
			case "entry":
				number, entry, usage = 0, Entry{}, ""
				for _, a := range el.Attr {
					if a.Name.Local == "id" {
						number, _ = strconv.Atoi(strings.TrimPrefix(a.Value, "H"))
					}
				}
			case "w":
				// the first one is the headword; the others are references to related entries
				if entry.Hebrew == "" {
					if entry.Hebrew, err = text(decoder); err != nil {
						return nil, err
					}
				}
			case "meaning":
				if entry.Definition, err = text(decoder); err != nil {
					return nil, err
				}
			case "usage":
				if usage, err = text(decoder); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if el.Name.Local == "entry" && number > 0 {
				if entry.Definition == "" {
					entry.Definition = usage
				}
				dictionary[number] = entry
			}
		}
	}
}

// text reads everything inside the current element, dropping the markup.
func text(decoder *xml.Decoder) (string, error) {
	var b strings.Builder
	for depth := 0; ; {
		tok, err := decoder.Token()
		if err != nil {
			return "", err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			if depth == 0 {
				return strings.Join(strings.Fields(b.String()), " "), nil
			}
			depth--
		case xml.CharData:
			b.Write(el)
		}
	}
}

// Define returns the definition of a lemma such as "776" or "1254a". The number alone is not enough, because
// prefixes and suffixes have numbers of their own that clash with those of Strong, so the letters must match.
func (d Dictionary) Define(lemma, hebrew string) string {
	digits := strings.TrimRightFunc(lemma, func(r rune) bool { return r < '0' || r > '9' })
	number, err := strconv.Atoi(digits)
	if err != nil {
		return ""
	}
	if entry, ok := d[number]; ok && consonants(entry.Hebrew) == consonants(hebrew) {
		return entry.Definition
	}
	return ""
}

func consonants(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'א' && r <= 'ת' {
			return r
		}
		return -1
	}, s)
}
