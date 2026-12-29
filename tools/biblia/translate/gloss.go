package translate

import (
	"fmt"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/portuguese"
)

type translationChange struct {
	index int
	text  string
}

func applyTranslationChanges(glossed []pipeline.Glossed, changes []translationChange) error {
	seen := make(map[int]bool, len(changes))
	for _, change := range changes {
		if change.index < 0 || change.index >= len(glossed) {
			return fmt.Errorf("translation change index out of range: %d", change.index)
		}
		if seen[change.index] {
			return fmt.Errorf("conflicting translation changes at segment %d (%s)", change.index, glossed[change.index].Ref)
		}
		seen[change.index] = true
	}
	for _, change := range changes {
		glossed[change.index].Translation = change.text
	}
	return nil
}

func glossTokens(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator,
	negativeConjugator func(string) pipeline.Conjugator) ([]pipeline.Glossed, error) {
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
	var changes []translationChange
	for _, candidate := range hebrew.NominalSuffixes(source) {
		i := candidate.Index
		translation := portuguese.NominalPossessive(candidate.Referent, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			changes = append(changes, translationChange{i, translation})
		}
	}
	for _, candidate := range hebrew.PrepositionalSuffixes(source) {
		i := candidate.Index
		translation := portuguese.PrepositionalPronoun(candidate.Referent, source[i-1].Lemma, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			changes = append(changes, translationChange{i, translation})
		}
	}
	for _, i := range hebrew.FirstPersonPrepositionalSuffixes(source) {
		translation := portuguese.FirstPersonPrepositionalPronoun(glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			changes = append(changes, translationChange{i, translation})
		}
	}
	for _, i := range hebrew.ComitativeSuffixes(source) {
		if translation, ok := portuguese.Comitative(glossed[i-1].Translation, glossed[i].Translation); ok {
			changes = append(changes, translationChange{i - 1, pipeline.Omit}, translationChange{i, translation})
		}
	}
	for _, i := range hebrew.ObliqueSuffixes(source) {
		translation := portuguese.ObliquePronoun(source[i-1].Lemma, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			changes = append(changes, translationChange{i, translation})
		}
	}
	if err := applyTranslationChanges(glossed, changes); err != nil {
		return nil, err
	}
	return glossed, nil
}

func sourceSegment(token pipeline.Token) hebrew.SourceSegment {
	return hebrew.SourceSegment{Ref: token.Ref, Lang: token.Lang, Lemma: token.Lemma, Morph: token.Morph}
}
