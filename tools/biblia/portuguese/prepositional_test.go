package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/stretchr/testify/assert"
)

func TestPrepositionalPronounMatrices(t *testing.T) {
	for _, row := range []struct {
		referent hebrew.Referent
		values   map[string]string
	}{
		{hebrew.MasculineSingular, map[string]string{"ele": "ele", "dele": "ele"}},
		{hebrew.FeminineSingular, map[string]string{"ela": "ela", "dela": "ela"}},
		{hebrew.MasculinePlural, map[string]string{"eles": "eles", "deles": "eles"}},
		{hebrew.FemininePlural, map[string]string{"elas": "elas", "eles": "elas", "delas": "elas"}},
		{hebrew.UnknownReferent, nil}, {hebrew.Referent(255), nil},
	} {
		for _, lemma := range []string{"3807a", "413", "5973", "854", "", "unknown", "3807A", "0413", "854 "} {
			for _, prep := range []string{"para", "com", "", "-", "a", "de", "em", "sobre", "depois", "junto de", "para com", "com ele", "nele", "arbitrary", "Para", "Com", " para", "com ", "para\n"} {
				eligible := ((lemma == "3807a" || lemma == "413") && prep == "para") || ((lemma == "5973" || lemma == "854") && prep == "com")
				for _, suffix := range []string{"ele", "dele", "ela", "dela", "eles", "deles", "elas", "delas", "", "-", "seu", "sua", "Ana", "custom phrase", "com ele", "de ele", "Ele", " dele", "dele ", "ele\n"} {
					want := suffix
					if value, ok := row.values[suffix]; eligible && ok {
						want = value
					}
					got := PrepositionalPronoun(row.referent, lemma, prep, suffix)
					assert.Equal(t, want, got, "referent=%d lemma=%q prep=%q suffix=%q", row.referent, lemma, prep, suffix)
					assert.Equal(t, got, PrepositionalPronoun(row.referent, lemma, prep, got))
				}
			}
		}
	}
}
