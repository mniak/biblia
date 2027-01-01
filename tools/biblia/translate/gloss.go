package translate

import (
	"fmt"
	"slices"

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
	negativeConjugator func(string) pipeline.Conjugator, tables portuguese.Tables, plans ...*motionPlan) ([]pipeline.Glossed, error) {
	if len(plans) > 1 {
		return nil, fmt.Errorf("multiple motion plans")
	}
	var motionChanges []translationChange
	var motionTargets map[int]bool
	var verbs []int
	glossed, err := pipeline.GlossWithBaseSelection(tokens, glossaries, func(i int, previous pipeline.Glossed) pipeline.Conjugator {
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
	}, func(bases []string) ([]string, error) {
		selected := slices.Clone(bases)
		if len(plans) == 0 || plans[0] == nil {
			return selected, nil
		}
		seen := map[int]bool{}
		for _, m := range plans[0].matches {
			if m.Verb < 0 || m.Article < 0 || m.Noun < 0 || m.Verb >= len(tokens) || m.Article >= len(tokens) || m.Noun >= len(tokens) {
				return nil, fmt.Errorf("motion plan index out of range")
			}
			base, article, ok := plans[0].tables.Realize(m.Sense, m.Relation, bases[m.Verb], bases[m.Article], bases[m.Noun])
			if !ok {
				continue
			}
			for _, i := range []int{m.Verb, m.Article} {
				if seen[i] {
					return nil, fmt.Errorf("conflicting motion targets at segment %d", i)
				}
				seen[i] = true
			}
			if _, ok := conjugator.Conjugate(base, tokens[m.Verb].Morph); !ok {
				return nil, fmt.Errorf("cannot realize selected motion verb at %s", tokens[m.Verb].Ref)
			}
			selected[m.Verb] = base
			verbs = append(verbs, m.Verb)
			motionChanges = append(motionChanges, translationChange{m.Article, article})
			if motionTargets == nil {
				motionTargets = map[int]bool{}
			}
			motionTargets[m.Article] = true
		}
		return selected, nil
	})
	if err != nil {
		return nil, err
	}
	changes := motionChanges
	for _, i := range verbs {
		changes = append(changes, translationChange{i, glossed[i].Translation})
	}
	var previous hebrew.SourceSegment
	for i, token := range tokens {
		current := sourceSegment(token)
		if portuguese.OmitMarker(hebrew.MarkerOf(current, previous)) {
			changes = append(changes, translationChange{i, pipeline.Omit})
		}
		previous = current
	}
	source := make([]hebrew.SourceSegment, len(tokens))
	for i, token := range tokens {
		source[i] = sourceSegment(token)
	}
	for _, candidate := range hebrew.NominalSuffixes(source) {
		i := candidate.Index
		translation := portuguese.NominalPossessive(candidate.Referent, glossed[i-1].Translation, glossed[i].Translation)
		if translation != glossed[i].Translation {
			changes = append(changes, translationChange{i, translation})
		}
	}
	for _, candidate := range hebrew.NominalAgreements(source) {
		article, possessive := "", ""
		if candidate.ArticleIndex >= 0 {
			article = glossed[candidate.ArticleIndex].Translation
		}
		if candidate.SuffixIndex >= 0 {
			possessive = glossed[candidate.SuffixIndex].Translation
		}
		noun, article, possessive, ok := tables.RealizeNominal(glossed[candidate.NounIndex].Translation, article, possessive, candidate.Number)
		if !ok {
			continue
		}
		changes = append(changes, translationChange{candidate.NounIndex, noun})
		if candidate.ArticleIndex >= 0 && !motionTargets[candidate.ArticleIndex] {
			changes = append(changes, translationChange{candidate.ArticleIndex, article})
		}
		if candidate.SuffixIndex >= 0 {
			changes = append(changes, translationChange{candidate.SuffixIndex, possessive})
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
