package verbtable

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sample(t *testing.T) (Table, string) {
	stem := Hebrew.NewStem("qal")
	stem.Base = "dizer"
	stem.Values["perfect"]["1cs"] = "disse"
	table := Table{Lemma: "559", Headword: "אָמַר", Stems: []Stem{stem}}
	data, err := Hebrew.Marshal(table)
	require.NoError(t, err)
	return table, string(data)
}

func TestMarshal_KeepsTheOrderOfPersons(t *testing.T) {
	_, data := sample(t)

	previous := 0
	for _, key := range []string{"perfect:", "1cs:", "2ms:", "2fs:", "3ms:", "3fs:", "1cp:", "2mp:", "2fp:", "3cp:", "weqatal:"} {
		position := strings.Index(data[previous:], key)
		require.GreaterOrEqual(t, position, 0, key)
		previous += position
	}
}

func TestUnmarshal_RoundTrip(t *testing.T) {
	table, data := sample(t)

	read, err := Hebrew.Unmarshal([]byte(data))
	require.NoError(t, err)
	again, err := Hebrew.Marshal(read)
	require.NoError(t, err)

	assert.Equal(t, data, string(again))
	assert.Equal(t, table.Stems[0].Values["perfect"]["1cs"], read.Stems[0].Values["perfect"]["1cs"])
}

func TestUnmarshal_RejectsWrongKeys(t *testing.T) {
	_, data := sample(t)

	for name, broken := range map[string]string{
		"out of order":   strings.Replace(strings.Replace(data, "1cs:", "tmp:", 1), "2ms:", "1cs:", 1),
		"missing slot":   strings.Replace(data, "    3fs: \"\"\n", "", 1),
		"unknown stem":   strings.Replace(data, "qal:", "qual:", 1),
		"duplicated key": strings.Replace(data, "2fs:", "2ms:", 1),
	} {
		t.Run(name, func(t *testing.T) {
			require.NotEqual(t, data, broken)
			_, err := Hebrew.Unmarshal([]byte(broken))
			assert.Error(t, err)
		})
	}
}
