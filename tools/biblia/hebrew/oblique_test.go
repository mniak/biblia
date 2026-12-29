package hebrew

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func obliqueSegments(key, lemma string) []SourceSegment {
	word := firstPersonSegments(key)
	word[0].Lemma = lemma
	return word
}

func TestObliqueSuffixesDomainAndReferences(t *testing.T) {
	for _, lemma := range []string{"871a", "996"} {
		t.Run(lemma, func(t *testing.T) {
			base := obliqueSegments("GEN.2.3.4", lemma)
			original := slices.Clone(base)
			assert.Equal(t, []int{1}, ObliqueSuffixes(base))
			assert.Equal(t, original, base)
			for i := range base {
				for _, lang := range []string{"", "A", "G", "h", "unknown"} {
					word := slices.Clone(base)
					word[i].Lang = lang
					assert.Empty(t, ObliqueSuffixes(word))
				}
				invalid := []string{"", "GEN.2.3", "GEN.2.3.4", base[i].Ref + ".extra"}
				for part := 0; part < 5; part++ {
					values := []string{"", "0", "-1", "+1", " 1", "1 ", "１", "x", "99999999999999999999999"}
					if part == 0 {
						values = []string{"", "G EN", "GEN\t", "G\u00a0EN"}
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
					assert.Empty(t, ObliqueSuffixes(word), ref)
				}
			}
			for _, test := range []struct {
				index          int
				lemmas, morphs []string
			}{
				{0, []string{"", "4480", "413", "3807a", "5973", "5978", "854", "871A", "0871a", "871a ", "996 ", "0996", "unknown"}, []string{"", "Rd", "To", "r", "R ", "RX", "Ncmsc", "Acmsc", "Pp1cs", "Vqc", "Vqp3ms", "Vqrmsc"}},
				{1, []string{"", "5204a", "2967A", "02967a", "2967a ", "unknown"}, []string{"", "Sp1c", "Sp1csX", "sp1cs", "Sp1cs ", "Sp1ms", "Sp1fs", "Sp1cp", "Sp2ms", "Sp3ms", "Sp١cs"}},
			} {
				for _, value := range test.lemmas {
					word := slices.Clone(base)
					word[test.index].Lemma = value
					assert.Empty(t, ObliqueSuffixes(word), value)
				}
				for _, value := range test.morphs {
					word := slices.Clone(base)
					word[test.index].Morph = value
					assert.Empty(t, ObliqueSuffixes(word), value)
				}
			}
			for position := 0; position <= 2; position++ {
				for _, morph := range []string{"C", "R", "Td", "Ncmsc", "Vqc", "To"} {
					word := slices.Insert(slices.Clone(base), position, SourceSegment{Lang: "H", Lemma: "2050b", Morph: morph})
					for i := range word {
						word[i].Ref = fmt.Sprintf("GEN.2.3.4.%d", i+1)
					}
					assert.Empty(t, ObliqueSuffixes(word))
				}
			}
			for _, ref := range []string{"EXO.2.3.4.2", "GEN.1.3.4.2", "GEN.2.2.4.2", "GEN.2.3.5.2", "GEN.02.3.4.2", "GEN.2.3.04.2", "GEN.2.3.4.1", "GEN.2.3.4.3"} {
				word := slices.Clone(base)
				word[1].Ref = ref
				assert.Empty(t, ObliqueSuffixes(word), ref)
			}
			word := slices.Clone(base)
			word[0].Ref = "GEN.2.3.4.2"
			assert.Empty(t, ObliqueSuffixes(word))
			word[1].Ref = "GEN.2.3.4.1"
			assert.Empty(t, ObliqueSuffixes(word))
			base[0].Ref, base[1].Ref = "EXO.02.03.04.01", "EXO.02.03.04.02"
			assert.Equal(t, []int{1}, ObliqueSuffixes(base))
		})
	}
	assert.Empty(t, ObliqueSuffixes(nil))
}

func TestObliqueSuffixesBlocks(t *testing.T) {
	for _, lemma := range []string{"871a", "996"} {
		first, second := obliqueSegments("GEN.1.1.1", lemma), obliqueSegments("EXO.1.1.2", lemma)
		for _, barrier := range [][]SourceSegment{second, {{Ref: "invalid"}}} {
			segments := append(append(slices.Clone(first), barrier...), first...)
			if len(barrier) == 2 {
				assert.Equal(t, []int{3}, ObliqueSuffixes(segments))
			} else {
				assert.Empty(t, ObliqueSuffixes(segments))
			}
		}
		for _, ref := range []string{"GEN.1.1.1", "GEN.1.1.1.x", "GEN.1.1.1.3.extra"} {
			for _, before := range []bool{false, true} {
				bad := SourceSegment{Ref: ref}
				segments := append(slices.Clone(first), bad)
				if before {
					segments = append([]SourceSegment{bad}, first...)
				}
				segments = append(segments, second...)
				assert.Equal(t, []int{4}, ObliqueSuffixes(segments))
			}
		}
	}
}

func TestObliqueWriteDomainsAreDisjoint(t *testing.T) {
	segments := nominalSegments("GEN.1.1.1", "R", "Ncmsc", "Sp3fs")
	segments = append(segments, prepositionalSegments("GEN.1.1.2")...)
	segments = append(segments, firstPersonSegments("GEN.1.1.3")...)
	lamed := firstPersonSegments("GEN.1.1.4")
	lamed[0].Lemma = "3807a"
	segments = append(segments, lamed...)
	segments = append(segments, comitativeSegments("GEN.1.1.5", "5978", true)...)
	segments = append(segments, obliqueSegments("GEN.1.1.6", "871a")...)
	segments = append(segments, obliqueSegments("GEN.1.1.7", "996")...)
	original := slices.Clone(segments)
	assert.Equal(t, []int{13, 15}, ObliqueSuffixes(segments))
	var writes []int
	for _, c := range NominalSuffixes(segments) {
		writes = append(writes, c.Index)
	}
	for _, c := range PrepositionalSuffixes(segments) {
		writes = append(writes, c.Index)
	}
	writes = append(writes, FirstPersonPrepositionalSuffixes(segments)...)
	for _, i := range ComitativeSuffixes(segments) {
		writes = append(writes, i-1, i)
	}
	writes = append(writes, ObliqueSuffixes(segments)...)
	assert.Equal(t, []int{2, 4, 6, 8, 10, 11, 13, 15}, writes)
	seen := map[int]bool{}
	for _, i := range writes {
		assert.False(t, seen[i])
		seen[i] = true
	}
	assert.False(t, seen[9])
	assert.Equal(t, original, segments)
}
