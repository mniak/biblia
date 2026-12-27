package portuguese

import "strings"

// The release of the OpenWordnet-PT project is used because the copy packaged by the Open Multilingual Wordnet
// is older and under a share-alike license.
const (
	WordNetURL    = "https://github.com/own-pt/openWordnet-PT/releases/download/v1.1.0/own-pt-2026.04.07.tar.xz"
	WordNetSHA256 = "e3ce20e76d1467fb3a430e6ca41521e041231d26639e30ffeba886caa2dfc5f1"
)

// DictionaryForm reports whether a word of the dictionary can be written in the glossary for a part of speech.
func DictionaryForm(word, partOfSpeech string) bool {
	if word == "" || strings.ContainsAny(word, "()_0123456789") {
		return false
	}
	if partOfSpeech != "v" {
		return true
	}
	first, _, _ := strings.Cut(word, " ")
	first, _, _ = strings.Cut(first, "-")
	for _, ending := range []string{"ar", "er", "ir", "or", "ôr"} {
		if strings.HasSuffix(first, ending) {
			return true
		}
	}
	return false
}
