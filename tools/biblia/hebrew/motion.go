package hebrew

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/mniak/biblia/tools/biblia/utils"
)

type MotionConstruction struct {
	Language, VerbLemma, VerbClass, VerbStem          string
	ComplementLemma, ComplementClass, Sense, Relation string
}

type MotionEvidence struct{ VerbID, ArticleID, NounID string }

type MotionMatch struct {
	Verb, Article, Noun int
	Sense, Relation     string
}

func ReadMotionConstructions(path string) ([]MotionConstruction, error) {
	rows, err := utils.ReadStrictTable(path, []string{"language", "verb_lemma", "verb_class", "verb_stem", "complement_lemma", "complement_class", "sense", "relation"})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var result []MotionConstruction
	for i, r := range rows {
		if r[0] != "H" || r[2] != "verb" || r[3] != "qal" || r[5] != "noun" || !decimalLemma(r[1]) || !decimalLemma(r[4]) {
			return nil, fmt.Errorf("%s:%d: unsupported motion construction", path, i+2)
		}
		key := strings.Join(r[:6], "|")
		if seen[key] {
			return nil, fmt.Errorf("%s:%d: duplicate motion construction", path, i+2)
		}
		seen[key] = true
		result = append(result, MotionConstruction{r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7]})
	}
	return result, nil
}

func decimalLemma(s string) bool {
	if s == "" || s[0] == '0' {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

func MotionMatches(source []SourceSegment, ids []string, evidence []MotionEvidence, constructions []MotionConstruction) ([]MotionMatch, error) {
	if len(source) != len(ids) {
		return nil, fmt.Errorf("motion source and ID lengths differ")
	}
	positions := map[string]int{}
	for i, id := range ids {
		if id == "" {
			continue
		}
		if _, ok := positions[id]; ok {
			return nil, fmt.Errorf("duplicate motion WordID %q", id)
		}
		positions[id] = i
	}
	words := map[int]wordBlock{}
	for _, b := range uniqueWordBlocks(source) {
		if validHebrewWord(source[b.start:b.end]) {
			for i := b.start; i < b.end; i++ {
				words[i] = b
			}
		}
	}
	var matches []MotionMatch
	for _, e := range evidence {
		v, vok := positions[e.VerbID]
		a, aok := positions[e.ArticleID]
		n, nok := positions[e.NounID]
		if !vok || !aok || !nok {
			return nil, fmt.Errorf("unaligned motion evidence: %q/%q/%q", e.VerbID, e.ArticleID, e.NounID)
		}
		if a != v+1 || n != a+1 {
			continue
		}
		verb, article, noun := source[v], source[a], source[n]
		if !finiteQal(verb.Morph) || article.Lemma != "1886a" || article.Morph != "Td" || noun.Morph != "Ncbsa" {
			continue
		}
		vw, vok := words[v]
		nw, nok := words[a]
		if !vok || !nok || vw.end != v+1 || nw.start != a || nw.end != n+1 {
			continue
		}
		if vw.end-vw.start == 2 {
			prefix := source[vw.start]
			if prefix.Lemma != "2050b" || prefix.Morph != "C" {
				continue
			}
		} else if vw.end-vw.start != 1 {
			continue
		}
		vp, _, _ := segmentReference(verb.Ref)
		np, _, _ := segmentReference(noun.Ref)
		if !slices.Equal(vp[:3], np[:3]) {
			continue
		}
		vn, _ := strconv.Atoi(vp[3])
		nn, _ := strconv.Atoi(np[3])
		if nn-vn != 1 {
			continue
		}
		for _, c := range constructions {
			if verb.Lang == c.Language && verb.Lemma == c.VerbLemma && noun.Lang == c.Language && noun.Lemma == c.ComplementLemma {
				matches = append(matches, MotionMatch{v, a, n, c.Sense, c.Relation})
			}
		}
	}
	return matches, nil
}

func finiteQal(morph string) bool {
	return len(morph) == 6 && morph[:2] == "Vq" && strings.ContainsRune("pqiw", rune(morph[2])) &&
		slices.Contains([]string{"1cs", "1cp", "2ms", "2fs", "2mp", "2fp", "3ms", "3fs", "3cs", "3mp", "3fp", "3cp"}, morph[3:])
}
