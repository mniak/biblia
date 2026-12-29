package hebrew

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func nominalSegments(key string, morphs ...string) []SourceSegment {
	var segments []SourceSegment
	for i, morph := range morphs {
		segments = append(segments, SourceSegment{Ref: fmt.Sprintf("%s.%d", key, i+1), Lang: "H", Lemma: "123", Morph: morph})
	}
	segments[len(segments)-1].Lemma = "1886d"
	return segments
}

func TestNominalSuffixesDomain(t *testing.T) {
	for _, key := range []string{"GEN.1.2.3", "EXO.4.5.6"} {
		for _, gender := range "mfb" {
			for _, number := range "spd" {
				for _, suffix := range []struct {
					lemma, morph string
					referent     Referent
				}{
					{"2050c", "Sp3ms", MasculineSingular}, {"1930a", "Sp3ms", MasculineSingular},
					{"1886d", "Sp3fs", FeminineSingular}, {"3963a", "Sp3mp", MasculinePlural},
					{"4993c", "Sp3fp", FemininePlural}, {"2004", "Sp3fp", FemininePlural},
				} {
					for _, prefixes := range [][]string{nil, {"C"}, {"R"}, {"C", "R"}} {
						morphs := append(slices.Clone(prefixes), fmt.Sprintf("Nc%c%cc", gender, number), suffix.morph)
						word := nominalSegments(key, morphs...)
						word[len(word)-1].Lemma = suffix.lemma
						word[len(word)-2].Lemma = key
						original := slices.Clone(word)
						assert.Equal(t, []NominalSuffix{{len(word) - 1, suffix.referent}}, NominalSuffixes(word), "%v", word)
						assert.Equal(t, original, word)
					}
				}
			}
		}
	}
}

func TestNominalSuffixesMorphologyAndLanguage(t *testing.T) {
	base := nominalSegments("GEN.1.2.3", "C", "R", "Ncmsc", "Sp3fs")
	for i := range base {
		for _, lang := range []string{"", "A", "G", "h", "unknown"} {
			word := slices.Clone(base)
			word[i].Lang = lang
			assert.Empty(t, NominalSuffixes(word), "index=%d language=%q", i, lang)
		}
	}
	for _, morph := range []string{"", "Nc", "Ncms", "Ncmscx", "Ncmsa", "Ncmsd", "Ncxsc", "Ncmxc", "ncmsc", "Ncmśc", "Np", "Ngmsc", "Acmsc", "Aamsc", "Pp3ms", "R", "To", "Vqp3ms", "Vqc", "Vpc", "Vqrmsc", "Vqsmsc"} {
		word := slices.Clone(base)
		word[2].Morph = morph
		assert.Empty(t, NominalSuffixes(word), morph)
	}
	for _, morph := range []string{"", "Sp3f", "Sp3fsx", "sp3fs", "Sp1cs", "Sp2fs", "Sp3cs", "Sp3fd", "Sp3ms", "Sp3mp", "Sp3fp", "Sp٣fs"} {
		word := slices.Clone(base)
		word[3].Morph = morph
		assert.Empty(t, NominalSuffixes(word), morph)
	}
	for _, lemma := range []string{"", "unknown", "1886D", "1886d ", "01886d", "2050c", "1930a", "3963a", "4993c", "2004"} {
		word := slices.Clone(base)
		word[3].Lemma = lemma
		assert.Empty(t, NominalSuffixes(word), lemma)
	}
	for _, prefixes := range [][]string{{"Rd"}, {"Td"}, {"To"}, {"R", "C"}, {"C", "C"}, {"R", "R"}, {"C", "R", "R"}} {
		morphs := append(slices.Clone(prefixes), "Ncmsc", "Sp3fs")
		assert.Empty(t, NominalSuffixes(nominalSegments("GEN.1.2.3", morphs...)), "%v", prefixes)
	}
	for _, morphs := range [][]string{{"R", "Sp3fs"}, {"Sp3fs"}, {"Ncmsc", "To", "Sp3fs"}, {"Ncmsc", "Sp3fs", "C"}} {
		assert.Empty(t, NominalSuffixes(nominalSegments("GEN.1.2.3", morphs...)), "%v", morphs)
	}
	assert.Empty(t, NominalSuffixes(nil))
}

func TestNominalSuffixesReferences(t *testing.T) {
	base := nominalSegments("GEN.1.2.3", "C", "R", "Ncmsc", "Sp3fs")
	for i := range base {
		invalid := []string{"", "GEN", "GEN.1.2", "GEN.1.2.3", base[i].Ref + ".1", ".1.2.3.1"}
		for _, book := range []string{"G EN", "GEN ", "\tGEN", "G\u00a0EN", "G\u2003EN"} {
			parts := strings.Split(base[i].Ref, ".")
			parts[0] = book
			invalid = append(invalid, strings.Join(parts, "."))
		}
		for part := 1; part < 5; part++ {
			for _, value := range []string{"", "0", "-1", "+1", " 1", "1 ", "１", "x", "999999999999999999999999999"} {
				parts := strings.Split(base[i].Ref, ".")
				parts[part] = value
				invalid = append(invalid, strings.Join(parts, "."))
			}
		}
		for _, ref := range invalid {
			word := slices.Clone(base)
			word[i].Ref = ref
			assert.Empty(t, NominalSuffixes(word), "index=%d ref=%q", i, ref)
		}
	}
	for _, refs := range [][]string{
		{"GEN.1.2.3.2", "GEN.1.2.3.3"}, {"GEN.1.2.3.1", "GEN.1.2.3.1"},
		{"GEN.1.2.3.2", "GEN.1.2.3.1"}, {"GEN.1.2.3.1", "GEN.1.2.3.3"},
		{"GEN.1.2.3.1", "EXO.1.2.3.2"}, {"GEN.1.2.3.1", "GEN.2.2.3.2"},
		{"GEN.1.2.3.1", "GEN.1.3.3.2"}, {"GEN.1.2.3.1", "GEN.1.2.4.2"},
		{"GEN.1.2.3.1", "GEN.01.2.3.2"}, {"GEN.1.2.3.1", "GEN.1.2.03.2"},
	} {
		word := nominalSegments("GEN.1.2.3", "Ncmsc", "Sp3fs")
		word[0].Ref, word[1].Ref = refs[0], refs[1]
		assert.Empty(t, NominalSuffixes(word), "%v", refs)
	}
	for i := range base {
		base[i].Ref = fmt.Sprintf("GEN.01.02.03.%02d", i+1)
	}
	assert.Equal(t, []NominalSuffix{{3, FeminineSingular}}, NominalSuffixes(base))
}

func TestNominalSuffixesBlocks(t *testing.T) {
	first := nominalSegments("GEN.1.1.1", "Ncmsc", "Sp3fs")
	second := nominalSegments("GEN.1.1.2", "Ncbpc", "Sp3fs")
	third := nominalSegments("EXO.2.3.4", "Ncbdc", "Sp3fs")
	for _, barrier := range [][]SourceSegment{second, {{Ref: "invalid"}}, {{Ref: "GEN.1.1"}}} {
		segments := append(slices.Clone(first), barrier...)
		segments = append(segments, first...)
		segments = append(segments, third...)
		want := []NominalSuffix{}
		if len(barrier) == 2 {
			want = append(want, NominalSuffix{3, FeminineSingular})
		}
		want = append(want, NominalSuffix{len(segments) - 1, FeminineSingular})
		assert.Equal(t, want, NominalSuffixes(segments))
	}
	for _, ref := range []string{"GEN.1.1.1", "GEN.1.1.1.x", "GEN.1.1.1.3.extra"} {
		for _, atStart := range []bool{false, true} {
			malformed := SourceSegment{Ref: ref, Lang: "H"}
			segments := append(slices.Clone(first), malformed)
			if atStart {
				segments = append([]SourceSegment{malformed}, first...)
			}
			segments = append(segments, second...)
			assert.Equal(t, []NominalSuffix{{4, FeminineSingular}}, NominalSuffixes(segments), "%q start=%v", ref, atStart)
		}
	}
	segments := append(append(slices.Clone(first), second...), third...)
	assert.Equal(t, []NominalSuffix{{1, FeminineSingular}, {3, FeminineSingular}, {5, FeminineSingular}}, NominalSuffixes(segments))
}
