package bible

// VerbForm is one inflected form of a verb of the translation. Form and Person name it as the morphology of the
// original verb does; Person is empty for the forms that do not inflect.
type VerbForm struct {
	Verb, Form, Person, Translated string
}
