package portuguese

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestObliquePronounMatrix(t *testing.T) {
	for _, lemma := range []string{"871a", "996", "4480", "413", "3807a", "5973", "5978", "854", "", "unknown", "871A", "871a ", "0996"} {
		for _, prep := range []string{"em", "entre", "para", "com", "de", "sobre", "contra", "", "-", "Em", "Entre", " em", "entre ", "em\n", "em mim", "entre nós", "a respeito de", "custom phrase"} {
			for _, suffix := range []string{"meu", "mim", "", "-", "Mim", "Meu", " meu", "mim ", "meu\n", "eu", "me", "minha", "meus", "nós", "de mim", "comigo", "Ana", "custom phrase"} {
				want := suffix
				if ((lemma == "871a" && prep == "em") || (lemma == "996" && prep == "entre")) && suffix == "meu" {
					want = "mim"
				}
				got := ObliquePronoun(lemma, prep, suffix)
				assert.Equal(t, want, got, "%q/%q/%q", lemma, prep, suffix)
				assert.Equal(t, got, ObliquePronoun(lemma, prep, got))
			}
		}
	}
}
