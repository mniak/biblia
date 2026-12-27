package morphhb

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
)

type word struct {
	Lemma string `xml:"lemma,attr"`
	Morph string `xml:"morph,attr"`
	ID    string `xml:"id,attr"`
	Type  string `xml:"type,attr"`
	Text  string `xml:",innerxml"`
}

func Parse(r io.Reader, book bible.BookCode) ([]pipeline.Token, error) {
	decoder := xml.NewDecoder(r)
	var tokens []pipeline.Token
	var verse string
	var position int
	var inQere bool

	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return tokens, nil
		}
		if err != nil {
			return nil, err
		}

		switch el := tok.(type) {
		case xml.EndElement:
			switch el.Name.Local {
			case "verse":
				verse = ""
			case "rdg":
				inQere = false
			}

		case xml.StartElement:
			switch el.Name.Local {
			case "verse":
				parts := strings.Split(attr(el, "osisID"), ".")
				if len(parts) != 3 {
					return nil, fmt.Errorf("invalid osisID: %q", attr(el, "osisID"))
				}
				verse = fmt.Sprintf("%s.%s.%s", book, parts[1], parts[2])
				position = 0
			case "note":
				if attr(el, "type") != "variant" {
					if err := decoder.Skip(); err != nil {
						return nil, err
					}
				}
			case "catchWord":
				if err := decoder.Skip(); err != nil {
					return nil, err
				}
			case "rdg":
				if attr(el, "type") != "x-qere" {
					if err := decoder.Skip(); err != nil {
						return nil, err
					}
					continue
				}
				inQere = true
			case "w":
				if verse == "" {
					continue
				}
				var w word
				if err := decoder.DecodeElement(&w, &el); err != nil {
					return nil, err
				}
				position++
				var kq string
				switch {
				case w.Type == "x-ketiv":
					kq = pipeline.Ketiv
				case inQere:
					kq = pipeline.Qere
				}
				segments, err := split(w, fmt.Sprintf("%s.%d", verse, position), kq)
				if err != nil {
					return nil, err
				}
				tokens = append(tokens, segments...)
			}
		}
	}
}

func split(w word, ref, kq string) ([]pipeline.Token, error) {
	text, err := charData(w.Text)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ref, err)
	}
	if len(w.Morph) < 2 {
		return nil, fmt.Errorf("%s: missing morphology", ref)
	}
	texts := strings.Split(text, "/")
	lemmas := strings.Split(w.Lemma, "/")
	morphs := strings.Split(w.Morph[1:], "/")
	// Amos 6:14 has a proper name whose lemma is split while its text is not
	if n := len(texts); len(lemmas) > n {
		lemmas = append(lemmas[:n-1], strings.Join(lemmas[n-1:], "/"))
	}
	if len(texts) != len(morphs) {
		return nil, fmt.Errorf("%s: segments do not match: %q %q %q", ref, text, w.Lemma, w.Morph)
	}

	simple := hebrew.SimpleTransliterator()
	academic := hebrew.AcademicTransliterator()
	tokens := make([]pipeline.Token, len(texts))
	for i := range texts {
		// suffixes, including the Aramaic article, have no lemma and are identified by their morphology
		lemma := "+" + morphs[i]
		if i < len(lemmas) {
			lemma = lemmas[i]
		}
		tokens[i] = pipeline.Token{
			Ref:              fmt.Sprintf("%s.%d", ref, i+1),
			WordID:           w.ID,
			KQ:               kq,
			Lang:             w.Morph[:1],
			Text:             texts[i],
			Lemma:            lemma,
			Morph:            morphs[i],
			TranslitSimple:   simple.TransliterateChunk(texts, i, i+1),
			TranslitAcademic: academic.TransliterateChunk(texts, i, i+1),
		}
	}
	return tokens, nil
}

// charData drops markup such as <seg type="x-large">, keeping the letters inside it.
func charData(inner string) (string, error) {
	decoder := xml.NewDecoder(strings.NewReader(inner))
	var b strings.Builder
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return strings.TrimSpace(b.String()), nil
		}
		if err != nil {
			return "", err
		}
		if data, ok := tok.(xml.CharData); ok {
			b.Write(data)
		}
	}
}

func attr(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}
