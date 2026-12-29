package hebrew

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func comitativeSegments(key, lemma string, prefix bool) []SourceSegment {
	word := []SourceSegment{{Lang: "H", Lemma: lemma, Morph: "R"}, {Lang: "H", Lemma: "2967a", Morph: "Sp1cs"}}
	if prefix {
		word = append([]SourceSegment{{Lang: "H", Lemma: "2050b", Morph: "C"}}, word...)
	}
	for i := range word {
		word[i].Ref = fmt.Sprintf("%s.%d", key, i+1)
	}
	return word
}

func TestComitativeSuffixes(t *testing.T) {
	for _, lemma := range []string{"5973", "5978"} {
		for _, prefix := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/prefix=%v", lemma, prefix), func(t *testing.T) {
				base := comitativeSegments("EXO.2.3.4", lemma, prefix)
				original := slices.Clone(base)
				assert.Equal(t, []int{len(base) - 1}, ComitativeSuffixes(base))
				assert.Equal(t, original, base)
				for i := range base {
					for _, lang := range []string{"", "A", "G", "h", "unknown"} {
						word := slices.Clone(base)
						word[i].Lang = lang
						assert.Empty(t, ComitativeSuffixes(word))
					}
				}
				for _, test := range []struct {
					index          int
					lemmas, morphs []string
				}{
					{len(base) - 2, []string{"", "854", "413", "3807a", "05973", "5973 ", "unknown"}, []string{"", "Rd", "To", "r", "R ", "RX", "Ncmsc", "Vqc", "Vqp3ms", "Vqrmsc", "Acmsc"}},
					{len(base) - 1, []string{"", "5204a", "2967A", "2967a ", "02967a"}, []string{"", "Sp1c", "Sp1csX", "sp1cs", "Sp1cs ", "Sp1cp", "Sp1ms", "Sp1fs", "Sp2ms", "Sp3ms", "Sp١cs"}},
				} {
					for _, value := range test.lemmas {
						word := slices.Clone(base)
						word[test.index].Lemma = value
						assert.Empty(t, ComitativeSuffixes(word), value)
					}
					for _, value := range test.morphs {
						word := slices.Clone(base)
						word[test.index].Morph = value
						assert.Empty(t, ComitativeSuffixes(word), value)
					}
				}
				if prefix {
					for _, value := range []string{"", "2050B", "2050b ", "c", "unknown"} {
						word := slices.Clone(base)
						word[0].Lemma = value
						assert.Empty(t, ComitativeSuffixes(word))
					}
					for _, value := range []string{"", "c", "CX", "C ", "R", "Td"} {
						word := slices.Clone(base)
						word[0].Morph = value
						assert.Empty(t, ComitativeSuffixes(word))
					}
				}
				for position := 0; position <= len(base); position++ {
					for _, morph := range []string{"C", "Td", "Ncmsc", "Vqc", "To", "R"} {
						word := slices.Insert(slices.Clone(base), position, SourceSegment{Lang: "H", Lemma: "2050b", Morph: morph})
						for i := range word {
							word[i].Ref = fmt.Sprintf("EXO.2.3.4.%d", i+1)
						}
						if !prefix && position == 0 && morph == "C" {
							continue
						}
						assert.Empty(t, ComitativeSuffixes(word), "position=%d morph=%s", position, morph)
					}
				}
				for i := range base {
					invalid := []string{"", "EXO.2.3", "EXO.2.3.4", base[i].Ref + ".extra"}
					for part := 0; part < 5; part++ {
						values := []string{"", "0", "-1", "+1", " 1", "1 ", "１", "x", "999999999999999999999999"}
						if part == 0 {
							values = []string{"", "E XO", "EXO\t", "E\u00a0XO"}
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
						assert.Empty(t, ComitativeSuffixes(word), ref)
					}
				}
				for _, ref := range []string{"GEN.2.3.4", "EXO.1.3.4", "EXO.2.2.4", "EXO.2.3.5", "EXO.02.3.4"} {
					word := slices.Clone(base)
					word[len(word)-1].Ref = fmt.Sprintf("%s.%d", ref, len(word))
					assert.Empty(t, ComitativeSuffixes(word))
				}
				for _, index := range []int{1, len(base) - 1, len(base) + 1} {
					word := slices.Clone(base)
					word[len(word)-1].Ref = fmt.Sprintf("EXO.2.3.4.%d", index)
					assert.Empty(t, ComitativeSuffixes(word))
				}
				word := slices.Clone(base)
				word[0].Ref = "EXO.2.3.4.2"
				assert.Empty(t, ComitativeSuffixes(word))
				word = slices.Clone(base)
				word[0].Ref, word[1].Ref = word[1].Ref, word[0].Ref
				assert.Empty(t, ComitativeSuffixes(word))
				for i := range base {
					base[i].Ref = fmt.Sprintf("EXO.02.03.04.%02d", i+1)
				}
				assert.Equal(t, []int{len(base) - 1}, ComitativeSuffixes(base))
			})
		}
	}
	assert.Empty(t, ComitativeSuffixes(nil))
}

func TestComitativeBlocksAndWriteDisjointness(t *testing.T) {
	first := comitativeSegments("GEN.1.1.1", "5973", true)
	second := comitativeSegments("GEN.1.1.2", "5978", false)
	for _, barrier := range [][]SourceSegment{second, {{Ref: "invalid"}}} {
		segments := append(append(slices.Clone(first), barrier...), first...)
		if len(barrier) == 2 {
			assert.Equal(t, []int{4}, ComitativeSuffixes(segments))
		} else {
			assert.Empty(t, ComitativeSuffixes(segments))
		}
	}
	for _, ref := range []string{"GEN.1.1.1", "GEN.1.1.1.x", "GEN.1.1.1.4.extra"} {
		for _, before := range []bool{false, true} {
			bad := SourceSegment{Ref: ref}
			segments := append(slices.Clone(first), bad)
			if before {
				segments = append([]SourceSegment{bad}, first...)
			}
			segments = append(segments, second...)
			assert.Equal(t, []int{5}, ComitativeSuffixes(segments))
		}
	}
	segments := append(slices.Clone(first), second...)
	segments = append(segments, nominalSegments("GEN.1.1.3", "R", "Ncmsc", "Sp3fs")...)
	segments = append(segments, prepositionalSegments("GEN.1.1.4")...)
	segments = append(segments, firstPersonSegments("GEN.1.1.5")...)
	lamed := firstPersonSegments("GEN.1.1.6")
	lamed[0].Lemma = "3807a"
	segments = append(segments, lamed...)
	assert.Equal(t, []int{2, 4}, ComitativeSuffixes(segments))
	var writes []int
	for _, i := range ComitativeSuffixes(segments) {
		writes = append(writes, i-1, i)
	}
	for _, c := range NominalSuffixes(segments) {
		writes = append(writes, c.Index)
	}
	for _, c := range PrepositionalSuffixes(segments) {
		writes = append(writes, c.Index)
	}
	writes = append(writes, FirstPersonPrepositionalSuffixes(segments)...)
	assert.Equal(t, []int{1, 2, 3, 4, 7, 9, 11, 13}, writes)
	seen := map[int]bool{}
	for _, i := range writes {
		assert.False(t, seen[i])
		seen[i] = true
	}
	assert.False(t, seen[0])
}
