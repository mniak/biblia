package hebrew

import "strings"

type academicTransliterator struct{}

// AcademicTransliterator follows the academic style of the SBL Handbook of Style.
func AcademicTransliterator() *academicTransliterator {
	return &academicTransliterator{}
}

func (t *academicTransliterator) TransliterateWord(word string) string {
	return t.TransliterateChunk([]string{word}, 0, 1)
}

func (t *academicTransliterator) TransliterateChunk(segments []string, from, to int) string {
	return Spell(Chunk(Analyze(segments), from, to), spellAcademic)
}

var academicConsonants = map[rune]string{
	'א': "ʾ", 'ב': "ḇ", 'ג': "ḡ", 'ד': "ḏ", 'ה': "h", 'ו': "w", 'ז': "z", 'ח': "ḥ", 'ט': "ṭ", 'י': "y",
	'כ': "ḵ", 'ך': "ḵ", 'ל': "l", 'מ': "m", 'ם': "m", 'נ': "n", 'ן': "n", 'ס': "s", 'ע': "ʿ", 'פ': "p̄",
	'ף': "p̄", 'צ': "ṣ", 'ץ': "ṣ", 'ק': "q", 'ר': "r", 'ש': "š", 'ת': "ṯ",
}

var academicHard = map[rune]string{'ב': "b", 'ג': "g", 'ד': "d", 'כ': "k", 'ך': "k", 'פ': "p", 'ף': "p", 'ת': "t"}

var academicVowels = map[rune]string{
	SHEVA: "", HATAF_SEGOL: "ĕ", HATAF_PATAH: "ă", HATAF_QAMATS: "ŏ", HIRIK: "i", TSERE: "ē", SEGOL: "e",
	PATAH: "a", QAMATS: "ā", HOLAM: "ō", QUBUTS: "u", QAMATS_QATAN: "o",
}

// long vowels written with the help of a yod or a final he
var academicFull = map[string]map[rune]string{
	"י": {HIRIK: "î", TSERE: "ê", SEGOL: "ê"},
	"ה": {QAMATS: "â", TSERE: "ê", SEGOL: "ê", HOLAM: "ô"},
}

func spellAcademic(word []Letter) string {
	var b strings.Builder
	for i, l := range word {
		switch {
		case l.Shureq():
			b.WriteString("û")
			continue
		case l.HolamVav():
			b.WriteString("ô")
			continue
		case l.Mater && l.Consonant != 'א':
			// already written by the previous vowel, except for the yod of the suffix "āyw"
			if l.Consonant == 'י' && i > 0 && word[i-1].has(QAMATS) {
				b.WriteString("y")
			}
			continue
		}

		consonant := academicConsonants[l.Consonant]
		if hard, ok := academicHard[l.Consonant]; ok && l.Dagesh {
			consonant = hard
		}
		if l.Consonant == 'ש' && l.Sin {
			consonant = "ś"
		}
		// the first letter of a segment read on its own is not written twice
		if l.Forte && i > 0 {
			consonant += consonant
		}
		if l.Furtive {
			b.WriteString("a" + consonant)
			continue
		}
		b.WriteString(consonant)

		for j, v := range l.Vowels {
			vowel := academicVowels[v]
			if v == SHEVA && l.VocalSheva {
				vowel = "ə"
			}
			if i+1 < len(word) && j == len(l.Vowels)-1 {
				next := word[i+1]
				if full, ok := academicFull[string(next.Consonant)][v]; ok && next.Mater {
					vowel = full
				}
				// the holam of a vav that follows is written by the vav
				if v == HOLAM && next.Consonant == 'ו' && next.Mater {
					vowel = "ô"
					word[i+1].Vowels = nil
				}
			}
			b.WriteString(vowel)
		}
	}
	return b.String()
}
