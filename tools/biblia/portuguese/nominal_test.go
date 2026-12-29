package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/stretchr/testify/assert"
)

func TestNominalPossessiveMatrix(t *testing.T) {
	rows := []struct {
		referent hebrew.Referent
		values   map[string]string
	}{
		{hebrew.MasculineSingular, map[string]string{"ele": "dele", "dele": "dele"}},
		{hebrew.FeminineSingular, map[string]string{"ela": "dela", "dela": "dela"}},
		{hebrew.MasculinePlural, map[string]string{"eles": "deles", "deles": "deles"}},
		{hebrew.FemininePlural, map[string]string{"elas": "delas", "eles": "delas", "delas": "delas"}},
		{hebrew.UnknownReferent, nil}, {hebrew.Referent(255), nil},
	}
	for _, row := range rows {
		for _, host := range []string{"mulher", "filho", "voz", "olho", "presença", "Deus", "mãe", "ma\u0303e", "a\u0301\u0327", "Arbitrária", "家"} {
			for _, suffix := range []string{"ele", "dele", "ela", "dela", "eles", "deles", "elas", "delas", "", "-", "seu", "sua", "de ela", "Ana", "outra escolha", "Ela", " ela", "ela ", "ela\n", "\xff"} {
				want, ok := row.values[suffix]
				if !ok {
					want = suffix
				}
				got := NominalPossessive(row.referent, host, suffix)
				assert.Equal(t, want, got, "referent=%d host=%q suffix=%q", row.referent, host, suffix)
				assert.Equal(t, got, NominalPossessive(row.referent, host, got))
			}
		}
	}
}

func TestNominalPossessiveHostGuard(t *testing.T) {
	for _, host := range []string{"", "-", "sogra dela", "a mãe", "mãe de família", "guarda-chuva", " mãe", "mãe ", "mãe\u00a0", "mãe\u2003", "mãe\t", "mãe\n", "mãe\x00", "mãe2", "2mãe", "mãe.", "mãe_", "\u0303mae", "\xff", "mãe\xff", "👩", "mãe\u200d"} {
		assert.Equal(t, "ela", NominalPossessive(hebrew.FeminineSingular, host, "ela"), "%q", host)
	}
}
