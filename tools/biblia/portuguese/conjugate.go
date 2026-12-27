package portuguese

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mniak/biblia/tools/biblia/bible"
)

type slot struct{ verb, tense, person string }

type conjugator struct {
	exceptions map[slot]string
}

var personNames = [6]string{"1s", "2s", "3s", "1p", "2p", "3p"}

var exceptionPersons = map[string][]string{
	"preterite": personNames[:], "future": personNames[:], "subjunctive": personNames[:],
	"imperative": {"2s", "2p"}, "gerund": {""}, "participle": {"ms", "fs", "mp", "fp"},
}

// Conjugator inflects a Portuguese infinitive following the morphology of a Hebrew verb, by regular rules
// unless there is an exception for the form.
func Conjugator(exceptions ...bible.VerbException) (*conjugator, error) {
	c := &conjugator{exceptions: map[slot]string{}}
	for _, e := range exceptions {
		persons, ok := exceptionPersons[e.Tense]
		switch {
		case !ok:
			return nil, fmt.Errorf("verb %q: unknown tense %q", e.Verb, e.Tense)
		case !slices.Contains(persons, e.Person):
			return nil, fmt.Errorf("verb %q: invalid person %q for the tense %q", e.Verb, e.Person, e.Tense)
		}
		key := slot{e.Verb, e.Tense, e.Person}
		if _, duplicated := c.exceptions[key]; duplicated {
			return nil, fmt.Errorf("verb %q: %s %s is filled twice", e.Verb, e.Tense, e.Person)
		}
		if e.Translated != "" {
			c.exceptions[key] = e.Translated
		}
	}
	return c, nil
}

var tenses = map[byte]string{
	'p': "preterite", 'w': "preterite", 'i': "future", 'q': "future", 'h': "subjunctive", 'j': "subjunctive",
	'v': "imperative", 'r': "gerund", 's': "participle", 'a': "infinitive", 'c': "infinitive",
}

// form is what a morphology code asks of the Portuguese verb.
type form struct {
	tense string
	// person goes from 0 ("I") to 5 ("they")
	person int
	// agreement is the gender and number of a participle, such as "fp"
	agreement string
}

func parseForm(morph string) (form, bool) {
	if len(morph) < 3 || morph[0] != 'V' {
		return form{}, false
	}
	f := form{tense: tenses[morph[2]]}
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
	if f.tense == "infinitive" {
		return text, true
	}

	word := c.word(b.verb, f)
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
	return word + b.verb.rest, true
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
	participle := c.word(b.verb, form{tense: "participle", agreement: agreement}) + b.verb.rest
	// the passive participle of a passive stem is already passive
	if f.tense == "participle" {
		return participle, true
	}
	auxiliary, _ := c.Conjugate("ser", morph)
	return auxiliary + " " + participle, true
}

func (c *conjugator) word(v verb, f form) string {
	// "pôr" is split into "p" and the class of "or", without its accent
	infinitive := v.stem + v.class
	if infinitive == "por" {
		infinitive = "pôr"
	}
	person := ""
	switch f.tense {
	case "preterite", "future", "subjunctive", "imperative":
		person = personNames[f.person]
	case "participle":
		person = f.agreement
	}
	if word, ok := c.exceptions[slot{infinitive, f.tense, person}]; ok {
		return word
	}
	if f.tense == "participle" {
		if masculine, ok := c.exceptions[slot{infinitive, f.tense, "ms"}]; ok {
			return agree(masculine, f.agreement)
		}
	}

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
