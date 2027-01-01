package hebrew

type NominalAgreement struct {
	ArticleIndex int
	NounIndex    int
	SuffixIndex  int
	Number       byte
}

func NominalAgreements(segments []SourceSegment) []NominalAgreement {
	var agreements []NominalAgreement
	for _, b := range uniqueWordBlocks(segments) {
		if agreement, ok := nominalAgreementWord(segments[b.start:b.end], b.start); ok {
			agreements = append(agreements, agreement)
		}
	}
	return agreements
}

func nominalAgreementWord(word []SourceSegment, offset int) (NominalAgreement, bool) {
	if len(word) < 2 || len(word) > 5 || !validHebrewWord(word) {
		return NominalAgreement{}, false
	}
	article, noun, suffix := -1, -1, -1
	for i, segment := range word {
		morph := ParseMorph(segment.Morph)
		switch {
		case morph.IsDefiniteArticle():
			if article >= 0 {
				return NominalAgreement{}, false
			}
			article = i
		case morph.IsCommonNoun():
			if noun >= 0 {
				return NominalAgreement{}, false
			}
			noun = i
		case morph.IsSuffix() && morph.IsSingular() && (morph.IsFirstPerson() || morph.IsSecondPerson()):
			if suffix >= 0 {
				return NominalAgreement{}, false
			}
			suffix = i
		case (!morph.IsConjunction() && !morph.IsPreposition()) || noun >= 0:
			return NominalAgreement{}, false
		}
	}
	if noun < 0 || (article < 0 && suffix < 0) {
		return NominalAgreement{}, false
	}
	if article >= 0 && noun != article+1 {
		return NominalAgreement{}, false
	}
	morph := ParseMorph(word[noun].Morph)
	if suffix >= 0 && (noun != suffix-1 || !morph.IsConstruct()) {
		return NominalAgreement{}, false
	}
	if !morph.IsCommonNoun() || !(morph.IsMasculine() || morph.IsFeminine() || morph.IsCommonGender()) ||
		!(morph.IsSingular() || morph.IsPlural() || morph.IsDual()) {
		return NominalAgreement{}, false
	}
	number, _ := morph.Number()
	result := NominalAgreement{ArticleIndex: -1, NounIndex: offset + noun, SuffixIndex: -1, Number: number}
	if article >= 0 {
		result.ArticleIndex = offset + article
	}
	if suffix >= 0 {
		result.SuffixIndex = offset + suffix
	}
	return result, true
}
