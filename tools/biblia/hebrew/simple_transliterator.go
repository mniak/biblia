package hebrew

import "strings"

type simpleTransliterator struct{}

// SimpleTransliterator spells the letters plainly, telling apart only what changes the sound.
func SimpleTransliterator() *simpleTransliterator {
	return &simpleTransliterator{}
}

func (t *simpleTransliterator) TransliterateWord(word string) string {
	return t.TransliterateChunk([]string{word}, 0, 1)
}

func (t *simpleTransliterator) TransliterateChunk(segments []string, from, to int) string {
	return Spell(Chunk(Analyze(segments), from, to), spellSimple)
}

var simpleConsonants = map[rune]string{
	'א': "", 'ב': "v", 'ג': "g", 'ד': "d", 'ה': "h", 'ו': "v", 'ז': "z", 'ח': "ch", 'ט': "t", 'י': "y",
	'כ': "kh", 'ך': "kh", 'ל': "l", 'מ': "m", 'ם': "m", 'נ': "n", 'ן': "n", 'ס': "s", 'ע': "", 'פ': "f",
	'ף': "f", 'צ': "ts", 'ץ': "ts", 'ק': "q", 'ר': "r", 'ש': "sh", 'ת': "t",
}

var simpleHard = map[rune]string{'ב': "b", 'כ': "k", 'ך': "k", 'פ': "p", 'ף': "p"}

var simpleVowels = map[rune]string{
	HATAF_SEGOL: "e", HATAF_PATAH: "a", HATAF_QAMATS: "o", HIRIK: "i", TSERE: "e", SEGOL: "e", PATAH: "a",
	QAMATS: "a", HOLAM: "o", QUBUTS: "u", QAMATS_QATAN: "o",
}

func endsInVowel(s string) bool {
	return s != "" && strings.ContainsRune("aeiou", rune(s[len(s)-1]))
}

func spellSimple(word []Letter) string {
	var b strings.Builder
	for i, l := range word {
		switch {
		case l.Shureq():
			b.WriteString("u")
			continue
		case l.HolamVav():
			b.WriteString("o")
			continue
		case l.Mater:
			continue
		}
		consonant := simpleConsonants[l.Consonant]
		if hard, ok := simpleHard[l.Consonant]; ok && l.Dagesh {
			consonant = hard
		}
		if l.Consonant == 'ש' && l.Sin {
			consonant = "s"
		}
		// a single "s" between vowels would be read as "z" in Portuguese
		if consonant == "s" && len(l.Vowels) > 0 && (!l.has(SHEVA) || l.VocalSheva) && endsInVowel(b.String()) {
			consonant = "ss"
		}
		if l.Furtive {
			b.WriteString("a" + consonant)
			continue
		}
		b.WriteString(consonant)
		for _, v := range l.Vowels {
			// a sheva that opens a chunk read on its own is pronounced
			if v == SHEVA && (l.VocalSheva || i == 0 && len(word) > 1) {
				b.WriteString("e")
			}
			b.WriteString(simpleVowels[v])
		}
	}
	return b.String()
}
