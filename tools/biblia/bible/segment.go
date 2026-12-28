package bible

// Segment is a translated piece of a word of the original text.
type Segment struct {
	Ref         string
	Lemma       string
	Morph       string
	Text        string
	Translation string
	// Pause marks the end of the first half of a verse.
	Pause bool
}
