package bible

// VerbException is a form of a verb of the translation that does not follow the regular rules.
type VerbException struct {
	Verb, Tense, Person, Translated string
}
