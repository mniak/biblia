package portuguese

import (
	"strconv"
	"strings"
)

type conjugator struct{}

// Conjugator inflects a Portuguese infinitive following the morphology of a Hebrew verb, by regular rules.
func Conjugator() *conjugator {
	return &conjugator{}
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

// Conjugate returns false when the base is not an infinitive or the morphology is not of a verb.
func (c *conjugator) Conjugate(base, morph string) (string, bool) {
	f, ok := parseForm(morph)
	if !ok {
		return "", false
	}
	first, rest, hasRest := strings.Cut(base, " ")
	if hasRest {
		rest = " " + rest
	}
	infinitive, reflexive := strings.CutSuffix(first, "-se")
	v, err := parse(infinitive)
	if err != nil {
		return "", false
	}
	if f.tense == "infinitive" {
		return base, true
	}

	word := c.word(v, f)
	if reflexive {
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
	return word + rest, true
}

func (c *conjugator) word(v verb, f form) string {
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
