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
	return glossed
}

func sourceSegment(token pipeline.Token) hebrew.SourceSegment {
	return hebrew.SourceSegment{Ref: token.Ref, Lang: token.Lang, Lemma: token.Lemma, Morph: token.Morph}
}
