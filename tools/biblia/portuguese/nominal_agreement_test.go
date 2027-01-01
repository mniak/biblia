package portuguese

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNominalRealization(t *testing.T) {
	tables, err := ReadTables("../../../tables")
	require.NoError(t, err)
	for _, test := range []struct {
		noun, article, possessive string
		number                    byte
		wantNoun, wantArticle     string
		wantPossessive            string
	}{
		{"mulher", "o", "", 's', "mulher", "a", ""},
		{"mulher", "o", "", 'p', "mulheres", "as", ""},
		{"filha", "", "meu", 's', "filha", "", "minha"},
		{"filha", "", "meu", 'p', "filhas", "", "minhas"},
		{"homem", "o", "", 'p', "homens", "os", ""},
		{"eira", "para o", "", 's', "eira", "para a", ""},
	} {
		noun, article, possessive, ok := tables.RealizeNominal(test.noun, test.article, test.possessive, test.number)
		require.True(t, ok, "%+v", test)
		assert.Equal(t, test.wantNoun, noun)
		assert.Equal(t, test.wantArticle, article)
		assert.Equal(t, test.wantPossessive, possessive)
	}
}

func TestNominalRealizationAbstains(t *testing.T) {
	tables, err := ReadTables("../../../tables")
	require.NoError(t, err)
	for _, test := range []struct {
		noun, article, possessive string
		number                    byte
	}{
		{"cevada", "o", "", 'p'}, {"casa", "custom article", "", 's'},
		{"casa", "", "nosso", 's'}, {"morte", "o", "", 'p'},
		{"", "o", "", 's'}, {"casa", "o", "", 'x'},
	} {
		_, _, _, ok := tables.RealizeNominal(test.noun, test.article, test.possessive, test.number)
		assert.False(t, ok, "%+v", test)
	}
}
