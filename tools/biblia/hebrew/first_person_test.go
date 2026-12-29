package hebrew

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func firstPersonSegments(key string) []SourceSegment {
	return []SourceSegment{
		{Ref: key + ".1", Lang: "H", Lemma: "413", Morph: "R"},
		{Ref: key + ".2", Lang: "H", Lemma: "2967a", Morph: "Sp1cs"},
	}
}

func TestFirstPersonPrepositionalSuffixesDomain(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonDomain(t, lemma) })
	}
}

func testFirstPersonDomain(t *testing.T, hostLemma string) {
	wordFor := func(key string) []SourceSegment {
		word := firstPersonSegments(key)
		word[0].Lemma = hostLemma
		return word
	}
	segments := append(wordFor("GEN.1.2.3"), wordFor("EXO.4.5.6")...)
	original := slices.Clone(segments)
	assert.Equal(t, []int{1, 3}, FirstPersonPrepositionalSuffixes(segments))
	assert.Equal(t, original, segments)
	assert.Empty(t, FirstPersonPrepositionalSuffixes(nil))
	for i := 0; i < 2; i++ {
		for _, lang := range []string{"", "A", "G", "h", "unknown"} {
			word := wordFor("GEN.1.2.3")
			word[i].Lang = lang
			assert.Empty(t, FirstPersonPrepositionalSuffixes(word), "position=%d lang=%q", i, lang)
		}
	}
	for _, lemma := range []string{"", "5973", "854", "unknown", "0413", "413 ", "3807A", "3807a ", " 3807a", "03807a"} {
		word := wordFor("GEN.1.2.3")
		word[0].Lemma = lemma
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), lemma)
	}
	for _, morph := range []string{"", "Rd", "To", "RX", "r", "R ", "Ncmsc", "Acmsc", "Pp1cs", "Vqp3ms", "Vqc", "Vqrmsc", "Vqsmsc"} {
		word := wordFor("GEN.1.2.3")
		word[0].Morph = morph
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), morph)
	}
	for _, lemma := range []string{"", "5204a", "unknown", "2967A", "02967a", "2967a "} {
		word := wordFor("GEN.1.2.3")
		word[1].Lemma = lemma
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), lemma)
	}
	for _, morph := range []string{"", "Sp1c", "Sp1csx", "sp1cs", "Sp1cs ", "Sp1cp", "Sp1ms", "Sp1fs", "Sp2ms", "Sp3ms", "Sp١cs", "Sp1cd"} {
		word := wordFor("GEN.1.2.3")
		word[1].Morph = morph
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), morph)
	}
	for _, morphs := range [][]string{{"C", "R", "Sp1cs"}, {"R", "R", "Sp1cs"}, {"R", "Ncmsc", "Sp1cs"}, {"R", "Vqc", "Sp1cs"}, {"R", "To", "Sp1cs"}, {"R", "Sp1cs", "C"}} {
		var word []SourceSegment
		for i, morph := range morphs {
			lemma := hostLemma
			if morph == "Sp1cs" {
				lemma = "2967a"
			}
			word = append(word, SourceSegment{Ref: fmt.Sprintf("GEN.1.2.3.%d", i+1), Lang: "H", Lemma: lemma, Morph: morph})
		}
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), "%v", morphs)
	}
}

func TestFirstPersonPrepositionalSuffixesReferences(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonReferences(t, lemma) })
	}
}

func testFirstPersonReferences(t *testing.T, hostLemma string) {
	base := firstPersonSegments("GEN.1.2.3")
	base[0].Lemma = hostLemma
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
			assert.Empty(t, FirstPersonPrepositionalSuffixes(word), "position=%d ref=%q", i, ref)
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
		assert.Empty(t, FirstPersonPrepositionalSuffixes(word), "%v", refs)
	}
	base[0].Ref, base[1].Ref = "GEN.01.02.03.01", "GEN.01.02.03.02"
	assert.Equal(t, []int{1}, FirstPersonPrepositionalSuffixes(base))
}

func TestFirstPersonPrepositionalSuffixesBlocks(t *testing.T) {
	for _, lemma := range []string{"413", "3807a"} {
		t.Run(lemma, func(t *testing.T) { testFirstPersonBlocks(t, lemma) })
	}
}

func testFirstPersonBlocks(t *testing.T, hostLemma string) {
	first := firstPersonSegments("GEN.1.1.1")
	second := firstPersonSegments("GEN.1.1.2")
	first[0].Lemma, second[0].Lemma = hostLemma, hostLemma
	for _, barrier := range [][]SourceSegment{second, {{Ref: "invalid"}}} {
		segments := append(append(slices.Clone(first), barrier...), first...)
		got := FirstPersonPrepositionalSuffixes(segments)
		if len(barrier) == 2 {
			assert.Equal(t, []int{3}, got)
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
			assert.Equal(t, []int{4}, FirstPersonPrepositionalSuffixes(segments))
		}
	}
}

func TestFirstPersonSuffixDomainsAreDisjoint(t *testing.T) {
	segments := nominalSegments("GEN.1.1.1", "R", "Ncmsc", "Sp3fs")
	thirdPerson := prepositionalSegments("GEN.1.1.2")
	thirdPerson[0].Lemma = "413"
	segments = append(segments, thirdPerson...)
	segments = append(segments, firstPersonSegments("GEN.1.1.3")...)
	lamed := firstPersonSegments("GEN.1.1.4")
	lamed[0].Lemma = "3807a"
	segments = append(segments, lamed...)
	excluded := firstPersonSegments("GEN.1.1.5")
	excluded[0].Lemma = "5973"
	segments = append(segments, excluded...)
	nominal := NominalSuffixes(segments)
	prep := PrepositionalSuffixes(segments)
	first := FirstPersonPrepositionalSuffixes(segments)
	assert.Equal(t, []NominalSuffix{{2, FeminineSingular}}, nominal)
	assert.Equal(t, []PrepositionalSuffix{{4, MasculineSingular}}, prep)
	assert.Equal(t, []int{6, 8}, first)
	seen := map[int]bool{}
	indices := slices.Clone(first)
	for _, c := range nominal {
		indices = append(indices, c.Index)
	}
	for _, c := range prep {
		indices = append(indices, c.Index)
	}
	for _, i := range indices {
		assert.False(t, seen[i], "overlapping index %d", i)
		seen[i] = true
	}
}
