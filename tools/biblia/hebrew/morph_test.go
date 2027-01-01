package hebrew

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMorphNounQueries(t *testing.T) {
	morph := ParseMorph("Ncfpc")
	assert.True(t, morph.IsCommonNoun())
	assert.True(t, morph.IsFeminine())
	assert.True(t, morph.IsPlural())
	assert.True(t, morph.IsConstruct())
	assert.False(t, morph.IsMasculine())
	assert.False(t, morph.IsSingular())
	assert.False(t, morph.IsAbsolute())
	number, ok := morph.Number()
	assert.True(t, ok)
	assert.Equal(t, byte('p'), number)

	masculineDual := ParseMorph("Ncmda")
	assert.True(t, masculineDual.IsMasculine())
	assert.True(t, masculineDual.IsDual())
	assert.True(t, masculineDual.IsAbsolute())
	common := ParseMorph("Ncbsa")
	assert.True(t, common.IsCommonGender())
	assert.True(t, common.IsSingular())
}

func TestMorphSuffixQueries(t *testing.T) {
	for _, raw := range []string{"Sp1cs", "Sp2fs", "Sp2ms"} {
		morph := ParseMorph(raw)
		assert.True(t, morph.IsSuffix(), raw)
		assert.True(t, morph.IsSingular(), raw)
		assert.False(t, morph.IsPlural(), raw)
	}
	assert.True(t, ParseMorph("Sp1cs").IsFirstPerson())
	assert.True(t, ParseMorph("Sp2fs").IsSecondPerson())
	assert.True(t, ParseMorph("Sp2fs").IsFeminine())
	assert.True(t, ParseMorph("Sp2ms").IsMasculine())
	assert.True(t, ParseMorph("Sp3mp").IsThirdPerson())
	assert.True(t, ParseMorph("Sp3mp").IsPlural())
	assert.True(t, ParseMorph("Td").IsDefiniteArticle())
	assert.True(t, ParseMorph("C").IsConjunction())
	assert.True(t, ParseMorph("R").IsPreposition())
}

func TestMorphNounQueriesRejectInvalidCodes(t *testing.T) {
	for _, raw := range []string{"", "N", "Np", "Ncms", "Ncxsc", "Ncmsx", "Ncmsz", "Vqp3ms", "ncfsc"} {
		morph := ParseMorph(raw)
		assert.Equal(t, raw, morph.Raw())
		assert.False(t, morph.IsCommonNoun(), raw)
		assert.False(t, morph.IsMasculine(), raw)
		assert.False(t, morph.IsFeminine(), raw)
		assert.False(t, morph.IsCommonGender(), raw)
		assert.False(t, morph.IsSingular(), raw)
		assert.False(t, morph.IsPlural(), raw)
		assert.False(t, morph.IsDual(), raw)
		assert.False(t, morph.IsConstruct(), raw)
		assert.False(t, morph.IsAbsolute(), raw)
		_, ok := morph.Number()
		assert.False(t, ok, raw)
	}
}
