package translate

import (
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
)

func glossTokens(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator,
	negativeConjugator func(string) pipeline.Conjugator) []pipeline.Glossed {
	glossed := pipeline.GlossWithConjugator(tokens, glossaries, func(i int, previous pipeline.Glossed) pipeline.Conjugator {
		if i == 0 {
			return conjugator
		}
		var beforeNegative *hebrew.SourceSegment
		if i > 1 {
			before := sourceSegment(tokens[i-2])
			beforeNegative = &before
		}
		if hebrew.NegativeJussive(sourceSegment(tokens[i]), sourceSegment(tokens[i-1]), beforeNegative, previous.Pause) {
			return negativeConjugator(previous.Translation)
		}
		return conjugator
	})
	var previous hebrew.SourceSegment
	for i, token := range tokens {
		current := sourceSegment(token)
		if portuguese.OmitMarker(hebrew.MarkerOf(current, previous)) {
			glossed[i].Translation = pipeline.Omit
		}
		previous = current
	}
	source := make([]hebrew.SourceSegment, len(tokens))
	for i, token := range tokens {
		source[i] = sourceSegment(token)
	}
	type suffixTranslation struct {
		index int
		text  string
	}
	var suffixTranslations []suffixTranslation
	for _, candidate := range hebrew.NominalSuffixes(source) {
		i := candidate.Index
		translation := portuguese.NominalPossessive(candidate.Referent, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			suffixTranslations = append(suffixTranslations, suffixTranslation{i, translation})
		}
	}
	for _, candidate := range hebrew.PrepositionalSuffixes(source) {
		i := candidate.Index
		translation := portuguese.PrepositionalPronoun(candidate.Referent, source[i-1].Lemma, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			suffixTranslations = append(suffixTranslations, suffixTranslation{i, translation})
		}
	}
	for _, i := range hebrew.FirstPersonPrepositionalSuffixes(source) {
		translation := portuguese.FirstPersonPrepositionalPronoun(glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			suffixTranslations = append(suffixTranslations, suffixTranslation{i, translation})
		}
	}
	for _, translation := range suffixTranslations {
		glossed[translation.index].Translation = translation.text
	}
	return glossed
}

func sourceSegment(token pipeline.Token) hebrew.SourceSegment {
	return hebrew.SourceSegment{Ref: token.Ref, Lang: token.Lang, Lemma: token.Lemma, Morph: token.Morph}
}
