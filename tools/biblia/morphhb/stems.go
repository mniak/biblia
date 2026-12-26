package morphhb

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/mniak/biblia/tools/biblia/verbtable"
)

// HebrewStems lists the stems in which the lemma occurs as a Hebrew verb anywhere in the Old Testament.
func HebrewStems(dir, lemma string) ([]string, error) {
	found := map[string]bool{}
	for book, filename := range FileNames {
		file, err := os.Open(filepath.Join(dir, filename))
		if err != nil {
			return nil, err
		}
		tokens, err := Parse(file, book)
		file.Close()
		if err != nil {
			return nil, err
		}
		for _, t := range tokens {
			if t.Lemma != lemma || t.Lang != "H" || len(t.Morph) < 2 || t.Morph[0] != 'V' {
				continue
			}
			stem, ok := verbtable.HebrewStemCodes[t.Morph[1]]
			if !ok {
				return nil, fmt.Errorf("%s: unknown stem code in %s", t.Ref, t.Morph)
			}
			found[stem] = true
		}
	}

	var stems []string
	for stem := range found {
		stems = append(stems, stem)
	}
	slices.SortFunc(stems, func(a, b string) int {
		return slices.Index(verbtable.Hebrew.Stems, a) - slices.Index(verbtable.Hebrew.Stems, b)
	})
	return stems, nil
}
