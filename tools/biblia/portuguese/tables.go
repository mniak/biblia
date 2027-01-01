package portuguese

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Tables struct {
	pronouns  map[string]pronoun
	particles map[string]string
	nominal   NominalTables
}

type pronoun struct {
	reflexive string
}

// the particles of the translation that the rules need by name
const (
	particleSubjunctive = "subjunctive"
	particleRelative    = "relative"
	particlePassive     = "passive"
)

// ReadTables reads the lists of the directory of the tables. Any of the files may be missing, and what is missing
// simply follows the rules.
func (t Tables) RealizeNominal(noun, article, possessive string, targetNumber byte) (string, string, string, bool) {
	return t.nominal.Realize(noun, article, possessive, targetNumber)
}

func ReadTables(dir string) (Tables, error) {
	t := Tables{
		pronouns:  map[string]pronoun{},
		particles: map[string]string{},
		nominal: NominalTables{
			nouns:       map[string]nounForm{},
			articles:    map[string]string{},
			possessives: map[string]map[string]string{},
		},
	}

	read := func(name string, header []string, row func([]string)) error {
		rows, err := readTable(filepath.Join(dir, name), header)
		if err != nil {
			return err
		}
		for _, r := range rows {
			row(r)
		}
		return nil
	}
	if err := read("words/pronouns.tsv", []string{"person", "reflexive"}, func(r []string) {
		t.pronouns[r[0]] = pronoun{reflexive: r[1]}
	}); err != nil {
		return Tables{}, err
	}
	if err := read("words/particles.tsv", []string{"key", "value"}, func(r []string) {
		t.particles[r[0]] = r[1]
	}); err != nil {
		return Tables{}, err
	}
	if err := read("portuguese/nouns.tsv", []string{"lexeme", "gender", "number", "singular", "plural"}, func(r []string) {
		t.nominal.nouns[r[0]] = nounForm{gender: r[1], number: r[2], singular: r[3], plural: r[4]}
	}); err != nil {
		return Tables{}, err
	}
	if err := read("portuguese/articles.tsv", []string{"gender", "number", "definite"}, func(r []string) {
		t.nominal.articles[r[0]+"/"+r[1]] = r[2]
	}); err != nil {
		return Tables{}, err
	}
	if err := read("portuguese/possessives.tsv", []string{"base", "gender", "number", "form"}, func(r []string) {
		if t.nominal.possessives[r[0]] == nil {
			t.nominal.possessives[r[0]] = map[string]string{}
		}
		t.nominal.possessives[r[0]][r[1]+"/"+r[2]] = r[3]
	}); err != nil {
		return Tables{}, err
	}
	return t, nil
}

// readTable reads a TSV whose first line must be the expected header.
func readTable(path string, header []string) ([][]string, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.FieldsPerRecord = len(header)
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(rows) == 0 || strings.Join(rows[0], "\t") != strings.Join(header, "\t") {
		return nil, fmt.Errorf("%s: the first line must be %q", path, strings.Join(header, "\t"))
	}
	return rows[1:], nil
}
