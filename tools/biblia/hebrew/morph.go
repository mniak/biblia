package hebrew

import "strings"

const (
	commonNounPrefix = "Nc"
	suffixPrefix     = "Sp"

	nounMorphLength   = 5
	suffixMorphLength = 5

	genderIndex = 2
	numberIndex = 3
	stateIndex  = 4

	masculineMorph = 'm'
	feminineMorph  = 'f'
	commonMorph    = 'b'
	singularMorph  = 's'
	pluralMorph    = 'p'
	dualMorph      = 'd'
	constructMorph = 'c'
	absoluteMorph  = 'a'
)

type Morph struct {
	raw         string
	validNoun   bool
	validSuffix bool
	gender      byte
	number      byte
	state       byte
	person      byte
}

func ParseMorph(raw string) Morph {
	m := Morph{raw: raw}
	if parseNounMorph(&m) || parseSuffixMorph(&m) {
		return m
	}
	return m
}

func parseNounMorph(m *Morph) bool {
	if len(m.raw) != nounMorphLength || !strings.HasPrefix(m.raw, commonNounPrefix) {
		return false
	}
	gender, number, state := m.raw[genderIndex], m.raw[numberIndex], m.raw[stateIndex]
	if !strings.ContainsRune("mfb", rune(gender)) || !strings.ContainsRune("spd", rune(number)) ||
		!strings.ContainsRune("ca", rune(state)) {
		return false
	}
	m.validNoun = true
	m.gender = gender
	m.number = number
	m.state = state
	return true
}

func parseSuffixMorph(m *Morph) bool {
	if len(m.raw) != suffixMorphLength || !strings.HasPrefix(m.raw, suffixPrefix) {
		return false
	}
	person, gender, number := m.raw[2], m.raw[3], m.raw[4]
	if !strings.ContainsRune("123", rune(person)) || !strings.ContainsRune("mfc", rune(gender)) ||
		!strings.ContainsRune("sp", rune(number)) {
		return false
	}
	m.validSuffix = true
	m.person = person
	m.gender = gender
	m.number = number
	return true
}

func (m Morph) Raw() string { return m.raw }

func (m Morph) IsDefiniteArticle() bool { return m.raw == "Td" }
func (m Morph) IsConjunction() bool     { return m.raw == "C" }
func (m Morph) IsPreposition() bool     { return m.raw == "R" }

func (m Morph) IsCommonNoun() bool { return m.validNoun }
func (m Morph) IsSuffix() bool     { return m.validSuffix }
func (m Morph) IsFirstPerson() bool {
	return m.validSuffix && m.person == '1'
}
func (m Morph) IsSecondPerson() bool {
	return m.validSuffix && m.person == '2'
}
func (m Morph) IsThirdPerson() bool {
	return m.validSuffix && m.person == '3'
}
func (m Morph) IsMasculine() bool {
	return (m.validNoun || m.validSuffix) && m.gender == masculineMorph
}
func (m Morph) IsFeminine() bool { return (m.validNoun || m.validSuffix) && m.gender == feminineMorph }
func (m Morph) IsCommonGender() bool {
	return (m.validNoun || m.validSuffix) && m.gender == commonMorph
}
func (m Morph) IsSingular() bool { return (m.validNoun || m.validSuffix) && m.number == singularMorph }
func (m Morph) IsPlural() bool   { return (m.validNoun || m.validSuffix) && m.number == pluralMorph }
func (m Morph) IsDual() bool     { return m.validNoun && m.number == dualMorph }
func (m Morph) IsConstruct() bool {
	return m.validNoun && m.state == constructMorph
}
func (m Morph) IsAbsolute() bool { return m.validNoun && m.state == absoluteMorph }

func (m Morph) Number() (byte, bool) {
	return m.number, m.validNoun || m.validSuffix
}
