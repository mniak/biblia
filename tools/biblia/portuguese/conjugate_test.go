package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ pipeline.Conjugator = &conjugator{}

const tablesDir = "../../../tables"

func tables(t *testing.T) Tables {
	read, err := ReadTables(tablesDir)
	require.NoError(t, err)
	return read
}

// withTable reads the tables of the translation itself, which teach the irregular verbs.
func withTable(t *testing.T, extra ...bible.VerbForm) *conjugator {
	exceptions, err := verbtable.ReadDir(tablesDir + "/verbs")
	require.NoError(t, err)
	c, err := Conjugator(tables(t), append(exceptions, extra...)...)
	require.NoError(t, err)
	return c
}

// regular knows no verb: every form follows the rules.
func regular(t *testing.T) *conjugator {
	c, err := Conjugator(tables(t))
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
		// no particular verb is known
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

func TestConjugate_Tables(t *testing.T) {
	filled := func(verb, form, person, word string) bible.VerbForm {
		return bible.VerbForm{Verb: verb, Form: form, Person: person, Translated: word}
	}
	c := withTable(t,
		filled("dizer", "perfect", "3s", "disse"),
		filled("dizer", "weqatal", "3s", "dirá"),
		filled("dizer", "cohortative", "1s", "que eu diga"),
		filled("dizer", "jussive", "3s", "que diga"),
		filled("dizer", "participle_active", "", "dizente"),
		filled("dizer", "infinitive_construct", "", "o dizer"),
		filled("abrir", "participle_passive", "ms", "aberto"),
		filled("ver", "participle_passive", "ms", "visto"),
		filled("levantar-se", "perfect", "3s", "ergueu-se"),
		filled("ir", "wayyiqtol", "3s", "foi"),
		filled("ir", "perfect", "3s", "ia"),
	)
	tests := []struct{ base, morph, expected string }{
		{"dizer", "Vqp3ms", "disse"}, {"dizer", "Vqp3fs", "disse"}, {"dizer", "Vqw3ms", "disse"},
		{"dizer", "Vqp3cp", "disseram"}, {"dizer", "Vqi3ms", "dirá"}, {"dizer", "Vqq3fs", "dirá"},
		{"dizer", "Vqj3ms", "que diga"}, {"dizer", "Vqh1cs", "que eu diga"}, {"dizer", "Vqrmpa", "dizente"},
		{"dizer", "Vqc", "o dizer"}, {"dizer", "Vqa", "dizer"}, {"dizer a verdade", "Vqp3ms", "disse a verdade"},
		{"abrir", "Vqsmsa", "aberto"}, {"abrir", "Vqsfpa", "abertas"},
		{"levantar-se", "Vqp3ms", "ergueu-se"}, {"levantar", "Vqp3ms", "levantou"},
		{"ir", "Vqw3ms", "foi"}, {"ir", "Vqp3ms", "ia"},
		{"ser", "Vqw3ms", "foi"}, {"ser", "Vqi3ms", "será"}, {"ser", "Vqj3ms", "que seja"},
		{"ser", "Vqh1cp", "que sejamos"}, {"ser", "Vqv2fs", "sê"},
	}
	for _, test := range tests {
		actual, ok := c.Conjugate(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
	passive, _ := c.Passive("ver", "VNp3fs")
	assert.Equal(t, "foi vista", passive)
}

func TestConjugate_IrregularTables(t *testing.T) {
	tests := []struct{ base, morph, expected string }{
		{"fazer", "Vqw3ms", "fez"}, {"dizer", "Vqi1cs", "direi"}, {"vir", "Vqw3mp", "vieram"},
		{"satisfazer", "Vqp3ms", "satisfez"}, {"satisfazer", "Vqj3ms", "que satisfaça"}, {"repor", "Vqp3ms", "repôs"},
		{"ter sede", "Vqp2ms", "tiveste sede"}, {"construir", "Vqp3cp", "construíram"},
		{"pôr", "Vqsmsa", "posto"}, {"repor", "Vqsfsa", "reposta"}, {"dar à luz", "Vqw3fs", "deu à luz"},
	}
	for _, test := range tests {
		actual, ok := withTable(t).Conjugate(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
	for base, expected := range map[string]string{"ver": "que vê", "manter": "que mantém", "guardar": "que guarda"} {
		actual, _ := withTable(t).Relative(base, "Vqrmsa")
		assert.Equal(t, expected, actual, base)
	}
}

func TestConjugator_InvalidForm(t *testing.T) {
	_, err := Conjugator(Tables{}, bible.VerbForm{Verb: "ser", Form: "gerund", Person: "1s", Translated: "sendo"})
	assert.Error(t, err)
}

func TestVerbTable(t *testing.T) {
	name, forms, err := VerbTable("levantar-se cedo", tables(t))
	require.NoError(t, err)
	assert.Equal(t, "levantar-se", name)
	got := map[string]string{}
	for _, f := range forms {
		got[f.Form+" "+f.Person] = f.Translated
	}
	for slot, want := range map[string]string{
		"perfect 1s": "me levantei", "imperfect 3p": "se levantarão", "jussive 2p": "que vos levanteis",
		"imperative 2s": "levanta-te", "participle_active ": "levantando-se", "participle_passive fp": "levantadas",
		"infinitive_construct ": "levantar-se",
	} {
		assert.Equal(t, want, got[slot], slot)
	}

	name, _, err = VerbTable("pôr", tables(t))
	require.NoError(t, err)
	assert.Equal(t, "pôr", name)
	_, _, err = VerbTable("casa", tables(t))
	assert.Error(t, err)
}
