package portuguese

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDictionaryForm(t *testing.T) {
	for _, word := range []string{"guardar", "comer", "ir", "pôr", "levantar-se", "dar à luz"} {
		assert.True(t, DictionaryForm(word, "v"), word)
	}
	for _, word := range []string{"", "dito", "estar (bem)", "casa"} {
		assert.False(t, DictionaryForm(word, "v"), word)
	}
	assert.True(t, DictionaryForm("casa", "n"))
	assert.False(t, DictionaryForm("relevo (geografia)", "n"))
}
