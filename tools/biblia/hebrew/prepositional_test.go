package hebrew

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func prepositionalSegments(key string) []SourceSegment {
	return []SourceSegment{
		{Ref: key + ".1", Lang: "H", Lemma: "3807a", Morph: "R"},
		{Ref: key + ".2", Lang: "H", Lemma: "2050c", Morph: "Sp3ms"},
	}
}

func TestPrepositionalSuffixesDomain(t *testing.T) {
	var segments []SourceSegment
	var want []PrepositionalSuffix
	for _, book := range []string{"GEN", "EXO"} {
		for _, lemma := range []string{"3807a", "413", "5973", "854"} {
			for _, suffix := range []struct {
				lemma, morph string
				referent     Referent
			}{{"2050c", "Sp3ms", MasculineSingular}, {"1886d", "Sp3fs", FeminineSingular}, {"3963a", "Sp3mp", MasculinePlural}, {"2004", "Sp3fp", FemininePlural}} {
				word := prepositionalSegments(fmt.Sprintf("%s.2.3.%d", book, len(segments)+1))
				word[0].Lemma = lemma
				word[1].Lemma, word[1].Morph = suffix.lemma, suffix.morph
				segments = append(segments, word...)
				want = append(want, PrepositionalSuffix{len(segments) - 1, suffix.referent})
			}
		}
	}
	original := slices.Clone(segments)
	assert.Equal(t, want, PrepositionalSuffixes(segments))
	assert.Equal(t, original, segments)
	assert.Empty(t, NominalSuffixes(segments))
	assert.Empty(t, PrepositionalSuffixes(nil))
}

func TestPrepositionalSuffixesExclusions(t *testing.T) {
	base := prepositionalSegments("GEN.1.2.3")
	for i := range base {
		for _, lang := range []string{"", "A", "G", "h", "unknown"} {
			word := slices.Clone(base)
			word[i].Lang = lang
			assert.Empty(t, PrepositionalSuffixes(word), "position=%d language=%q", i, lang)
		}
	}
	for _, morph := range []string{"", "Rd", "To", "RX", "r", " R", "R ", "Ncmsc", "Vqp3ms", "Vqc", "Vqrmsc", "Acmsc", "Pp3ms"} {
		word := slices.Clone(base)
		word[0].Morph = morph
		assert.Empty(t, PrepositionalSuffixes(word), morph)
	}
	for _, lemma := range []string{"", "unknown", "3807A", "03807a", "3807a ", "853"} {
		word := slices.Clone(base)
		word[0].Lemma = lemma
		assert.Empty(t, PrepositionalSuffixes(word), lemma)
	}
	for _, morph := range []string{"", "Sp3m", "Sp3msx", "sp3ms", "Sp1cs", "Sp2ms", "Sp3cs", "Sp3md", "Sp3fs", "Sp3mp", "Sp3fp", "Sp٣ms"} {
		word := slices.Clone(base)
		word[1].Morph = morph
		assert.Empty(t, PrepositionalSuffixes(word), morph)
	}
	for _, lemma := range []string{"", "unknown", "2050C", "2050c ", "02050c", "1886d", "3963a", "2004"} {
		word := slices.Clone(base)
		word[1].Lemma = lemma
		assert.Empty(t, PrepositionalSuffixes(word), lemma)
	}
	for _, test := range []struct {
		lemma, morph string
		referent     Referent
	}{
		{"1930a", "Sp3ms", MasculineSingular}, {"4993c", "Sp3fp", FemininePlural},
	} {
		word := slices.Clone(base)
		word[1].Lemma, word[1].Morph = test.lemma, test.morph
		assert.Empty(t, PrepositionalSuffixes(word))
		word[0].Morph = "Ncfsc"
		assert.Equal(t, []NominalSuffix{{1, test.referent}}, NominalSuffixes(word))
	}
	for _, morphs := range [][]string{{"C", "R", "Sp3ms"}, {"R", "R", "Sp3ms"}, {"R", "Ncmsc", "Sp3ms"}, {"R", "Vqc", "Sp3ms"}, {"R", "To", "Sp3ms"}, {"R", "Sp3ms", "C"}} {
		var word []SourceSegment
		for i, morph := range morphs {
			word = append(word, SourceSegment{Ref: fmt.Sprintf("GEN.1.2.3.%d", i+1), Lang: "H", Lemma: "3807a", Morph: morph})
			if morph == "Sp3ms" {
				word[i].Lemma = "2050c"
			}
		}
		assert.Empty(t, PrepositionalSuffixes(word), "%v", morphs)
	}
}

func TestPrepositionalSuffixesReferences(t *testing.T) {
	base := prepositionalSegments("GEN.1.2.3")
	assert.False(t, validHebrewWord(nil))
	for i := range base {
		invalid := []string{"", "GEN", "GEN.1.2", "GEN.1.2.3", base[i].Ref + ".extra", ".1.2.3.1"}
		for part := 0; part < 5; part++ {
			values := []string{"", "0", "-1", "+1", " 1", "1 ", "１", "x", "999999999999999999999999"}
			if part == 0 {
				values = []string{"G EN", "GEN\t", "G\u00a0EN", "G\u2003EN"}
			}
			for _, value := range values {
				parts := strings.Split(base[i].Ref, ".")
				parts[part] = value
				invalid = append(invalid, strings.Join(parts, "."))
			}
		}
		for _, ref := range invalid {
			word := slices.Clone(base)
			word[i].Ref = ref
			assert.Empty(t, PrepositionalSuffixes(word), "position=%d ref=%q", i, ref)
			assert.False(t, validHebrewWord(word))
		}
	}
	for _, refs := range [][2]string{
		{"GEN.1.2.3.2", "GEN.1.2.3.3"}, {"GEN.1.2.3.1", "GEN.1.2.3.1"},
		{"GEN.1.2.3.2", "GEN.1.2.3.1"}, {"GEN.1.2.3.1", "GEN.1.2.3.3"},
		{"GEN.1.2.3.1", "EXO.1.2.3.2"}, {"GEN.1.2.3.1", "GEN.2.2.3.2"},
		{"GEN.1.2.3.1", "GEN.1.3.3.2"}, {"GEN.1.2.3.1", "GEN.1.2.4.2"},
		{"GEN.1.2.3.1", "GEN.01.2.3.2"}, {"GEN.1.2.3.1", "GEN.1.2.03.2"},
	} {
		word := slices.Clone(base)
		word[0].Ref, word[1].Ref = refs[0], refs[1]
		assert.Empty(t, PrepositionalSuffixes(word), "%v", refs)
		assert.False(t, validHebrewWord(word))
	}
	base[0].Ref, base[1].Ref = "GEN.01.02.03.01", "GEN.01.02.03.02"
	assert.True(t, validHebrewWord(base))
	assert.Equal(t, []PrepositionalSuffix{{1, MasculineSingular}}, PrepositionalSuffixes(base))
}

func TestPrepositionalSuffixesBlocksAndNominalDisjointness(t *testing.T) {
	first := prepositionalSegments("GEN.1.1.1")
	second := prepositionalSegments("GEN.1.1.2")
	for _, barrier := range [][]SourceSegment{second, {{Ref: "invalid"}}} {
		segments := append(append(slices.Clone(first), barrier...), first...)
		got := PrepositionalSuffixes(segments)
		if len(barrier) == 2 {
			assert.Equal(t, []PrepositionalSuffix{{3, MasculineSingular}}, got)
		} else {
			assert.Empty(t, got)
		}
	}
	for _, ref := range []string{"GEN.1.1.1", "GEN.1.1.1.x", "GEN.1.1.1.3.extra"} {
		for _, before := range []bool{false, true} {
			malformed := SourceSegment{Ref: ref, Lang: "H"}
			segments := append(slices.Clone(first), malformed)
			if before {
				segments = append([]SourceSegment{malformed}, first...)
			}
			segments = append(segments, second...)
			assert.Equal(t, []PrepositionalSuffix{{4, MasculineSingular}}, PrepositionalSuffixes(segments))
		}
	}
	segments := append(slices.Clone(first), nominalSegments("GEN.1.1.3", "R", "Ncfsc", "Sp3fs")...)
	segments = append(segments, second...)
	segments = append(segments, nominalSegments("GEN.1.1.4", "Ncmsc", "Sp3fs")...)
	prep := PrepositionalSuffixes(segments)
	nominal := NominalSuffixes(segments)
	assert.Equal(t, []PrepositionalSuffix{{1, MasculineSingular}, {6, MasculineSingular}}, prep)
	assert.Equal(t, []NominalSuffix{{4, FeminineSingular}, {8, FeminineSingular}}, nominal)
	for _, p := range prep {
		for _, n := range nominal {
			assert.NotEqual(t, p.Index, n.Index)
		}
	}
}
