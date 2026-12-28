package portuguese

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/bible"
)

const omit = "-"

// pluralEndingRules are the regular endings of the plural, tried in order.
var pluralEndingRules = [][2]string{{"ão", "ões"}, {"m", "ns"}, {"al", "ais"}, {"el", "éis"}, {"ol", "óis"}, {"il", "is"}}

func (t Tables) plural(text string) string {
	first, rest, hasRest := strings.Cut(text, " ")
	if hasRest {
		rest = " " + rest
	}
	if p, ok := t.plurals[first]; ok {
		return p + rest
	}
	for _, rule := range pluralEndingRules {
		if stem, ok := strings.CutSuffix(first, rule[0]); ok {
			return stem + rule[1] + rest
		}
	}
	switch {
	case strings.HasSuffix(first, "s"):
		return text
	case strings.HasSuffix(first, "r"), strings.HasSuffix(first, "z"):
		return first + "es" + rest
	}
	return first + "s" + rest
}

// inflect agrees a word such as an article or an adjective with a gender and number, such as "fp".
func (t Tables) inflect(text, agreement string) string {
	if i, ok := t.inflections[text]; ok {
		if form := i.forms[agreement]; form != "" {
			return form
		}
	}
	if strings.HasPrefix(agreement, "f") {
		if stem, ok := strings.CutSuffix(text, "o"); ok {
			text = stem + "a"
		} else if stem, ok := strings.CutSuffix(text, "ste"); ok {
			text = stem + "sta"
		}
	}
	if strings.HasSuffix(agreement, "p") {
		text = t.plural(text)
	}
	return text
}

// classOf is the class of a word of the tables, such as an article, in any of its forms.
func (t Tables) classOf(text string) string { return t.inflections[text].class }

// inflectListed agrees only the words of the tables. The others, such as "dele", are written as they are: they
// agree with something else in the phrase.
func (t Tables) inflectListed(text, agreement string) string {
	if t.classOf(text) == "" {
		return text
	}
	return t.inflect(text, agreement)
}

type morphology struct{ class, gender, number string }

// parseNominal reads the gender and number of nouns, adjectives and pronominal suffixes.
func parseNominal(morph string) morphology {
	if len(morph) < 4 || !strings.ContainsAny(morph[:1], "NASP") {
		return morphology{}
	}
	m := morphology{class: morph[:1], gender: "m", number: "s"}
	g, n := morph[2], morph[3]
	if m.class == "S" || m.class == "P" {
		if len(morph) < 5 {
			return morphology{}
		}
		g, n = morph[3], morph[4]
	}
	if g == 'f' {
		m.gender = "f"
	}
	if n == 'p' || n == 'd' {
		m.number = "p"
	}
	return m
}

func isArticle(s bible.Segment) bool { return s.Morph == "Td" }

func isNoun(s bible.Segment) bool {
	return strings.HasPrefix(s.Morph, "Nc") || strings.HasPrefix(s.Morph, "Ng")
}

func translated(s bible.Segment) bool { return s.Translation != "" && s.Translation != omit }

func capitalized(word string) bool {
	first, _ := utf8.DecodeRuneInString(word)
	return unicode.IsUpper(first)
}

func verse(ref string) string {
	parts := strings.Split(ref, ".")
	return strings.Join(parts[:min(3, len(parts))], ".")
}

func word(ref string) string {
	parts := strings.Split(ref, ".")
	return strings.Join(parts[:min(4, len(parts))], ".")
}

// Agree adjusts the translations of a text to the words around them: number, gender, pronouns and contractions.
func (c *conjugator) Agree(segments []bible.Segment) {
	for start := 0; start < len(segments); {
		end := start + 1
		for end < len(segments) && verse(segments[end].Ref) == verse(segments[start].Ref) {
			end++
		}
		c.agreeVerse(segments[start:end])
		start = end
	}
}

func (c *conjugator) agreeVerse(s []bible.Segment) {
	c.pluralizeNouns(s)
	c.agreeModifiers(s)
	c.resolvePronouns(s)
	c.negateWithoutQue(s)
	c.agreeArticles(s)
	c.contract(s)
}

func (c *conjugator) pluralizeNouns(s []bible.Segment) {
	for i := range s {
		// capitalized words, such as the name of God, are plural only in the original
		if isNoun(s[i]) && translated(s[i]) && !capitalized(s[i].Translation) &&
			s[i].Translation != c.tables.particles[particleQuantifier] &&
			c.tables.countable(s[i].Translation) &&
			parseNominal(s[i].Morph).number == "p" {
			s[i].Translation = c.tables.plural(s[i].Translation)
		}
	}
}

// agreementOf is the gender and number that the segment imposes on the words around it.
func (c *conjugator) agreementOf(s bible.Segment) string {
	m := parseNominal(s.Morph)
	if m.class == "" {
		if f, ok := parseForm(s.Morph); ok && f.agreement != "" {
			return f.agreement
		}
		return "ms"
	}
	if isNoun(s) && translated(s) {
		if capitalized(s.Translation) {
			return "ms"
		}
		if !c.tables.countable(s.Translation) {
			m.number = "s"
		}
		if g := c.tables.gender(s.Translation); g != "" {
			return g + m.number
		}
	}
	return m.gender + m.number
}

// nounNear looks for a noun before or after the position, skipping articles.
func nounNear(s []bible.Segment, i, step int) (bible.Segment, bool) {
	for j := i + step; j >= 0 && j < len(s); j += step {
		if isArticle(s[j]) {
			continue
		}
		return s[j], isNoun(s[j])
	}
	return bible.Segment{}, false
}

func (c *conjugator) agreeModifiers(s []bible.Segment) {
	quantifier := c.tables.particles[particleQuantifier]
	for i := range s {
		if !translated(s[i]) {
			continue
		}
		switch {
		case quantifier != "" && s[i].Translation == quantifier:
			if i+1 < len(s) && s[i+1].Translation == c.tables.particles[particleRelative] {
				s[i].Translation = c.tables.particles[particleQuantifierAbstract]
			} else if noun, ok := nounNear(s, i, 1); ok {
				s[i].Translation = c.tables.inflect(quantifier, c.agreementOf(noun))
			}
		case strings.HasPrefix(s[i].Morph, "Ac"):
			noun, ok := nounNear(s, i, 1)
			if !ok {
				noun, ok = nounNear(s, i, -1)
			}
			// only the numerals of the tables have a feminine of their own
			if ok && c.tables.classOf(s[i].Translation) != "" {
				s[i].Translation = c.tables.inflect(s[i].Translation, c.agreementOf(noun))
			}
		case strings.HasPrefix(s[i].Morph, "A"), c.tables.classOf(s[i].Translation) == classDemonstrative:
			if noun, ok := nounNear(s, i, -1); ok {
				s[i].Translation = c.tables.inflect(s[i].Translation, c.agreementOf(noun))
			} else if m := parseNominal(s[i].Morph); m.class == "A" {
				s[i].Translation = c.tables.inflect(s[i].Translation, m.gender+m.number)
			}
		}
	}
}

// personOf is how a pronominal suffix names its row in the table: the gender tells the third persons apart.
func personOf(morph string) string {
	person, gender, number := morph[2:3], morph[3:4], morph[4:5]
	if number != "s" {
		number = "p"
	}
	if person != "3" {
		return person + number
	}
	if gender != "f" {
		gender = "m"
	}
	return person + gender + number
}

// resolvePronouns writes a pronominal suffix according to what it is attached to.
func (c *conjugator) resolvePronouns(s []bible.Segment) {
	for i := 1; i < len(s); i++ {
		if !strings.HasPrefix(s[i].Morph, "Sp") || len(s[i].Morph) < 5 || !translated(s[i]) ||
			word(s[i].Ref) != word(s[i-1].Ref) {
			continue
		}
		person := personOf(s[i].Morph)
		pronoun, ok := c.tables.pronouns[person]
		if !ok {
			continue
		}
		host := &s[i-1]
		switch {
		case isNoun(*host) || strings.HasPrefix(host.Morph, "A"):
			s[i].Translation = c.tables.inflectListed(pronoun.possessive, c.agreementOf(*host))
		case strings.HasPrefix(host.Morph, "R"):
			// a preposition and the pronoun may be a single word, such as "comigo"
			if pronoun.comitative != "" && host.Translation == c.tables.particles[particleComitative] {
				host.Translation, s[i].Translation = omit, pronoun.comitative
			} else {
				s[i].Translation = pronoun.oblique
			}
		case strings.HasPrefix(host.Morph, "V"):
			if pronoun.enclitic != "" && translated(*host) {
				host.Translation += "-" + pronoun.enclitic
				s[i].Translation = omit
			} else {
				s[i].Translation = pronoun.oblique
			}
		}
	}
}

// negateWithoutQue writes the prohibition "não temas", without the particle of the subjunctive.
func (c *conjugator) negateWithoutQue(s []bible.Segment) {
	subjunctive := c.tables.particles[particleSubjunctive]
	if subjunctive == "" {
		return
	}
	for i := 1; i < len(s); i++ {
		if s[i-1].Morph == "Tn" && strings.HasPrefix(s[i].Morph, "V") {
			s[i].Translation = strings.TrimPrefix(s[i].Translation, subjunctive+" ")
		}
	}
}

func (c *conjugator) agreeArticles(s []bible.Segment) {
	for i := 0; i+1 < len(s); i++ {
		if !isArticle(s[i]) || c.tables.classOf(s[i].Translation) != classArticle {
			continue
		}
		next := s[i+1]
		// a demonstrative already determines the noun
		if translated(next) && c.tables.classOf(next.Translation) == classDemonstrative {
			s[i].Translation = omit
			continue
		}
		s[i].Translation = c.tables.inflect(s[i].Translation, c.agreementOf(next))
	}
}

func (c *conjugator) contract(s []bible.Segment) {
	for i := 0; i+1 < len(s); i++ {
		if contracted, ok := c.tables.contractions[s[i].Translation][s[i+1].Translation]; ok {
			s[i].Translation, s[i+1].Translation = omit, contracted
		}
	}
}
