package portuguese

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestComitative(t *testing.T) {
	for _, prep := range []string{"com", "", "-", "Com", " com", "com ", "com\n", "junto de", "para com", "comigo", "para", "entre", "custom"} {
		for _, suffix := range []string{"meu", "", "-", "Meu", " meu", "meu ", "meu\n", "minha", "eu", "me", "mim", "comigo", "Ana", "custom phrase"} {
			got, ok := Comitative(prep, suffix)
			eligible := prep == "com" && suffix == "meu"
			assert.Equal(t, eligible, ok, "%q/%q", prep, suffix)
			if eligible {
				assert.Equal(t, "comigo", got)
			} else {
				assert.Empty(t, got)
			}
		}
	}
}
