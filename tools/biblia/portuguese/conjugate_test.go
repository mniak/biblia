package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ pipeline.Conjugator = &conjugator{}

// withTable reads the exceptions of the translation itself, which teach the forms of "ser".
func withTable(t *testing.T, extra ...bible.VerbException) *conjugator {
	exceptions, err := pipeline.ReadVerbExceptions("../../../tables/verb-exceptions.tsv")
	require.NoError(t, err)
	c, err := Conjugator(append(exceptions, extra...)...)
	require.NoError(t, err)
	return c
}

func regular(t *testing.T) *conjugator {
	c, err := Conjugator()
	require.NoError(t, err)
	return c
}

func TestConjugate(t *testing.T) {
	tests := []struct{ base, morph, expected string }{
		{"guardar", "Vqp1cs", "guardei"}, {"guardar", "Vqp2ms", "guardaste"}, {"guardar", "Vqp3fs", "guardou"},
		{"guardar", "Vqp1cp", "guardamos"}, {"guardar", "Vqp3cp", "guardaram"}, {"guardar", "Vqw3ms", "guardou"},
		{"guardar", "Vqi3ms", "guardará"}, {"guardar", "Vqq2ms", "guardarás"}, {"guardar", "Vqi3mp", "guardarão"},
		{"guardar", "Vqh1cs", "que guarde"}, {"guardar", "Vqj3fp", "que guardem"},
		{"guardar", "Vqv2ms", "guarda"}, {"guardar", "Vqv2mp", "guardai"},
		{"guardar", "Vqrmsa", "guardando"}, {"guardar", "Vqrfpa", "guardando"},
		{"guardar", "Vqsmsa", "guardado"}, {"guardar", "Vqsfsa", "guardada"}, {"guardar", "Vqsmpc", "guardados"},
		{"guardar", "Vqsfpa", "guardadas"}, {"guardar", "Vqa", "guardar"}, {"guardar", "Vqc", "guardar"},
		{"comer", "Vqp3ms", "comeu"}, {"comer", "Vqv2fs", "come"}, {"comer", "Vqsfsa", "comida"},
		{"partir", "Vqp3ms", "partiu"}, {"partir", "Vqi1cp", "partiremos"},
		// no irregular verb is known
		{"fazer", "Vqp3ms", "fazeu"}, {"dizer", "Vqi1cs", "dizerei"},
		{"ficar", "Vqp1cs", "fiquei"}, {"ficar", "Vqj3ms", "que fique"}, {"ficar", "Vqp3ms", "ficou"},
		{"chegar", "Vqp1cs", "cheguei"}, {"começar", "Vqp1cs", "comecei"}, {"começar", "Vqj3mp", "que comecem"},
		{"vencer", "Vqj3ms", "que vença"}, {"fugir", "Vqj3ms", "que fuja"}, {"erguer", "Vqh1cs", "que erga"},
		{"levantar-se", "Vqw3fs", "se levantou"}, {"levantar-se", "Vqp1cs", "me levantei"},
		{"levantar-se", "Vqi1cp", "nos levantaremos"}, {"levantar-se", "Vqj3ms", "que se levante"},
		{"levantar-se", "Vqv2ms", "levanta-te"}, {"levantar-se", "Vqv2mp", "levantai-vos"},
		{"levantar-se", "Vqrmsa", "levantando-se"}, {"levantar-se", "Vqc", "levantar-se"},
		{"levantar-se", "Vqsmsa", "levantado"},
		{"dar à luz", "Vqw3fs", "dou à luz"}, {"dar à luz", "Vqc", "dar à luz"},
		{"pôr", "Vqsmsa", "posto"},
	}
	for _, test := range tests {
		actual, ok := regular(t).Conjugate(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
}

func TestConjugate_KeepsWhatItCannot(t *testing.T) {
	for _, test := range []struct{ base, morph string }{{"haja", "Vqj3ms"}, {"guardar", "Ncmsa"}, {"guardar", "V"}, {"", "Vqp3ms"}} {
		_, ok := regular(t).Conjugate(test.base, test.morph)
		assert.False(t, ok, "%q %s", test.base, test.morph)
	}
}

func TestPassive(t *testing.T) {
	tests := []struct{ base, morph, expected string }{
		{"guardar", "VNp3ms", "foi guardado"}, {"guardar", "VNp3fs", "foi guardada"},
		{"guardar", "VNw3mp", "foram guardados"}, {"guardar", "VNp3fp", "foram guardadas"},
		{"guardar", "VNp1cs", "fui guardado"}, {"guardar", "VNi3ms", "será guardado"},
		{"guardar", "VPi2fp", "sereis guardadas"}, {"guardar", "VNj3ms", "que seja guardado"},
		{"guardar", "VNv2ms", "sê guardado"}, {"guardar", "VNrfsa", "sendo guardada"},
		{"guardar", "VPsmpa", "guardados"}, {"guardar", "VNc", "ser guardado"},
		{"levantar-se", "VNp3ms", "foi levantado"}, {"dar à luz", "VPp3ms", "foi dado à luz"},
	}
	for _, test := range tests {
		actual, ok := withTable(t).Passive(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
	_, ok := withTable(t).Passive("haja", "VNp3ms")
	assert.False(t, ok)
}

func TestConjugate_Exceptions(t *testing.T) {
	c := withTable(t,
		bible.VerbException{Verb: "dizer", Tense: "preterite", Person: "3s", Translated: "disse"},
		bible.VerbException{Verb: "abrir", Tense: "participle", Person: "ms", Translated: "aberto"},
		bible.VerbException{Verb: "ir", Tense: "gerund", Translated: "indo"},
		bible.VerbException{Verb: "pôr", Tense: "preterite", Person: "3s", Translated: "pôs"},
		bible.VerbException{Verb: "ver", Tense: "participle", Person: "ms", Translated: "visto"},
	)
	tests := []struct{ base, morph, expected string }{
		{"dizer", "Vqw3fs", "disse"}, {"dizer", "Vqp3cp", "dizeram"},
		{"abrir", "Vqsmsa", "aberto"}, {"abrir", "Vqsfpa", "abertas"}, {"ir", "Vqrmsa", "indo"},
		{"pôr", "Vqp3ms", "pôs"}, {"ser", "Vqw3ms", "foi"}, {"ser", "Vqi3ms", "será"}, {"ser", "Vqj3ms", "que seja"},
		{"dizer a verdade", "Vqp3ms", "disse a verdade"},
	}
	for _, test := range tests {
		actual, ok := c.Conjugate(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
	passive, _ := c.Passive("ver", "VNp3fs")
	assert.Equal(t, "foi vista", passive)
}

func TestConjugator_InvalidExceptions(t *testing.T) {
	for name, exceptions := range map[string][]bible.VerbException{
		"tense":      {{Verb: "ser", Tense: "present", Person: "1s", Translated: "sou"}},
		"person":     {{Verb: "ser", Tense: "imperative", Person: "1s", Translated: "x"}},
		"duplicated": {{Verb: "ser", Tense: "gerund", Translated: "a"}, {Verb: "ser", Tense: "gerund", Translated: "b"}},
	} {
		_, err := Conjugator(exceptions...)
		assert.Error(t, err, name)
	}
}
