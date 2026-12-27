package pipeline

import "fmt"

type BookName struct {
	Code string
	Name string
	// Hebrew is the traditional name. The table also keeps its transliterations, for reference.
	Hebrew string
}

// ReadBookNames lists the books to be generated, in publication order.
func ReadBookNames(path string) ([]BookName, error) {
	rows, err := readTSV(path, []string{"code", "hebrew", "academic", "simple", "phonetic", "translated"})
	if err != nil {
		return nil, err
	}
	books := make([]BookName, len(rows))
	for i, r := range rows {
		books[i] = BookName{Code: r[0], Hebrew: r[1], Name: r[5]}
	}
	return books, nil
}

// ReadConstants reads the texts of the translation that do not come from the source.
func ReadConstants(path string, required ...string) (map[string]string, error) {
	rows, err := readTSV(path, []string{"key", "value"})
	if err != nil {
		return nil, err
	}
	constants := map[string]string{}
	for _, r := range rows {
		constants[r[0]] = r[1]
	}
	for _, key := range required {
		if constants[key] == "" {
			return nil, fmt.Errorf("%s: missing value for %q", path, key)
		}
	}
	return constants, nil
}
