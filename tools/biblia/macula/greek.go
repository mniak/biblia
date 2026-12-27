package macula

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/mniak/biblia/tools/biblia/pipeline"
)

// The domain and ln columns come from a dictionary of the UBS, so they are deliberately left out.
var greekColumns = []string{"xml:id", "ref", "class", "type", "normalized", "lemma", "morph", "gloss"}

// ParseGreek returns the words of the whole Nestle 1904 table.
func ParseGreek(r io.Reader) ([]pipeline.Token, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	if !scanner.Scan() {
		return nil, fmt.Errorf("empty table: %w", scanner.Err())
	}
	position := map[string]int{}
	for i, name := range strings.Split(scanner.Text(), "\t") {
		position[name] = i
	}
	for _, name := range greekColumns {
		if _, ok := position[name]; !ok {
			return nil, fmt.Errorf("missing column %q", name)
		}
	}

	var tokens []pipeline.Token
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		field := func(name string) string {
			if i := position[name]; i < len(fields) {
				return strings.TrimSpace(fields[i])
			}
			return ""
		}
		if field("lemma") == "" || field("morph") == "" {
			return nil, fmt.Errorf("%s: missing lemma or morphology", field("ref"))
		}
		morph := field("morph")
		// the parsing only marks the indeclinable names, so the others are marked as in Hebrew
		if field("class") == "noun" && field("type") == "proper" {
			morph = "Np" + strings.TrimPrefix(morph, "N")
		}
		tokens = append(tokens, pipeline.Token{
			Ref:     field("ref"),
			WordID:  field("xml:id"),
			Lang:    "G",
			Text:    field("normalized"),
			Lemma:   field("lemma"),
			Morph:   morph,
			English: field("gloss"),
		})
	}
	return tokens, scanner.Err()
}
