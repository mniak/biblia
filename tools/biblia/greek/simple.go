package greek

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	roughBreathing = '\u0314'
	diaeresis      = '\u0308'
)

type simpleTransliterator struct{}

func SimpleTransliterator() *simpleTransliterator {
	return &simpleTransliterator{}
}

type letter struct {
	base      rune
	rough     bool
	diaeresis bool
}

func (t simpleTransliterator) TransliterateWord(word string) string {
	letters := splitLetters(word)

	var b strings.Builder
	for i := 0; i < len(letters); i++ {
		current := letters[i]
		if str, ok := punctuationTable[current.base]; ok {
			b.WriteString(str)
			continue
		}
		str := simpleTable[current.base]
		rough := current.rough

		if i+1 < len(letters) && isDiphthong(current, letters[i+1]) {
			next := letters[i+1]
			if unicode.ToLower(next.base) == 'υ' {
				str += "u"
			} else {
				str += simpleTable[next.base]
			}
			rough = rough || next.rough
			i++
		}

		switch {
		case !rough:
		case unicode.ToLower(current.base) == 'ρ':
			str += "h"
		case unicode.IsUpper(current.base):
			str = "H" + strings.ToLower(str)
		default:
			str = "h" + str
		}
		b.WriteString(str)
	}
	return b.String()
}

// splitLetters drops any rune missing from both punctuationTable and simpleTable
func splitLetters(word string) []letter {
	var letters []letter
	for _, r := range norm.NFD.String(word) {
		_, isLetter := simpleTable[r]
		_, isPunctuation := punctuationTable[r]
		if isLetter || isPunctuation {
			letters = append(letters, letter{base: r})
			continue
		}
		if len(letters) == 0 {
			continue
		}
		switch r {
		case roughBreathing:
			letters[len(letters)-1].rough = true
		case diaeresis:
			letters[len(letters)-1].diaeresis = true
		}
	}
	return letters
}

func isDiphthong(first, second letter) bool {
	if second.diaeresis {
		return false
	}
	a, b := unicode.ToLower(first.base), unicode.ToLower(second.base)
	switch b {
	case 'ι':
		return strings.ContainsRune("αεουη", a) && !first.rough
	case 'υ':
		return strings.ContainsRune("αεοη", a) && !first.rough
	}
	return false
}

// NFD turns the Greek ano teleia and question mark into '·' and ';'
var punctuationTable = map[rune]string{
	',': ",",
	'.': ".",
	';': "?",
	'·': ";",
	'’': "’",
}

var simpleTable = map[rune]string{
	'Α': "A", 'α': "a",
	'Β': "B", 'β': "b",
	'Γ': "G", 'γ': "g",
	'Δ': "D", 'δ': "d",
	'Ε': "E", 'ε': "e",
	'Ζ': "Z", 'ζ': "z",
	'Η': "E", 'η': "e",
	'Θ': "Th", 'θ': "th",
	'Ι': "I", 'ι': "i",
	'Κ': "K", 'κ': "k",
	'Λ': "L", 'λ': "l",
	'Μ': "M", 'μ': "m",
	'Ν': "N", 'ν': "n",
	'Ξ': "X", 'ξ': "x",
	'Ο': "O", 'ο': "o",
	'Π': "P", 'π': "p",
	'Ρ': "R", 'ρ': "r",
	'Σ': "S", 'σ': "s", 'ς': "s",
	'Τ': "T", 'τ': "t",
	'Υ': "Y", 'υ': "y",
	'Φ': "F", 'φ': "f",
	'Χ': "Ch", 'χ': "ch",
	'Ψ': "Ps", 'ψ': "ps",
	'Ω': "O", 'ω': "o",
}
