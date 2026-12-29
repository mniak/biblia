package hebrew

func ComitativeSuffixes(segments []SourceSegment) []int {
	var suffixes []int
	for _, b := range uniqueWordBlocks(segments) {
		word := segments[b.start:b.end]
		if (len(word) != 2 && len(word) != 3) || !validHebrewWord(word) {
			continue
		}
		if len(word) == 3 && (word[0].Lemma != "2050b" || word[0].Morph != "C") {
			continue
		}
		preposition, suffix := word[len(word)-2], word[len(word)-1]
		if preposition.Morph == "R" && (preposition.Lemma == "5973" || preposition.Lemma == "5978") &&
			suffix.Lemma == "2967a" && suffix.Morph == "Sp1cs" {
			suffixes = append(suffixes, b.end-1)
		}
	}
	return suffixes
}
