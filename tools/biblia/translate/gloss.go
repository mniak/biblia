package translate

import (
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
)

func glossTokens(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator) []pipeline.Glossed {
	glossed := pipeline.Gloss(tokens, glossaries, conjugator)
	var previous hebrew.SourceSegment
	for i, token := range tokens {
		current := hebrew.SourceSegment{Ref: token.Ref, Lang: token.Lang, Lemma: token.Lemma, Morph: token.Morph}
		if portuguese.OmitMarker(hebrew.MarkerOf(current, previous)) {
			glossed[i].Translation = pipeline.Omit
		}
		previous = current
	}
	return glossed
}
