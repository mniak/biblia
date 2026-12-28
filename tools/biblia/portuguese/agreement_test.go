package portuguese

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/stretchr/testify/assert"
)

func TestTables(t *testing.T) {
	read := tables(t)

	for word, expected := range map[string]string{
		"casa": "f", "cidades": "f", "orações": "f", "luz": "f", "vozes": "f", "mãos": "f",
		"livro": "m", "dias": "m", "leões": "m", "guia": "", "guias": "",
	} {
		assert.Equal(t, expected, read.gender(word), word)
	}
	for text, expected := range map[string]string{"casa": "casas", "mão": "mãos", "voz": "vozes", "animal": "animais"} {
		assert.Equal(t, expected, read.plural(text), text)
	}
	assert.Equal(t, "boas", read.inflect("bom", "fp"))
	assert.Equal(t, "guardadas", read.inflect("guardado", "fp"))
	assert.Equal(t, classArticle, read.classOf("as"))

	// without tables every word follows the rules
	assert.Equal(t, "m", Tables{}.gender("luz"))
	assert.Equal(t, "bons", Tables{}.inflect("bom", "mp"))
}

func TestAgree(t *testing.T) {
	// each segment is written as word:morph:translation
	tests := []struct {
		segments []string
		expected string
	}{
		{[]string{"1:Acfdc:dois", "2:Ncfpc:nora"}, "duas noras"},
		{[]string{"1:Ncfpc:filha", "1:Sp1cs:meu"}, "filhas minhas"},
		{[]string{"1:Ncfsc:sogra", "1:Sp3fs:ela"}, "sogra dela"},
		{[]string{"1:R:para", "1:Sp1cs:meu"}, "para mim"},
		{[]string{"1:R:com", "1:Sp1cs:meu"}, "comigo"},
		{[]string{"1:Vhp3ms:restabeleceu", "1:Sp1cs:eu"}, "restabeleceu-me"},
		{[]string{"1:Tn:não", "2:Vqj2ms:que temas"}, "não temas"},
		{[]string{"1:R:em", "1:Td:o", "1:Ncmsa:caminho"}, "no caminho"},
		{[]string{"1:Td:o", "1:Vqrmpa:que morrem"}, "os que morrem"},
		{[]string{"1:Td:o", "1:Ncmpa:cevada"}, "a cevada"},
		{[]string{"1:Ncmsc:todo", "2:Td:o", "2:Ncfsa:cidade"}, "toda a cidade"},
		{[]string{"1:Ncmsc:todo", "2:Tr:que"}, "tudo que"},
		{[]string{"1:Td:o", "1:Ncmsa:dia", "2:Td:o", "2:Pdxms:este"}, "o dia este"},
		{[]string{"1:Ncmpc:Deus", "1:Sp1cs:meu"}, "Deus meu"},
	}
	for _, test := range tests {
		var segments []bible.Segment
		for i, s := range test.segments {
			parts := strings.SplitN(s, ":", 3)
			segments = append(segments, bible.Segment{
				Ref: fmt.Sprintf("RUT.1.1.%s.%d", parts[0], i), Morph: parts[1], Translation: parts[2],
			})
		}

		regular(t).Agree(segments)

		var got []string
		for _, s := range segments {
			if s.Translation != omit {
				got = append(got, s.Translation)
			}
		}
		assert.Equal(t, test.expected, strings.Join(got, " "), "%v", test.segments)
	}
}
