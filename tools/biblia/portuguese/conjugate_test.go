package portuguese

import (
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
)

var _ pipeline.Conjugator = Conjugator()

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
		actual, ok := Conjugator().Conjugate(test.base, test.morph)
		assert.True(t, ok, "%s %s", test.base, test.morph)
		assert.Equal(t, test.expected, actual, "%s %s", test.base, test.morph)
	}
}

func TestConjugate_KeepsWhatItCannot(t *testing.T) {
	for _, test := range []struct{ base, morph string }{{"haja", "Vqj3ms"}, {"guardar", "Ncmsa"}, {"guardar", "V"}, {"", "Vqp3ms"}} {
		_, ok := Conjugator().Conjugate(test.base, test.morph)
		assert.False(t, ok, "%q %s", test.base, test.morph)
	}
}
