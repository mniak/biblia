package portuguese

import "strings"

// feminineEndings tell the gender of the nouns that the tables do not list.
var feminineEndings = []string{"a", "ã", "ade", "tude", "ez", "ice", "gem", "ção", "são", "ião", "idão"}

// pluralEndings undo the plural, to look a word up in the tables by its singular.
var pluralEndings = [][2]string{{"ões", "ão"}, {"ns", "m"}, {"es", ""}, {"s", ""}}

// singulars are the words that the first word of a translation may be the plural of, starting with itself.
func singulars(text string) []string {
	first, _, _ := strings.Cut(strings.ToLower(text), " ")
	candidates := []string{first}
	for _, ending := range pluralEndings {
		if stem, ok := strings.CutSuffix(first, ending[0]); ok {
			candidates = append(candidates, stem+ending[1])
		}
	}
	return candidates
}

// gender is "f", "m" or "" for the words of both genders, which follow the original. What the tables do not list
// is guessed from the ending.
func (t Tables) gender(text string) string {
	candidates := singulars(text)
	for _, candidate := range candidates {
		if gender, ok := t.genders[candidate]; ok {
			return gender
		}
	}
	for _, candidate := range candidates {
		for _, ending := range feminineEndings {
			if strings.HasSuffix(candidate, ending) {
				return "f"
			}
		}
	}
	return "m"
}

// countable reports whether the word goes to the plural when the original is plural.
func (t Tables) countable(text string) bool {
	for _, candidate := range singulars(text) {
		if t.uncountable[candidate] {
			return false
		}
	}
	return true
}
