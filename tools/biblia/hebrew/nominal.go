package hebrew

import (
	"strings"
	"unicode"
)

type Referent uint8

const (
	UnknownReferent Referent = iota
	MasculineSingular
	FeminineSingular
	MasculinePlural
	FemininePlural
)

type NominalSuffix struct {
	Index    int
	Referent Referent
}

func NominalSuffixes(segments []SourceSegment) []NominalSuffix {
	type block struct {
		key        string
		start, end int
	}
	var blocks []block
	counts := map[string]int{}
	previousKey := ""
	for i, segment := range segments {
		parts := strings.Split(segment.Ref, ".")
		if len(parts) < 4 {
			previousKey = ""
			continue
		}
		key := strings.Join(parts[:4], ".")
		if key == previousKey {
			blocks[len(blocks)-1].end = i + 1
		} else {
			blocks = append(blocks, block{key: key, start: i, end: i + 1})
			counts[key]++
		}
		previousKey = key
	}
	var suffixes []NominalSuffix
	for _, b := range blocks {
		if counts[b.key] != 1 {
			continue
		}
		if referent := nominalWord(segments[b.start:b.end]); referent != UnknownReferent {
			suffixes = append(suffixes, NominalSuffix{Index: b.end - 1, Referent: referent})
		}
	}
	return suffixes
}

func nominalWord(word []SourceSegment) Referent {
	if len(word) < 2 || len(word) > 4 {
		return UnknownReferent
	}
	for i, segment := range word {
		parts, index, ok := segmentReference(segment.Ref)
		if !ok || index != i+1 || segment.Lang != "H" || strings.ContainsFunc(parts[0], unicode.IsSpace) {
			return UnknownReferent
		}
	}
	switch len(word) {
	case 3:
		if word[0].Morph != "C" && word[0].Morph != "R" {
			return UnknownReferent
		}
	case 4:
		if word[0].Morph != "C" || word[1].Morph != "R" {
			return UnknownReferent
		}
	}
	morph := word[len(word)-2].Morph
	if len(morph) != 5 || morph[:2] != "Nc" || !strings.ContainsRune("mfb", rune(morph[2])) ||
		!strings.ContainsRune("spd", rune(morph[3])) || morph[4] != 'c' {
		return UnknownReferent
	}
	suffix := word[len(word)-1]
	switch suffix.Morph {
	case "Sp3ms":
		if suffix.Lemma == "2050c" || suffix.Lemma == "1930a" {
			return MasculineSingular
		}
	case "Sp3fs":
		if suffix.Lemma == "1886d" {
			return FeminineSingular
		}
	case "Sp3mp":
		if suffix.Lemma == "3963a" {
			return MasculinePlural
		}
	case "Sp3fp":
		if suffix.Lemma == "4993c" || suffix.Lemma == "2004" {
			return FemininePlural
		}
	}
	return UnknownReferent
}
