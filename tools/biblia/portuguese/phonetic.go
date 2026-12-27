package portuguese

import (
	"strings"
	"unicode/utf8"

	"github.com/mniak/biblia/tools/biblia/hebrew"
)

type phoneticTransliterator struct{}

// PhoneticTransliterator spells Hebrew so that reading it as Portuguese sounds close to the original.
// See docs/transliteration.md.
func PhoneticTransliterator() *phoneticTransliterator {
	return &phoneticTransliterator{}
}

func (t *phoneticTransliterator) TransliterateWord(word string) string {
	return t.TransliterateChunk([]string{word}, 0, 1)
}

func (t *phoneticTransliterator) TransliterateChunk(segments []string, from, to int) string {
	return hebrew.Spell(hebrew.Chunk(hebrew.Analyze(segments), from, to), spellPhonetic)
}

// lightR is a soft "r" where Portuguese would read a strong one.
const lightR = "ṙ"

var phoneticConsonants = map[rune]string{
	'א': "", 'ב': "v", 'ג': "g", 'ד': "d", 'ה': "h", 'ו': "v", 'ז': "z", 'ט': "t", 'י': "i", 'ל': "l", 'מ': "m",
	'ם': "m", 'נ': "n", 'ן': "n", 'ס': "s", 'ע': "", 'פ': "f", 'ף': "f", 'צ': "ts", 'ץ': "ts", 'ק': "k",
	'ר': "r", 'ש': "ch", 'ת': "t",
}

var phoneticHard = map[rune]string{'ב': "b", 'כ': "k", 'ך': "k", 'פ': "p", 'ף': "p"}

var phoneticVowels = map[rune]string{
	hebrew.HATAF_SEGOL: "e", hebrew.HATAF_PATAH: "a", hebrew.HATAF_QAMATS: "o", hebrew.HIRIK: "i",
	hebrew.TSERE: "e", hebrew.SEGOL: "e", hebrew.PATAH: "a", hebrew.QAMATS: "a", hebrew.HOLAM: "o",
	hebrew.QUBUTS: "u", hebrew.QAMATS_QATAN: "o",
}

var stressMarks = map[string]string{"a": "á", "e": "é", "i": "í", "o": "ô", "u": "ú"}

type sound struct {
	consonant string
	vowel     string
	// before is a vowel pronounced before the consonant
	before   string
	stressed bool
}

func spellPhonetic(word []hebrew.Letter) string {
	var sounds []sound
	vowel := func(v string, stressed bool) {
		sounds = append(sounds, sound{vowel: v, stressed: stressed})
	}
	for i, l := range word {
		switch {
		case l.Shureq():
			vowel("u", l.Stressed)
			continue
		case l.HolamVav():
			vowel("o", l.Stressed)
			continue
		case l.Mater:
			continue
		}
		s := sound{consonant: phoneticConsonants[l.Consonant], stressed: l.Stressed}
		if hard, ok := phoneticHard[l.Consonant]; ok && l.Dagesh {
			s.consonant = hard
		} else if l.Consonant == 'ח' || l.Consonant == 'כ' || l.Consonant == 'ך' {
			// the aspirated sound is spelled according to its position, below
			s.consonant = "rr"
		}
		if l.Consonant == 'ש' && l.Sin {
			s.consonant = "s"
		}
		var v strings.Builder
		for _, r := range l.Vowels {
			if r == hebrew.SHEVA && (l.VocalSheva || i == 0 && len(word) > 1) {
				v.WriteString("e")
			}
			v.WriteString(phoneticVowels[r])
		}
		if l.Furtive {
			s.before = v.String()
		} else {
			s.vowel = v.String()
		}
		sounds = append(sounds, s)
	}

	syllables := 0
	for _, s := range sounds {
		if s.vowel != "" {
			syllables++
		}
		if s.before != "" {
			syllables++
		}
	}

	var out string
	for _, s := range sounds {
		// a furtive patah is never the stressed vowel
		out += s.before
		// "yi" sounds as a single "i"
		if s.consonant == "i" && strings.HasPrefix(s.vowel, "i") {
			s.consonant = ""
		}
		previous, _ := utf8.DecodeLastRuneInString(out)
		afterVowel := strings.ContainsRune("aeiouáéíôú", previous)
		switch s.consonant {
		case "rr":
			if out == "" {
				s.consonant = "r"
			}
		case "r":
			if out == "" || strings.ContainsRune("nlszhr", previous) {
				s.consonant = lightR
			}
		case "s":
			if afterVowel && s.vowel != "" {
				s.consonant = "ss"
			}
		case "h":
			// "nh" and "lh" are single sounds in Portuguese
			if previous == 'n' || previous == 'l' {
				s.consonant = "-h"
			}
		case "g":
			if strings.HasPrefix(s.vowel, "e") || strings.HasPrefix(s.vowel, "i") {
				s.consonant = "gu"
			}
		}
		out += s.consonant

		v := s.vowel
		// in a monosyllable only "e" and "o" need the mark, to tell how open they are
		if s.stressed && v != "" && (syllables > 1 || v[0] == 'e' || v[0] == 'o') {
			v = stressMarks[v[:1]] + v[1:]
		}
		out += v
	}
	return out
}
