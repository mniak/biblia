// Package verbtable stores how each form of a source-language verb is translated.
package verbtable

import (
	"bytes"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

type Form struct {
	Name string
	// Slots is empty for forms that do not inflect.
	Slots []string
}

type Language struct {
	Stems []string
	Forms []Form
}

type Table struct {
	Lemma    string
	Headword string
	Stems    []Stem
}

type Stem struct {
	Name string
	Base string
	// Values is indexed by form name and slot; forms without slots use the empty slot.
	Values map[string]map[string]string
}

func (l Language) NewStem(name string) Stem {
	stem := Stem{Name: name, Values: map[string]map[string]string{}}
	for _, form := range l.Forms {
		stem.Values[form.Name] = map[string]string{}
	}
	return stem
}

func (t Table) Stem(name string) (Stem, bool) {
	i := slices.IndexFunc(t.Stems, func(s Stem) bool { return s.Name == name })
	if i < 0 {
		return Stem{}, false
	}
	return t.Stems[i], true
}

// Marshal writes every stem, form and slot in the order declared by the language.
func (l Language) Marshal(t Table) ([]byte, error) {
	root := mapping()
	add(root, "lemma", quoted(t.Lemma))
	add(root, "headword", scalar(t.Headword))
	for _, stem := range t.Stems {
		node := mapping()
		add(node, "base", scalar(stem.Base))
		for _, form := range l.Forms {
			if len(form.Slots) == 0 {
				add(node, form.Name, scalar(stem.Values[form.Name][""]))
				continue
			}
			slots := mapping()
			for _, slot := range form.Slots {
				add(slots, slot, scalar(stem.Values[form.Name][slot]))
			}
			add(node, form.Name, slots)
		}
		add(root, stem.Name, node)
	}

	var buffer bytes.Buffer
	encoder := yaml.NewEncoder(&buffer)
	encoder.SetIndent(2)
	if err := encoder.Encode(root); err != nil {
		return nil, err
	}
	return buffer.Bytes(), encoder.Close()
}

// Unmarshal rejects files with missing, unknown or out of order keys.
func (l Language) Unmarshal(data []byte) (Table, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return Table{}, err
	}
	if len(document.Content) != 1 {
		return Table{}, fmt.Errorf("empty file")
	}
	root := document.Content[0]

	keys, values, err := entries(root)
	if err != nil {
		return Table{}, err
	}
	if len(keys) < 3 || keys[0] != "lemma" || keys[1] != "headword" {
		return Table{}, fmt.Errorf("expected lemma, headword and at least one stem")
	}

	var table Table
	if table.Lemma, err = text(values[0]); err != nil {
		return Table{}, err
	}
	if table.Headword, err = text(values[1]); err != nil {
		return Table{}, err
	}

	previous := -1
	for i := 2; i < len(keys); i++ {
		position := slices.Index(l.Stems, keys[i])
		if position <= previous {
			return Table{}, fmt.Errorf("line %d: unknown or out of order stem: %s", values[i].Line, keys[i])
		}
		previous = position

		stem, err := l.unmarshalStem(keys[i], values[i])
		if err != nil {
			return Table{}, fmt.Errorf("%s: %w", keys[i], err)
		}
		table.Stems = append(table.Stems, stem)
	}
	return table, nil
}

func (l Language) unmarshalStem(name string, node *yaml.Node) (Stem, error) {
	expected := []string{"base"}
	for _, form := range l.Forms {
		expected = append(expected, form.Name)
	}
	values, err := ordered(node, expected)
	if err != nil {
		return Stem{}, err
	}

	stem := l.NewStem(name)
	if stem.Base, err = text(values[0]); err != nil {
		return Stem{}, err
	}
	for i, form := range l.Forms {
		if len(form.Slots) == 0 {
			if stem.Values[form.Name][""], err = text(values[i+1]); err != nil {
				return Stem{}, err
			}
			continue
		}
		slots, err := ordered(values[i+1], form.Slots)
		if err != nil {
			return Stem{}, fmt.Errorf("%s: %w", form.Name, err)
		}
		for j, slot := range form.Slots {
			if stem.Values[form.Name][slot], err = text(slots[j]); err != nil {
				return Stem{}, err
			}
		}
	}
	return stem, nil
}

func ordered(node *yaml.Node, expected []string) ([]*yaml.Node, error) {
	keys, values, err := entries(node)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(keys, expected) {
		return nil, fmt.Errorf("line %d: expected the keys %v in this order, got %v", node.Line, expected, keys)
	}
	return values, nil
}

func entries(node *yaml.Node) (keys []string, values []*yaml.Node, err error) {
	if node.Kind != yaml.MappingNode {
		return nil, nil, fmt.Errorf("line %d: expected a mapping", node.Line)
	}
	for i := 0; i < len(node.Content); i += 2 {
		keys = append(keys, node.Content[i].Value)
		values = append(values, node.Content[i+1])
	}
	return keys, values, nil
}

func text(node *yaml.Node) (string, error) {
	if node.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("line %d: expected a text value", node.Line)
	}
	if node.Tag == "!!null" {
		return "", nil
	}
	return node.Value, nil
}

func mapping() *yaml.Node {
	return &yaml.Node{Kind: yaml.MappingNode}
}

func scalar(value string) *yaml.Node {
	node := &yaml.Node{}
	node.SetString(value)
	if value == "" {
		node.Style = yaml.DoubleQuotedStyle
	}
	return node
}

func quoted(value string) *yaml.Node {
	node := scalar(value)
	node.Style = yaml.DoubleQuotedStyle
	return node
}

func add(node *yaml.Node, key string, value *yaml.Node) {
	node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, value)
}
