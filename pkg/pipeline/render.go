package pipeline

import (
	"cmp"
	"fmt"
	"strings"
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

func Render(glossed []Glossed) (string, Coverage, error) {
	var b strings.Builder
	var coverage Coverage
	var current string
	var words []string

	flush := func() {
		if current != "" {
			fmt.Fprintf(&b, "%s\t%s\n", current, strings.Join(words, " "))
		}
		words = nil
	}

	for _, g := range glossed {
		parts := strings.Split(g.Ref, ".")
		if len(parts) != 5 {
			return "", coverage, fmt.Errorf("invalid ref: %q", g.Ref)
		}
		if verse := fmt.Sprintf("%s %s:%s", parts[0], parts[1], parts[2]); verse != current {
			flush()
			current = verse
		}
		if g.KQ == Ketiv {
			continue
		}

		coverage.Total++
		switch g.Translation {
		case "":
			words = append(words, "["+cmp.Or(g.Translit, g.Lemma)+"]")
		case Omit:
			coverage.Translated++
		default:
			coverage.Translated++
			words = append(words, g.Translation)
		}
	}
	flush()
	return b.String(), coverage, nil
}

func WriteText(path, text string) error {
	return writeFile(path, text)
}
