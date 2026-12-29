package portuguese

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFirstPersonPrepositionalPronoun(t *testing.T) {
	for _, prep := range []string{"para", "", "-", "Para", " para", "para ", "para\n", "a", "contra", "até", "com", "entre", "de", "em", "junto de", "para com", "para mim", "custom phrase"} {
		for _, suffix := range []string{"meu", "mim", "", "-", "eu", "me", "minha", "meus", "nosso", "nós", "de mim", "Meu", "Mim", " meu", "mim ", "meu\n", "Ana", "custom phrase"} {
			want := suffix
			if prep == "para" && suffix == "meu" {
				want = "mim"
			}
			got := FirstPersonPrepositionalPronoun(prep, suffix)
			assert.Equal(t, want, got, "prep=%q suffix=%q", prep, suffix)
			assert.Equal(t, got, FirstPersonPrepositionalPronoun(prep, got))
		}
	}
}
