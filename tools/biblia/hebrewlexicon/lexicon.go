// Package hebrewlexicon reads the headwords of the OpenScriptures Strong's Hebrew dictionary.
package hebrewlexicon

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
)

type entry struct {
	ID    string `xml:"id,attr"`
	Words []struct {
		Language string `xml:"lang,attr"`
		Text     string `xml:",chardata"`
	} `xml:"w"`
}

func Headword(r io.Reader, number string) (string, error) {
	decoder := xml.NewDecoder(r)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return "", fmt.Errorf("lemma not found in the lexicon: %s", number)
		}
		if err != nil {
			return "", err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "entry" {
			continue
		}
		var e entry
		if err := decoder.DecodeElement(&e, &start); err != nil {
			return "", err
		}
		if e.ID == "H"+number && len(e.Words) > 0 {
			return e.Words[0].Text, nil
		}
	}
}
