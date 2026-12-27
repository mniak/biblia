package byzantine

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/mniak/biblia/tools/biblia/pipeline"
)

// A word is followed by its Strong's number and parsing. A second pair, without a word, is an alternative
// reading of the same one, which is ignored.
var parsedWord = regexp.MustCompile(`([^\s\d{}]+)\s+(\d+)(?:\s+\d+)*\s+\{([^}]+)\}`)

// Tokens returns the words of every book in a folder of the parsed text with Strong's numbers.
func Tokens(dir string) ([]pipeline.Token, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no books in %s", dir)
	}
	var tokens []pipeline.Token
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		rows, err := csv.NewReader(file).ReadAll()
		file.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, row := range rows[1:] {
			for _, word := range parsedWord.FindAllStringSubmatch(row[2], -1) {
				tokens = append(tokens, pipeline.Token{Lang: "G", Text: word[1], Lemma: word[2], Morph: word[3]})
			}
		}
	}
	return tokens, nil
}
