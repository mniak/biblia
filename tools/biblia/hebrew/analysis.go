package hebrew

import (
	"slices"
	"strings"
)

// Letter is a consonant with its points, already interpreted within its word.
type Letter struct {
	Consonant rune
	Segment   int
	// Vowels has more than one item only in forms such as Jerusalem, where a consonant was not written.
	Vowels []rune
	Dagesh bool
	Forte  bool
	Sin    bool
	// Mater is a letter that only helps to write the previous vowel, or is not pronounced at all.
	Mater bool
	// VocalSheva is set only when the sheva of this letter is pronounced.
	VocalSheva bool
	// Furtive is the patah pronounced before a final guttural.
	Furtive  bool
	Stressed bool
	// Maqaf is set on the last letter before a maqaf.
	Maqaf bool

	meteg   bool
	accents []rune
}

func (l *Letter) has(vowel rune) bool { return slices.Contains(l.Vowels, vowel) }

func (l *Letter) voweled() bool { return len(l.Vowels) > 0 && !l.has(SHEVA) }

// Shureq is a vav that is itself the vowel u.
func (l *Letter) Shureq() bool { return l.Consonant == 'ו' && l.Mater && l.Dagesh }

// HolamVav is a vav that is itself the vowel o.
func (l *Letter) HolamVav() bool { return l.Consonant == 'ו' && l.Mater && l.has(HOLAM) }

// Analyze reads a word split in segments, such as prefix, stem and suffix.
func Analyze(segments []string) []Letter {
	var letters []Letter
	start := 0
	for i, segment := range segments {
		for _, r := range segment {
			var last *Letter
			if len(letters) > start {
				last = &letters[len(letters)-1]
			}
			switch {
			case r >= 'א' && r <= 'ת':
				letters = append(letters, Letter{Consonant: r, Segment: i})
			case r == MAQAF && last != nil:
				last.Maqaf = true
				analyzeWord(letters[start:])
				start = len(letters)
			case last == nil:
			case r >= '\u05b0' && r <= HOLAM || r == QUBUTS || r == QAMATS_QATAN:
				last.Vowels = append(last.Vowels, r)
			case r == HOLAM_VAV:
				last.Vowels = append(last.Vowels, HOLAM)
			case r == DAGESH:
				last.Dagesh = true
			case r == SIN_DOT:
				last.Sin = true
			case r == METEG:
				last.meteg = true
			case r >= '\u0591' && r <= '\u05ae':
				last.accents = append(last.accents, r)
			}
		}
	}
	analyzeWord(letters[start:])
	return letters
}

func analyzeWord(word []Letter) {
	if len(word) == 0 {
		return
	}
	orderVowels(word)
	findMaters(word)
	stress, fromMeteg := findStress(word)
	findDageshForte(word)
	findQamatsQatan(word, stress)
	findShevas(word, stress)
	// Hebrew stresses one of the last two syllables, so a meteg further back is a secondary stress
	if fromMeteg && stress >= 0 && syllablesAfter(word, stress) > 1 {
		word[stress].Stressed = false
	}

	last := &word[len(word)-1]
	if len(word) > 1 && last.has(PATAH) && (last.Consonant == 'ח' || last.Consonant == 'ע' || last.Consonant == 'ה' && last.Dagesh) {
		if previous := vowelBefore(word, len(word)-1); previous != PATAH && previous != QAMATS {
			last.Furtive = true
		}
	}
}

// orderVowels undoes the Unicode order of Jerusalem, whose hiriq is pronounced after the other vowel.
func orderVowels(word []Letter) {
	for _, l := range word {
		if len(l.Vowels) == 2 && l.Vowels[0] == HIRIK {
			l.Vowels[0], l.Vowels[1] = l.Vowels[1], l.Vowels[0]
		}
	}
}

func findMaters(word []Letter) {
	for i := 1; i < len(word); i++ {
		l, previous := &word[i], &word[i-1]
		final := i == len(word)-1
		switch l.Consonant {
		case 'ו':
			switch {
			case len(previous.Vowels) == 0 && l.Dagesh && len(l.Vowels) == 0:
				l.Mater = true
			case len(previous.Vowels) == 0 && l.has(HOLAM) && !l.Dagesh:
				l.Mater = true
			case previous.has(HOLAM) && len(l.Vowels) == 0 && !l.Dagesh:
				l.Mater = true
			}
		case 'י':
			if len(l.Vowels) > 0 || l.Dagesh {
				continue
			}
			beforeFinalVav := i == len(word)-2 && word[i+1].Consonant == 'ו' && len(word[i+1].Vowels) == 0 && !word[i+1].Dagesh
			l.Mater = previous.has(HIRIK) || previous.has(TSERE) || previous.has(SEGOL) ||
				previous.has(QAMATS) && beforeFinalVav
		case 'ה':
			l.Mater = final && len(l.Vowels) == 0 && !l.Dagesh
		case 'א':
			l.Mater = len(l.Vowels) == 0
		}
	}
	// the conjunction "u" is written as a vav that opens the word
	if first := &word[0]; first.Consonant == 'ו' && first.Dagesh && len(first.Vowels) == 0 {
		first.Mater = true
	}
}

// vowelBefore returns the vowel sounding right before the letter at i.
func vowelBefore(word []Letter, i int) rune {
	for j := i - 1; j >= 0; j-- {
		switch l := &word[j]; {
		case l.Shureq():
			return QUBUTS
		case l.HolamVav():
			return HOLAM
		case l.Mater:
			continue
		case len(l.Vowels) > 0:
			return l.Vowels[len(l.Vowels)-1]
		default:
			return 0
		}
	}
	return 0
}

// vowelIndex returns the letter carrying the syllable of the letter at i.
func vowelIndex(word []Letter, i int) int {
	for j := i; j >= 0; j-- {
		if l := &word[j]; l.Shureq() || l.voweled() {
			return j
		}
	}
	return -1
}

// prepositive and postpositive accents are written at an end of the word, not on the stressed syllable
var displacedAccents = map[rune]bool{
	'\u0592': true, '\u0599': true, '\u059a': true, '\u05a0': true, '\u05a9': true, '\u05ad': true, '\u05ae': true,
}

func syllablesAfter(word []Letter, i int) int {
	count := 0
	for _, l := range word[i+1:] {
		if l.Shureq() || l.HolamVav() || l.voweled() || l.VocalSheva {
			count++
		}
	}
	return count
}

// findStress marks the stressed letter and returns its index, or -1 when the word has no accent,
// telling whether it was guessed from a meteg.
func findStress(word []Letter) (int, bool) {
	stress, meteg, displaced := -1, -1, map[rune][]int{}
	for i, l := range word {
		for _, a := range l.accents {
			if displacedAccents[a] {
				displaced[a] = append(displaced[a], i)
			} else {
				stress = i
			}
		}
		if l.meteg {
			meteg = i
		}
	}
	if stress < 0 {
		for _, positions := range displaced {
			// a repeated accent has its first copy on the stressed syllable
			if len(positions) > 1 {
				stress = positions[0]
			} else {
				stress = len(word) - 1
			}
		}
	}
	fromMeteg := stress < 0 && meteg >= 0
	if stress < 0 {
		// the silluq of the last word of a verse is written as a meteg
		stress = meteg
	}
	if stress < 0 {
		return -1, false
	}
	// an accent on a consonant belongs to the vowel written by the vav that follows it
	if next := stress + 1; !word[stress].voweled() && next < len(word) && (word[next].Shureq() || word[next].HolamVav()) {
		stress = next
	} else {
		stress = vowelIndex(word, stress)
	}
	if stress >= 0 {
		word[stress].Stressed = true
	}
	return stress, fromMeteg
}

func findDageshForte(word []Letter) {
	for i := 1; i < len(word); i++ {
		l := &word[i]
		if !l.Dagesh || l.Mater || l.Consonant == 'ה' {
			continue
		}
		previous := vowelBefore(word, i)
		l.Forte = previous != 0 && previous != SHEVA
	}
}

func findQamatsQatan(word []Letter, stress int) {
	if len(word) == 2 && word[0].Consonant == 'כ' && word[1].Consonant == 'ל' && word[0].has(QAMATS) {
		word[0].Vowels = []rune{QAMATS_QATAN}
		return
	}
	for i := 0; i < len(word)-1; i++ {
		l, next := &word[i], &word[i+1]
		if !l.has(QAMATS) || l.meteg || len(l.accents) > 0 || i == stress || next.Mater {
			continue
		}
		closedBySheva := next.has(SHEVA) && i+2 < len(word) && next.Consonant != word[i+2].Consonant
		closedAtEnd := i+1 == len(word)-1 && len(next.Vowels) == 0 && stress >= 0 && stress < i
		if closedBySheva || closedAtEnd || next.Forte && stress >= 0 || next.has(HATAF_QAMATS) {
			l.Vowels = []rune{QAMATS_QATAN}
		}
	}
}

func findShevas(word []Letter, stress int) {
	for i := range word {
		l := &word[i]
		if !l.has(SHEVA) {
			continue
		}
		last := len(word) - 1
		switch {
		case i == 0:
			l.VocalSheva = true
		case i == last || i == last-1 && (word[last].has(SHEVA) || len(word[last].Vowels) == 0 && word[last].Dagesh):
		case word[i-1].has(SHEVA) && !word[i-1].VocalSheva:
			l.VocalSheva = true
		case l.Forte || l.Consonant == word[i+1].Consonant:
			l.VocalSheva = true
		default:
			l.VocalSheva = followsLongVowel(word, i, stress)
		}
	}
}

func followsLongVowel(word []Letter, i, stress int) bool {
	j := vowelIndex(word, i-1)
	if j < 0 || j == stress {
		return false
	}
	l := &word[j]
	switch {
	case l.Shureq():
		return j > 0
	case l.has(TSERE), l.has(HOLAM), l.has(QAMATS):
		return true
	case l.has(HIRIK):
		return j+1 < i && word[j+1].Consonant == 'י' && word[j+1].Mater
	}
	return false
}

// Chunk returns the letters of the segments from "from" up to, but not including, "to".
func Chunk(letters []Letter, from, to int) []Letter {
	var chunk []Letter
	for _, l := range letters {
		if l.Segment >= from && l.Segment < to {
			chunk = append(chunk, l)
		}
	}
	// a yod that only lengthened the vowel of a prefix is read again when the prefix is left out
	if from > 0 && len(chunk) > 1 && chunk[0].Consonant == 'י' && chunk[0].Mater {
		chunk[0].Mater, chunk[0].Vowels, chunk[0].VocalSheva = false, []rune{SHEVA}, true
	}
	return chunk
}

// Spell writes each word of a chunk, keeping the maqaf as a hyphen.
func Spell(chunk []Letter, spell func(word []Letter) string) string {
	var b strings.Builder
	start := 0
	for i, l := range chunk {
		if l.Maqaf || i == len(chunk)-1 {
			b.WriteString(spell(chunk[start : i+1]))
			if l.Maqaf && i < len(chunk)-1 {
				b.WriteString("-")
			}
			start = i + 1
		}
	}
	return b.String()
}
