package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFillHebrew(t *testing.T) {
	for base, expected := range map[string][4]string{
		"falar":   {"falei", "falarão", "falai", "faladas"},
		"comer":   {"comi", "comerão", "comei", "comidas"},
		"partir":  {"parti", "partirão", "parti", "partidas"},
		"compor":  {"compus", "comporão", "componde", "compostas"},
		"pôr":     {"pus", "porão", "ponde", "postas"},
		"amar só": {"amei só", "amarão só", "amai só", "amadas só"},
	} {
		t.Run(base, func(t *testing.T) {
			stem := verbtable.Hebrew.NewStem("qal")
			require.NoError(t, FillHebrew(&stem, base))

			assert.Equal(t, expected, [4]string{
				stem.Values["perfect"]["1cs"],
				stem.Values["imperfect"]["3mp"],
				stem.Values["imperative"]["2mp"],
				stem.Values["participle_passive"]["fp"],
			})
		})
	}
}

func TestFillHebrew_NotAnInfinitive(t *testing.T) {
	stem := verbtable.Hebrew.NewStem("qal")

	assert.Error(t, FillHebrew(&stem, "casa"))
}

func TestRetargeter(t *testing.T) {
	retargeter, err := NewRetargeter("comer", "beber")
	require.NoError(t, err)

	value, ok := retargeter.Retarget("que coma")
	assert.True(t, ok)
	assert.Equal(t, "que beba", value)

	value, ok = retargeter.Retarget("fui")
	assert.False(t, ok)
	assert.Equal(t, "fui", value)

	_, err = NewRetargeter("comer", "falar")
	assert.Error(t, err)
}
