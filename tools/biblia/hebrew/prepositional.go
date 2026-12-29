package hebrew

type PrepositionalSuffix struct {
	Index    int
	Referent Referent
}

func PrepositionalSuffixes(segments []SourceSegment) []PrepositionalSuffix {
	var suffixes []PrepositionalSuffix
	for _, b := range uniqueWordBlocks(segments) {
		word := segments[b.start:b.end]
		if len(word) != 2 || !validHebrewWord(word) || word[0].Morph != "R" {
			continue
		}
		switch word[0].Lemma {
		case "3807a", "413", "5973", "854":
		default:
			continue
		}
		var referent Referent
		suffix := word[1]
		switch {
		case suffix.Lemma == "2050c" && suffix.Morph == "Sp3ms":
			referent = MasculineSingular
		case suffix.Lemma == "1886d" && suffix.Morph == "Sp3fs":
			referent = FeminineSingular
		case suffix.Lemma == "3963a" && suffix.Morph == "Sp3mp":
			referent = MasculinePlural
		case suffix.Lemma == "2004" && suffix.Morph == "Sp3fp":
			referent = FemininePlural
		default:
			continue
		}
		suffixes = append(suffixes, PrepositionalSuffix{Index: b.end - 1, Referent: referent})
	}
	return suffixes
}
