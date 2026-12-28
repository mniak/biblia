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

// ReadDir returns the filled forms of every file. The other ones follow the regular rules.
func ReadDir(dir string) ([]bible.VerbForm, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*"+extension))
	if err != nil {
		return nil, err
	}
	var forms []bible.VerbForm
	for _, path := range paths {
		read, err := readFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		forms = append(forms, read...)
	}
	return forms, nil
}

func readFile(path string) ([]bible.VerbForm, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var document map[string]yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}

	verb := strings.TrimSuffix(filepath.Base(path), extension)
	var forms []bible.VerbForm
	add := func(form, person string, node yaml.Node) error {
		if !Valid(form, person) {
			return fmt.Errorf("line %d: unknown form: %s %s", node.Line, form, person)
		}
		if node.Kind != yaml.ScalarNode {
			return fmt.Errorf("line %d: expected a text", node.Line)
		}
		if node.Tag != "!!null" && node.Value != "" {
			forms = append(forms, bible.VerbForm{Verb: verb, Form: form, Person: person, Translated: node.Value})
		}
		return nil
	}
	for name, node := range document {
		if node.Kind != yaml.MappingNode {
			if err := add(name, "", node); err != nil {
				return nil, err
			}
			continue
		}
		var persons map[string]yaml.Node
		if err := node.Decode(&persons); err != nil {
			return nil, err
		}
		for person, value := range persons {
			if err := add(name, person, value); err != nil {
				return nil, err
			}
		}
	}
	return forms, nil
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
	for _, f := range existing {
		filled[slot{f.Form, f.Person}] = f.Translated
	}
	comments := map[slot]string{}
	for _, f := range regular {
		comments[slot{f.Form, f.Person}] = f.Translated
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
