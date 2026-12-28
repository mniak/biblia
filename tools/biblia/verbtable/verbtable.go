// Package verbtable reads and writes the files that say how each form of a verb is written. A file belongs to a
// verb of the translation and is organized by the forms of the Hebrew verb.
package verbtable

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"golang.org/x/text/unicode/norm"
	"gopkg.in/yaml.v3"
)

const extension = ".yaml"

// Form is a form of the Hebrew verb.
type Form struct {
	Name string
	// Persons are the ones written in a new file, and Others the ones that may be added to it. Forms that do not
	// inflect have a single empty person.
	Persons, Others []string
}

var (
	all    = []string{"1s", "2s", "3s", "1p", "2p", "3p"}
	single = []string{""}
)

var Forms = []Form{
	// not a Hebrew form: the translation needs it for participles used as nouns
	{Name: "present", Persons: []string{"3s", "3p"}, Others: all},
	{Name: "perfect", Persons: all},
	{Name: "weqatal", Persons: all},
	{Name: "imperfect", Persons: all},
	{Name: "wayyiqtol", Persons: all},
	{Name: "cohortative", Persons: []string{"1s", "1p"}, Others: all},
	{Name: "jussive", Persons: []string{"2s", "3s", "2p", "3p"}, Others: all},
	{Name: "imperative", Persons: []string{"2s", "2p"}},
	{Name: "participle_active", Persons: single},
	{Name: "participle_passive", Persons: []string{"ms", "fs", "mp", "fp"}},
	{Name: "infinitive_construct", Persons: single},
	{Name: "infinitive_absolute", Persons: single},
}

// Valid reports whether the verbs have a person in a form.
func Valid(form, person string) bool {
	return slices.ContainsFunc(Forms, func(f Form) bool {
		return f.Name == form && (slices.Contains(f.Persons, person) || slices.Contains(f.Others, person))
	})
}

// Path is the file of a verb in the directory of the tables.
func Path(dir, verb string) string {
	return filepath.Join(dir, verb+extension)
}

const templateKey = "template"

// table is the content of one file.
type table struct {
	// template is the verb whose forms are used for what is blank, with the start of the word changed
	template string
	forms    []bible.VerbForm
}

// ReadDir returns the filled forms of every file, including the ones that come from templates. The other ones
// follow the regular rules.
func ReadDir(dir string) ([]bible.VerbForm, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*"+extension))
	if err != nil {
		return nil, err
	}
	var forms []bible.VerbForm
	for _, path := range paths {
		read, err := resolve(dir, strings.TrimSuffix(filepath.Base(path), extension), nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		forms = append(forms, read...)
	}
	return forms, nil
}

// resolve completes the forms of a verb with the ones of its template.
func resolve(dir, verb string, seen []string) ([]bible.VerbForm, error) {
	if slices.Contains(seen, verb) {
		return nil, fmt.Errorf("templates in a cycle: %s", strings.Join(append(seen, verb), " -> "))
	}
	read, err := readFile(Path(dir, verb))
	if err != nil || read.template == "" {
		return read.forms, err
	}
	base, err := resolve(dir, read.template, append(seen, verb))
	if err != nil {
		return nil, fmt.Errorf("template %q: %w", read.template, err)
	}
	type slot struct{ form, person string }
	own := map[slot]bool{}
	for _, f := range read.forms {
		own[slot{f.Form, f.Person}] = true
	}
	forms := read.forms
	for _, f := range base {
		if !own[slot{f.Form, f.Person}] {
			f.Verb, f.Translated = verb, derive(f.Translated, read.template, verb)
			forms = append(forms, f)
		}
	}
	return forms, nil
}

// derive writes a form of the template as a form of the verb. Both names share an ending, so what comes before it
// in the template is replaced by what comes before it in the verb: "fiz" of "fazer" gives "satisfiz".
func derive(text, template, verb string) string {
	from, to := []rune(strings.TrimSuffix(template, "-se")), []rune(strings.TrimSuffix(verb, "-se"))
	i, j := len(from), len(to)
	for i > 0 && j > 0 && unaccented(from[i-1]) == unaccented(to[j-1]) {
		i, j = i-1, j-1
	}
	oldStart, newStart := string(from[:i]), string(to[:j])
	// the verb is the last word: the others are particles and pronouns, such as the "que" of the subjunctive
	words := strings.Split(text, " ")
	last := len(words) - 1
	if rest, ok := strings.CutPrefix(words[last], oldStart); ok {
		words[last] = newStart + rest
	}
	return strings.Join(words, " ")
}

func unaccented(r rune) rune {
	decomposed := []rune(norm.NFD.String(string(r)))
	return decomposed[0]
}

func readFile(path string) (table, error) {
	var read table
	data, err := os.ReadFile(path)
	if err != nil {
		return read, err
	}
	var document map[string]yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return read, err
	}

	verb := strings.TrimSuffix(filepath.Base(path), extension)
	add := func(form, person string, node yaml.Node) error {
		if !Valid(form, person) {
			return fmt.Errorf("line %d: unknown form: %s %s", node.Line, form, person)
		}
		if node.Kind != yaml.ScalarNode {
			return fmt.Errorf("line %d: expected a text", node.Line)
		}
		if node.Tag != "!!null" && node.Value != "" {
			read.forms = append(read.forms, bible.VerbForm{Verb: verb, Form: form, Person: person, Translated: node.Value})
		}
		return nil
	}
	for name, node := range document {
		if name == templateKey {
			if node.Kind != yaml.ScalarNode {
				return read, fmt.Errorf("line %d: expected a verb", node.Line)
			}
			read.template = node.Value
			continue
		}
		if node.Kind != yaml.MappingNode {
			if err := add(name, "", node); err != nil {
				return read, err
			}
			continue
		}
		var persons map[string]yaml.Node
		if err := node.Decode(&persons); err != nil {
			return read, err
		}
		for person, value := range persons {
			if err := add(name, person, value); err != nil {
				return read, err
			}
		}
	}
	return read, nil
}

// Update creates or refreshes the file of a verb, never discarding what was filled. The regular forms are
// written as comments.
func Update(path string, regular []bible.VerbForm) error {
	type slot struct{ form, person string }
	filled := map[slot]string{}
	existing, err := readFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, f := range existing.forms {
		filled[slot{f.Form, f.Person}] = f.Translated
	}
	comments := map[slot]string{}
	for _, f := range regular {
		comments[slot{f.Form, f.Person}] = f.Translated
	}
	if existing.template != "" {
		base, err := resolve(filepath.Dir(path), existing.template, nil)
		if err != nil {
			return fmt.Errorf("%s: template %q: %w", path, existing.template, err)
		}
		verb := strings.TrimSuffix(filepath.Base(path), extension)
		for _, f := range base {
			comments[slot{f.Form, f.Person}] = derive(f.Translated, existing.template, verb)
		}
	}

	value := func(key slot) *yaml.Node {
		return &yaml.Node{
			Kind: yaml.ScalarNode, Value: filled[key], Style: yaml.DoubleQuotedStyle, LineComment: comments[key],
		}
	}
	name := func(text string) *yaml.Node {
		return &yaml.Node{Kind: yaml.ScalarNode, Value: text}
	}
	root := &yaml.Node{Kind: yaml.MappingNode}
	if existing.template != "" {
		root.Content = append(root.Content, name(templateKey), name(existing.template))
	}
	for _, form := range Forms {
		if slices.Equal(form.Persons, single) {
			root.Content = append(root.Content, name(form.Name), value(slot{form.Name, ""}))
			continue
		}
		persons := &yaml.Node{Kind: yaml.MappingNode}
		for _, person := range append(slices.Clone(form.Persons), form.Others...) {
			_, isFilled := filled[slot{form.Name, person}]
			written := slices.ContainsFunc(persons.Content, func(n *yaml.Node) bool { return n.Value == person })
			if !written && (slices.Contains(form.Persons, person) || isFilled) {
				persons.Content = append(persons.Content, name(person), value(slot{form.Name, person}))
			}
		}
		root.Content = append(root.Content, name(form.Name), persons)
	}

	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(root); err != nil {
		return err
	}
	if err := encoder.Close(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, buffer.Bytes(), 0o644)
}
