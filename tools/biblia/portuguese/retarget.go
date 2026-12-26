package portuguese

import (
	"fmt"
	"strings"
)

// Retargeter replaces the stem of one verb with the stem of another verb of the same class.
type Retargeter struct {
	from, to string
}

func NewRetargeter(from, to string) (Retargeter, error) {
	source, err := parse(from)
	if err != nil {
		return Retargeter{}, err
	}
	target, err := parse(to)
	if err != nil {
		return Retargeter{}, err
	}
	if source.class != target.class {
		return Retargeter{}, fmt.Errorf("%q and %q have different endings", from, to)
	}
	if source.stem == "" {
		return Retargeter{}, fmt.Errorf("%q has no stem to replace, it cannot be used as a template", from)
	}
	return Retargeter{source.stem, target.stem}, nil
}

// Retarget rewrites the first word starting with the old stem, and reports whether there was one.
func (r Retargeter) Retarget(value string) (string, bool) {
	words := strings.Split(value, " ")
	for i, word := range words {
		if suffix, ok := strings.CutPrefix(word, r.from); ok {
			words[i] = r.to + suffix
			return strings.Join(words, " "), true
		}
	}
	return value, false
}
