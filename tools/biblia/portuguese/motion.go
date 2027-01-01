package portuguese

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/utils"
)

const (
	verbSensesTable = "verb_senses.tsv"
	relationsTable  = "relations.tsv"
	nounsTable      = "nouns.tsv"
	articlesTable   = "articles.tsv"

	masculineGender = genderMasculine
	feminineGender  = genderFeminine
	singularNumber  = numberSingular
	pluralNumber    = numberPlural
)

type verbSense struct{ infinitive, accepted string }
type nounForm struct{ gender, number, singular, plural string }

type MotionTables struct {
	senses    map[string]verbSense
	relations map[string]string
	nouns     map[string]nounForm
	articles  map[string]string
}

func ReadMotionTables(dir string) (MotionTables, error) {
	t := MotionTables{map[string]verbSense{}, map[string]string{}, map[string]nounForm{}, map[string]string{}}
	for _, table := range []struct {
		name   string
		header []string
	}{
		{verbSensesTable, []string{"sense", "infinitive", "accepted_base"}},
		{relationsTable, []string{"relation", "preposition"}},
		{nounsTable, []string{"lexeme", "gender", "number", "singular", "plural"}},
		{articlesTable, []string{"gender", "number", "definite"}},
	} {
		path := filepath.Join(dir, table.name)
		rows, err := utils.ReadStrictTable(path, table.header)
		if err != nil {
			return MotionTables{}, err
		}
		seen := map[string]bool{}
		for i, r := range rows {
			key := r[0]
			if table.name == articlesTable {
				key = r[0] + "/" + r[1]
			}
			if seen[key] {
				return MotionTables{}, fmt.Errorf("%s:%d: duplicate key %q", path, i+2, key)
			}
			seen[key] = true
			valid := true
			switch table.name {
			case verbSensesTable:
				_, e1 := parse(r[1])
				_, e2 := parse(r[2])
				valid = e1 == nil && e2 == nil && !strings.ContainsAny(r[1]+r[2], " \t")
				t.senses[key] = verbSense{r[1], r[2]}
			case relationsTable:
				valid = singleWord(r[1])
				t.relations[key] = r[1]
			case nounsTable:
				valid = validNounRow(r)
				t.nouns[key] = nounForm{r[1], r[2], r[3], r[4]}
			case articlesTable:
				valid = validArticleRow(r)
				t.articles[key] = r[2]
			}
			if !valid {
				return MotionTables{}, fmt.Errorf("%s:%d: unsupported motion realization", path, i+2)
			}
		}
	}
	for lexeme, n := range t.nouns {
		if t.articles[n.gender+"/"+n.number] == "" {
			return MotionTables{}, fmt.Errorf("%s: missing article for noun %q", dir, lexeme)
		}
	}
	return t, nil
}

func validNounRow(row []string) bool {
	gender := row[1]
	return (gender == feminineGender || gender == masculineGender) &&
		row[2] == singularNumber && row[3] == row[0] &&
		(row[4] == emptyForm || singleWord(row[4])) && singleWord(row[0])
}

func validArticleRow(row []string) bool {
	gender, number := row[0], row[1]
	return (gender == masculineGender || gender == feminineGender) &&
		(number == singularNumber || number == pluralNumber) && singleWord(row[2])
}

func singleWord(s string) bool {
	if s == "" || !utf8.ValidString(s) {
		return false
	}
	for i, r := range s {
		if !unicode.IsLetter(r) && (i == 0 || !unicode.IsMark(r)) {
			return false
		}
	}
	return true
}

func (t MotionTables) Validate(sense, relation string) error {
	if _, ok := t.senses[sense]; !ok {
		return fmt.Errorf("missing Portuguese verb sense %q", sense)
	}
	if _, ok := t.relations[relation]; !ok {
		return fmt.Errorf("missing Portuguese relation %q", relation)
	}
	return nil
}

func (t MotionTables) Realize(sense, relation, base, article, noun string) (string, string, bool) {
	s, ok := t.senses[sense]
	if !ok || (base != s.accepted && base != s.infinitive) {
		return "", "", false
	}
	n, ok := t.nouns[noun]
	if !ok {
		return "", "", false
	}
	definite := t.articles[n.gender+"/"+n.number]
	prep := t.relations[relation]
	if definite == "" || prep == "" {
		return "", "", false
	}
	combined := prep + " " + definite
	if article != "o" && article != definite && article != combined {
		return "", "", false
	}
	return s.infinitive, combined, true
}
