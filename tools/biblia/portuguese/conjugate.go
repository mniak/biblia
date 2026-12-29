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
	table           map[slot]string
	tables          Tables
	negativeJussive bool
}

func (c *conjugator) WithNegativeJussive(negativeTranslation string) *conjugator {
	contextual := *c
	contextual.negativeJussive = negativeTranslation == "não"
	return &contextual
}

var personNames = [6]string{"1s", "2s", "3s", "1p", "2p", "3p"}

// Conjugator inflects a Portuguese infinitive following the morphology of a Hebrew verb, by the rules of the
// language, which know no particular verb, unless the form is filled in the table of the verb. What is filled is written as it is.
func Conjugator(tables Tables, forms ...bible.VerbForm) (*conjugator, error) {
	c := &conjugator{table: map[slot]string{}, tables: tables}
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
	// not a Hebrew form: the translation needs it for participles used as nouns
	"present": "present",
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

// VerbTable returns the regular forms of a verb and the name that its table must have, which is the infinitive
// without the complements.
func VerbTable(text string, tables Tables) (string, []bible.VerbForm, error) {
	b, ok := tables.parseBase(text)
	if !ok {
		return "", nil, fmt.Errorf("not a Portuguese infinitive: %q", text)
	}
	name := b.tableName()
	c := &conjugator{tables: tables}
	var forms []bible.VerbForm
	for _, tableForm := range verbtable.Forms {
		for _, person := range tableForm.Persons {
			f := form{name: tableForm.Name, tense: tenses[tableForm.Name], agreement: person}
			f.person = max(slices.Index(personNames[:], person), 0)
			word := name
			if f.tense != "infinitive" {
				word = c.byRule(b, f, false)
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

type base struct {
	verb verb
	// pronoun is the one written with the infinitive of a pronominal verb, such as the "-se" of "levantar-se"
	pronoun   string
	reflexive bool
}

// pronominalSuffix is how a pronominal verb ends, from the reflexive pronoun of the third person.
func (t Tables) pronominalSuffix() string {
	if pronoun := t.pronouns[personNames[2]].reflexive; pronoun != "" {
		return "-" + pronoun
	}
	return ""
}

func (t Tables) parseBase(text string) (base, bool) {
	first, rest, hasRest := strings.Cut(text, " ")
	if hasRest {
		rest = " " + rest
	}
	infinitive, reflexive := first, false
	if suffix := t.pronominalSuffix(); suffix != "" {
		infinitive, reflexive = strings.CutSuffix(first, suffix)
	}
	v, err := parse(infinitive)
	if err != nil {
		return base{}, false
	}
	v.rest = rest
	return base{verb: v, pronoun: t.pronominalSuffix(), reflexive: reflexive}, true
}

// tableName is the verb as it names its table: the pronoun is part of it, the complements are not.
func (b base) tableName() string {
	if b.reflexive {
		return b.verb.infinitive + b.pronoun
	}
	return b.verb.infinitive
}

// Conjugate returns false when the base is not an infinitive or the morphology is not of a verb.
func (c *conjugator) Conjugate(text, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok {
		return "", false
	}
	b, ok := c.tables.parseBase(text)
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
	return c.byRule(b, f, c.negativeJussive && f.name == "jussive") + b.verb.rest, true
}

// byRule is the verb, with its pronoun, as the rules write it.
func (c *conjugator) byRule(b base, f form, omitSubjunctiveParticle bool) string {
	word := inflect(b.verb, f)
	if b.reflexive {
		pronoun := c.tables.pronouns[personNames[f.person]].reflexive
		// the gerund has no person of its own
		gerund := c.tables.pronouns[personNames[2]].reflexive
		switch f.tense {
		case "present", "preterite", "future", "subjunctive":
			word = pronoun + " " + word
		case "imperative":
			word += "-" + pronoun
		case "gerund":
			word += "-" + gerund
		}
	}
	if f.tense == "subjunctive" && !omitSubjunctiveParticle {
		if particle := c.tables.particles[particleSubjunctive]; particle != "" {
			word = particle + " " + word
		}
	}
	return word
}

// Relative is a participle that works as a noun, such as "que julga".
func (c *conjugator) Relative(text, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok || f.name != "participle_active" {
		return "", false
	}
	b, ok := c.tables.parseBase(text)
	if !ok {
		return "", false
	}
	person := 2
	if strings.HasSuffix(f.agreement, "p") {
		person = 5
	}
	word, ok := c.filled(b.tableName(), "present", personNames[person])
	if !ok {
		word = c.byRule(b, form{tense: "present", person: person}, false)
	}
	relative := c.tables.particles[particleRelative]
	if relative != "" {
		relative += " "
	}
	return relative + word + b.verb.rest, true
}

// Passive is the auxiliary of the tables in the asked form followed by the participle, which agrees with the subject.
func (c *conjugator) Passive(text, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok {
		return "", false
	}
	b, ok := c.tables.parseBase(text)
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
	auxiliary, _ := c.Conjugate(c.tables.particles[particlePassive], morph)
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
	case "present":
		return spell(v, class.present[f.person/3])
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
