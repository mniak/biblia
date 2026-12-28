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

// Tables are the words of the language that the rules do not describe: the gender of the nouns, the forms of the
// words that do not inflect regularly, the pronouns, the contractions and the particles of the translation.
type Tables struct {
	genders      map[string]string
	uncountable  map[string]bool
	plurals      map[string]string
	inflections  map[string]inflection
	pronouns     map[string]pronoun
	contractions map[string]map[string]string
	particles    map[string]string
}

// inflection is a word that does not follow the rules, with the class that it belongs to.
type inflection struct {
	class string
	forms map[string]string
}

type pronoun struct {
	possessive, oblique, enclitic, comitative, reflexive string
}

const (
	classArticle       = "article"
	classDemonstrative = "demonstrative"
)

// the particles of the translation that the rules need by name
const (
	particleSubjunctive = "subjunctive"
	particleRelative    = "relative"
	particlePassive     = "passive"
	// quantifier is the word of the translation for "every", which becomes quantifierAbstract before a relative
	particleQuantifier         = "quantifier"
	particleQuantifierAbstract = "quantifier_abstract"
	// comitative is the preposition that the pronouns of the table join into a single word
	particleComitative = "comitative"
)

// ReadTables reads the lists of the directory of the tables. Any of the files may be missing, and what is missing
// simply follows the rules.
func ReadTables(dir string) (Tables, error) {
	t := Tables{
		genders:      map[string]string{},
		uncountable:  map[string]bool{},
		plurals:      map[string]string{},
		inflections:  map[string]inflection{},
		pronouns:     map[string]pronoun{},
		contractions: map[string]map[string]string{},
		particles:    map[string]string{},
	}
	for name, gender := range map[string]string{"masculine.txt": "m", "feminine.txt": "f", "neutral.txt": ""} {
		words, err := readList(filepath.Join(dir, "nouns", name))
		if err != nil {
			return Tables{}, err
		}
		for _, word := range words {
			t.genders[word] = gender
		}
	}
	words, err := readList(filepath.Join(dir, "nouns", "uncountable.txt"))
	if err != nil {
		return Tables{}, err
	}
	for _, word := range words {
		t.uncountable[word] = true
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
	if err := read("nouns/plural.tsv", []string{"singular", "plural"}, func(r []string) {
		t.plurals[r[0]] = r[1]
	}); err != nil {
		return Tables{}, err
	}
	if err := read("words/forms.tsv", []string{"class", "singular", "feminine", "plural", "feminine_plural"}, func(r []string) {
		forms := map[string]string{"ms": r[1], "fs": r[2], "mp": r[3], "fp": r[4]}
		for _, form := range forms {
			if form != "" {
				t.inflections[form] = inflection{class: r[0], forms: forms}
			}
		}
	}); err != nil {
		return Tables{}, err
	}
	if err := read("words/pronouns.tsv", []string{"person", "possessive", "oblique", "enclitic", "comitative", "reflexive"}, func(r []string) {
		t.pronouns[r[0]] = pronoun{possessive: r[1], oblique: r[2], enclitic: r[3], comitative: r[4], reflexive: r[5]}
	}); err != nil {
		return Tables{}, err
	}
	if err := read("words/contractions.tsv", []string{"first", "second", "contracted"}, func(r []string) {
		if t.contractions[r[0]] == nil {
			t.contractions[r[0]] = map[string]string{}
		}
		t.contractions[r[0]][r[1]] = r[2]
	}); err != nil {
		return Tables{}, err
	}
	if err := read("words/particles.tsv", []string{"key", "value"}, func(r []string) {
		t.particles[r[0]] = r[1]
	}); err != nil {
		return Tables{}, err
	}
	return t, nil
}

// readList reads a file of one word per line, ignoring the blank ones.
func readList(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []string
	for _, line := range strings.Split(string(data), "\n") {
		if word := strings.ToLower(strings.TrimSpace(line)); word != "" {
			list = append(list, word)
		}
	}
	return list, nil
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
