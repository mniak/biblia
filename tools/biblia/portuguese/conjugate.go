package portuguese

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/verbtable"
)

type slot struct{ verb, form, person string }

type conjugator struct {
	table map[slot]string
}

var personNames = [6]string{"1s", "2s", "3s", "1p", "2p", "3p"}

// Conjugator inflects a Portuguese infinitive following the morphology of a Hebrew verb, by regular rules
// unless the form is filled in the table of the verb. What is filled is written as it is.
func Conjugator(forms ...bible.VerbForm) (*conjugator, error) {
	c := &conjugator{table: map[slot]string{}}
	for _, f := range forms {
		if !verbtable.Valid(f.Form, f.Person) {
			return nil, fmt.Errorf("verb %q: unknown form: %s %s", f.Verb, f.Form, f.Person)
		}
		c.table[slot{f.Verb, f.Form, f.Person}] = f.Translated
	}
	return c, nil
}

var hebrewForms = map[byte]string{
	'p': "perfect", 'q': "weqatal", 'i': "imperfect", 'w': "wayyiqtol", 'h': "cohortative", 'j': "jussive",
	'v': "imperative", 'r': "participle_active", 's': "participle_passive", 'c': "infinitive_construct",
	'a': "infinitive_absolute",
}

var tenses = map[string]string{
	"perfect": "preterite", "wayyiqtol": "preterite", "imperfect": "future", "weqatal": "future",
	"cohortative": "subjunctive", "jussive": "subjunctive", "imperative": "imperative",
	"participle_active": "gerund", "participle_passive": "participle",
	"infinitive_construct": "infinitive", "infinitive_absolute": "infinitive",
}

// equivalents are the forms written the same way in Portuguese, so that filling one of them is enough.
var equivalents = map[string]string{
	"perfect": "wayyiqtol", "wayyiqtol": "perfect", "imperfect": "weqatal", "weqatal": "imperfect",
	"cohortative": "jussive", "jussive": "cohortative",
}

func (c *conjugator) filled(verb, name, person string) (string, bool) {
	for _, n := range []string{name, equivalents[name]} {
		if word, ok := c.table[slot{verb, n, person}]; ok && word != "" {
			return word, true
		}
	}
	return "", false
}

// form is what a morphology code asks of the Portuguese verb.
type form struct {
	// name is that of the Hebrew form
	name  string
	tense string
	// person goes from 0 ("I") to 5 ("they")
	person int
	// agreement is the gender and number of a participle, such as "fp"
	agreement string
}

func (v verb) infinitive() string {
	// "pôr" is split into "p" and the class of "or", without its accent
	if v.stem+v.class == "por" {
		return "pôr"
	}
	return v.stem + v.class
}

// VerbTable returns the regular forms of a verb and the name that its table must have, which is the infinitive
// without the complements.
func VerbTable(text string) (string, []bible.VerbForm, error) {
	b, ok := parseBase(text)
	if !ok {
		return "", nil, fmt.Errorf("not a Portuguese infinitive: %q", text)
	}
	name := b.tableName()
	var forms []bible.VerbForm
	for _, tableForm := range verbtable.Forms {
		for _, person := range tableForm.Persons {
			f := form{name: tableForm.Name, tense: tenses[tableForm.Name], agreement: person}
			f.person = max(slices.Index(personNames[:], person), 0)
			word := name
			if f.tense != "infinitive" {
				word = byRule(b, f)
			}
			forms = append(forms, bible.VerbForm{Verb: name, Form: tableForm.Name, Person: person, Translated: word})
		}
	}
	return name, forms, nil
}

func parseForm(morph string) (form, bool) {
	if len(morph) < 3 || morph[0] != 'V' {
		return form{}, false
	}
	name := hebrewForms[morph[2]]
	f := form{name: name, tense: tenses[name]}
	rest := morph[3:]
	switch f.tense {
	case "":
		return form{}, false
	case "preterite", "future", "subjunctive", "imperative":
		if len(rest) < 3 {
			return form{}, false
		}
		person, err := strconv.Atoi(rest[:1])
		if err != nil || person < 1 || person > 3 {
			return form{}, false
		}
		f.person = person - 1
		if rest[2] != 's' {
			f.person += 3
		}
	case "gerund", "participle":
		gender, number := "m", "s"
		if len(rest) >= 2 {
			if rest[0] == 'f' {
				gender = "f"
			}
			if rest[1] != 's' {
				number = "p"
			}
		}
		f.agreement = gender + number
	}
	return f, true
}

var pronouns = [6]string{"me", "te", "se", "nos", "vos", "se"}

type base struct {
	verb      verb
	reflexive bool
}

func parseBase(text string) (base, bool) {
	first, rest, hasRest := strings.Cut(text, " ")
	if hasRest {
		rest = " " + rest
	}
	infinitive, reflexive := strings.CutSuffix(first, "-se")
	v, err := parse(infinitive)
	if err != nil {
		return base{}, false
	}
	v.rest = rest
	return base{verb: v, reflexive: reflexive}, true
}

// tableName is the verb as it names its table: the pronoun is part of it, the complements are not.
func (b base) tableName() string {
	if b.reflexive {
		return b.verb.infinitive() + "-se"
	}
	return b.verb.infinitive()
}

// Conjugate returns false when the base is not an infinitive or the morphology is not of a verb.
func (c *conjugator) Conjugate(text, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok {
		return "", false
	}
	b, ok := parseBase(text)
	if !ok {
		return "", false
	}
	person := ""
	switch f.tense {
	case "preterite", "future", "subjunctive", "imperative":
		person = personNames[f.person]
	case "participle":
		return c.participle(b, f.agreement) + b.verb.rest, true
	}
	if word, ok := c.filled(b.tableName(), f.name, person); ok {
		return word + b.verb.rest, true
	}
	if f.tense == "infinitive" {
		return text, true
	}
	return byRule(b, f) + b.verb.rest, true
}

// byRule is the verb, with its pronoun, as the rules write it.
func byRule(b base, f form) string {
	word := inflect(b.verb, f)
	if b.reflexive {
		switch f.tense {
		case "preterite", "future", "subjunctive":
			word = pronouns[f.person] + " " + word
		case "imperative":
			word += "-" + pronouns[f.person]
		case "gerund":
			word += "-se"
		}
	}
	if f.tense == "subjunctive" {
		word = "que " + word
	}
	return word
}

// Passive is "ser" in the asked form followed by the participle, which agrees with the subject.
func (c *conjugator) Passive(text, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok {
		return "", false
	}
	b, ok := parseBase(text)
	if !ok {
		return "", false
	}

	agreement := f.agreement
	switch f.tense {
	case "preterite", "future", "subjunctive", "imperative":
		gender, number := "m", "s"
		if morph[4] == 'f' {
			gender = "f"
		}
		if f.person >= 3 {
			number = "p"
		}
		agreement = gender + number
	case "infinitive":
		agreement = "ms"
	}
	participle := c.participle(b, agreement) + b.verb.rest
	// the passive participle of a passive stem is already passive
	if f.tense == "participle" {
		return participle, true
	}
	auxiliary, _ := c.Conjugate("ser", morph)
	return auxiliary + " " + participle, true
}

// participle agrees with the gender and number; filling the masculine singular is enough.
func (c *conjugator) participle(b base, agreement string) string {
	if word, ok := c.filled(b.tableName(), "participle_passive", agreement); ok {
		return word
	}
	if masculine, ok := c.filled(b.tableName(), "participle_passive", "ms"); ok {
		return agree(masculine, agreement)
	}
	return inflect(b.verb, form{tense: "participle", agreement: agreement})
}

func inflect(v verb, f form) string {
	class := classes[v.class]
	switch f.tense {
	case "preterite":
		return spell(v, class.preterite[f.person])
	case "future":
		return spell(v, class.future[f.person])
	case "subjunctive":
		return spell(v, class.subjunctive[f.person])
	case "imperative":
		return spell(v, class.imperative[f.person/3])
	case "gerund":
		return spell(v, class.gerund)
	}
	return agree(spell(v, class.participle+"o"), f.agreement)
}

// agree inflects a masculine singular participle.
func agree(participle, agreement string) string {
	stem, ok := strings.CutSuffix(participle, "o")
	if !ok {
		return participle
	}
	return stem + map[string]string{"ms": "o", "fs": "a", "mp": "os", "fp": "as"}[agreement]
}

// spell joins stem and ending, keeping the sound of the last consonant of the stem.
func spell(v verb, ending string) string {
	stem := v.stem
	replace := func(old, new string) {
		if s, ok := strings.CutSuffix(stem, old); ok {
			stem = s + new
		}
	}
	switch {
	case v.class == "ar" && strings.HasPrefix(ending, "e"):
		switch {
		case strings.HasSuffix(stem, "c"):
			replace("c", "qu")
		case strings.HasSuffix(stem, "ç"):
			replace("ç", "c")
		case strings.HasSuffix(stem, "g"):
			replace("g", "gu")
		}
	case (v.class == "er" || v.class == "ir") && (strings.HasPrefix(ending, "a") || strings.HasPrefix(ending, "o")):
		switch {
		case strings.HasSuffix(stem, "gu"):
			replace("gu", "g")
		case strings.HasSuffix(stem, "g"):
			replace("g", "j")
		case strings.HasSuffix(stem, "c"):
			replace("c", "ç")
		}
	}
	return stem + ending
}
