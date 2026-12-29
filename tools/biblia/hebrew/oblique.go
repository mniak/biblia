package hebrew

func ObliqueSuffixes(segments []SourceSegment) []int {
	var suffixes []int
	for _, b := range uniqueWordBlocks(segments) {
		word := segments[b.start:b.end]
		if len(word) != 2 || !validHebrewWord(word) {
			continue
		}
		if (word[0].Lemma == "871a" || word[0].Lemma == "996") && word[0].Morph == "R" &&
			word[1].Lemma == "2967a" && word[1].Morph == "Sp1cs" {
			suffixes = append(suffixes, b.end-1)
		}
	}
	return suffixes
}
