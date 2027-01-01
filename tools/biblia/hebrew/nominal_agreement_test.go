package hebrew

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func agreementSegments(morphs ...string) []SourceSegment {
	segments := make([]SourceSegment, len(morphs))
	for i, morph := range morphs {
		segments[i] = SourceSegment{Ref: "RUT.1.1.1." + string(rune('1'+i)), Lang: "H", Morph: morph, Lemma: "lemma"}
	}
	return segments
}

func TestNominalAgreements(t *testing.T) {
	got := NominalAgreements(agreementSegments("C", "Td", "Ncfsc", "Sp1cs"))
	assert.Equal(t, []NominalAgreement{{ArticleIndex: 1, NounIndex: 2, SuffixIndex: 3, Number: 's'}}, got)
	got = NominalAgreements(agreementSegments("Td", "Ncfpc"))
	assert.Equal(t, []NominalAgreement{{ArticleIndex: 0, NounIndex: 1, SuffixIndex: -1, Number: 'p'}}, got)
	got = NominalAgreements(agreementSegments("Td", "Ncfpa"))
	assert.Equal(t, []NominalAgreement{{ArticleIndex: 0, NounIndex: 1, SuffixIndex: -1, Number: 'p'}}, got)
}

func TestNominalAgreementsExcludeCrossWordAndInvalidHosts(t *testing.T) {
	for _, morphs := range [][]string{
		{"Td", "Np"}, {"Td", "Ncmsc", "C"},
		{"Td", "Vqc"}, {"Ncfsc", "Sp3fs"}, {"Ncfsc", "Sp1cp"},
		{"Ncfsc", "C", "Sp1cs"}, {"Td", "Ncfsc", "Sp1cs", "C"},
	} {
		assert.Empty(t, NominalAgreements(agreementSegments(morphs...)), "%v", morphs)
	}
	segments := agreementSegments("Td", "Ncfsc")
	segments[1].Ref = "RUT.1.1.2.1"
	assert.Empty(t, NominalAgreements(segments))
}
