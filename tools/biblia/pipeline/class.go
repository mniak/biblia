package pipeline

import "strings"

const (
	ClassNoun      = "noun"
	ClassName      = "name"
	ClassAdjective = "adjective"
	ClassVerb      = "verb"
	ClassParticle  = "particle"
)

// hebrewStems maps the stem letter of the OSHM morphology codes to the stem name.
var hebrewStems = map[byte]string{
	'q': "qal", 'N': "niphal", 'p': "piel", 'P': "pual", 'h': "hiphil", 'H': "hophal", 't': "hithpael",
	'Q': "qal_passive", 'o': "polel", 'O': "polal", 'r': "hithpolel", 'm': "poel", 'M': "poal",
	'k': "palel", 'K': "pulal", 'i': "pilel", 'l': "pilpel", 'L': "polpal", 'f': "hithpalpel",
	'D': "nithpael", 'j': "pealal", 'u': "hothpaal", 'c': "tiphil", 'v': "hishtaphel", 'z': "hithpoel",
}

// classify returns the word class of a morphology code and, for Hebrew verbs, the stem.
func classify(lang, morph string) (class, stem string) {
	if lang == "G" {
		return classifyGreek(morph), ""
	}
	switch {
	case strings.HasPrefix(morph, "Np"):
		return ClassName, ""
	case strings.HasPrefix(morph, "N"):
		return ClassNoun, ""
	case strings.HasPrefix(morph, "A"):
		return ClassAdjective, ""
	case strings.HasPrefix(morph, "V"):
		// Aramaic stems use the same letters with other meanings
		if lang != "A" && len(morph) > 1 {
			stem = hebrewStems[morph[1]]
		}
		return ClassVerb, stem
	}
	return ClassParticle, ""
}

// classifyGreek reads Robinson's parsing codes, which only tell the indeclinable proper names apart.
func classifyGreek(morph string) string {
	switch {
	case morph == "N-PRI":
		return ClassName
	case strings.HasPrefix(morph, "N-"):
		return ClassNoun
	case strings.HasPrefix(morph, "A-"):
		return ClassAdjective
	case strings.HasPrefix(morph, "V-"):
		return ClassVerb
	}
	return ClassParticle
}

const (
	Hebrew  = "hebrew"
	Aramaic = "aramaic"
	Greek   = "greek"
)

// Languages are the original languages, each with a glossary of its own.
var Languages = []string{Hebrew, Aramaic, Greek}

// Language returns the original language of the token.
func (t Token) Language() string {
	switch t.Lang {
	case "A":
		return Aramaic
	case "G":
		return Greek
	}
	return Hebrew
}

type glossaryKey struct{ lemma, class, stem string }

func (e GlossaryEntry) key() glossaryKey { return glossaryKey{e.Lemma, e.Class, e.Stem} }

func (t Token) key() glossaryKey {
	class, stem := classify(t.Lang, t.Morph)
	return glossaryKey{t.Lemma, class, stem}
}
