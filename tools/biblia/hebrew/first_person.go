package hebrew

func FirstPersonPrepositionalSuffixes(segments []SourceSegment) []int {
	var suffixes []int
	for _, b := range uniqueWordBlocks(segments) {
		word := segments[b.start:b.end]
		if len(word) != 2 || !validHebrewWord(word) {
			continue
		}
		if (word[0].Lemma == "413" || word[0].Lemma == "3807a") && word[0].Morph == "R" && word[1].Lemma == "2967a" && word[1].Morph == "Sp1cs" {
			suffixes = append(suffixes, b.end-1)
		}
	}
	return suffixes
}
