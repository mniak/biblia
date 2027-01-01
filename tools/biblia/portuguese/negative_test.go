package portuguese

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/mniak/biblia/tools/biblia/verbtable"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNegativeJussiveRegularAndIsolation(t *testing.T) {
	c := regular(t)
	beforePronouns := maps.Clone(c.tables.pronouns)
	beforeParticles := maps.Clone(c.tables.particles)
	forms := maps.Clone(c.table)
	_, suggestions, err := VerbTable("levantar-se", c.tables)
	require.NoError(t, err)
	negative := c.WithNegativeJussive("não")
	for repeat := 0; repeat < 3; repeat++ {
		for _, test := range []struct{ base, morph, affirmative, negative string }{
			{"guardar", "Vqj2ms", "que guardes", "guardes"},
			{"guardar", "Vqj3fp", "que guardem", "guardem"},
			{"levantar-se para que veja", "Vqj2fs", "que te levantes para que veja", "te levantes para que veja"},
			{"guardar", "Vqh1cs", "que guarde", "que guarde"},
			{"guardar", "Vqv2ms", "guarda", "guarda"},
			{"guardar", "Vqp3ms", "guardou", "guardou"},
			{"guardar", "Vqc", "guardar", "guardar"},
			{"guardar", "Vqsfp", "guardadas", "guardadas"},
		} {
			got, ok := negative.Conjugate(test.base, test.morph)
			assert.True(t, ok)
			assert.Equal(t, test.negative, got)
			got, ok = c.Conjugate(test.base, test.morph)
			assert.True(t, ok)
			assert.Equal(t, test.affirmative, got)
		}
	}
	for _, translation := range []string{"", "-", "Não", "nunca", "de modo algum", " não", "não ", "não\n", "não mesmo"} {
		view := negative.WithNegativeJussive(translation)
		got, ok := view.Conjugate("guardar", "Vqj2ms")
		assert.True(t, ok)
		assert.Equal(t, "que guardes", got, translation)
	}
	for _, morph := range []string{"Vqrmsa", "Vqrfpa"} {
		want, wantOK := c.Relative("guardar", morph)
		got, ok := negative.Relative("guardar", morph)
		assert.Equal(t, wantOK, ok)
		assert.Equal(t, want, got)
	}
	for _, base := range []string{"que fique", "", "-"} {
		want, wantOK := c.Conjugate(base, "Vqj2ms")
		got, ok := negative.Conjugate(base, "Vqj2ms")
		assert.Equal(t, wantOK, ok)
		assert.Equal(t, want, got)
	}
	_, after, err := VerbTable("levantar-se", negative.tables)
	require.NoError(t, err)
	assert.Equal(t, suggestions, after)
	assert.Equal(t, beforePronouns, c.tables.pronouns)
	assert.Equal(t, beforeParticles, c.tables.particles)
	assert.Equal(t, forms, c.table)
	assert.False(t, c.negativeJussive)
	assert.True(t, negative.negativeJussive)
}

func TestNegativeJussiveConfiguredParticle(t *testing.T) {
	for _, particle := range []string{"que", "", "talvez mesmo"} {
		t.Run(particle, func(t *testing.T) {
			tables := tables(t)
			tables.particles[particleSubjunctive] = particle
			c, err := Conjugator(tables)
			require.NoError(t, err)
			negative := c.WithNegativeJussive("não")
			got, ok := negative.Conjugate("guardar que talvez mesmo", "Vqj2ms")
			assert.True(t, ok)
			assert.Equal(t, "guardes que talvez mesmo", got)
			want := "guardes que talvez mesmo"
			if particle != "" {
				want = particle + " " + want
			}
			got, ok = c.Conjugate("guardar que talvez mesmo", "Vqj2ms")
			assert.True(t, ok)
			assert.Equal(t, want, got)
			assert.Equal(t, particle, tables.particles[particleSubjunctive])
		})
	}
}

func TestNegativeJussiveFilledForms(t *testing.T) {
	for _, form := range []string{"jussive", "cohortative"} {
		for _, text := range []string{"que te ergas", "talvez mesmo te ergas", "literal"} {
			c, err := Conjugator(tables(t), bible.VerbForm{Verb: "levantar-se", Form: form, Person: "2s", Translated: text})
			require.NoError(t, err)
			got, ok := c.WithNegativeJussive("não").Conjugate("levantar-se para que veja", "Vqj2fs")
			assert.True(t, ok)
			assert.Equal(t, text+" para que veja", got)
		}
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pôr.yaml"), []byte("jussive:\n  2s: que ponhas\ncohortative:\n  3p: que ponham\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "repor.yaml"), []byte("template: pôr\n"), 0o644))
	forms, err := verbtable.ReadDir(dir)
	require.NoError(t, err)
	tables := tables(t)
	tables.particles[particlePassive] = "repor"
	c, err := Conjugator(tables, forms...)
	require.NoError(t, err)
	for _, test := range []struct{ morph, want string }{{"Vqj2fs", "que reponhas"}, {"Vqj3mp", "que reponham"}} {
		got, ok := c.WithNegativeJussive("não").Conjugate("repor para que veja", test.morph)
		assert.True(t, ok)
		assert.Equal(t, test.want+" para que veja", got)
		want, wantOK := c.Passive("guardar para que veja", test.morph)
		got, ok = c.WithNegativeJussive("não").Passive("guardar para que veja", test.morph)
		assert.Equal(t, wantOK, ok)
		assert.Equal(t, want, got)
		assert.Contains(t, got, test.want)
	}
}

func TestNegativeJussivePassiveComponents(t *testing.T) {
	for _, test := range []struct {
		name  string
		forms []bible.VerbForm
		want  string
	}{
		{"regular", nil, "guardem abertas para que veja"},
		{"filled participle", []bible.VerbForm{{Verb: "abrir", Form: "participle_passive", Person: "fp", Translated: "que protegidas"}}, "guardem que protegidas para que veja"},
		{"filled auxiliary", []bible.VerbForm{{Verb: "guardar", Form: "jussive", Person: "3p", Translated: "que fiquem"}}, "que fiquem abertas para que veja"},
		{"equivalent auxiliary", []bible.VerbForm{{Verb: "guardar", Form: "cohortative", Person: "3p", Translated: "que fiquem"}}, "que fiquem abertas para que veja"},
	} {
		t.Run(test.name, func(t *testing.T) {
			tables := tables(t)
			tables.particles[particlePassive] = "guardar"
			forms := append([]bible.VerbForm{{Verb: "abrir", Form: "participle_passive", Person: "ms", Translated: "aberto"}}, test.forms...)
			c, err := Conjugator(tables, forms...)
			require.NoError(t, err)
			got, ok := c.WithNegativeJussive("não").Passive("abrir para que veja", "VNj3fp")
			assert.True(t, ok)
			assert.Equal(t, test.want, got)
			got, ok = c.WithNegativeJussive("não").Passive("fechar cedo", "VNj2fs")
			assert.True(t, ok)
			assert.Equal(t, "guardes fechada cedo", got)
		})
	}
	c := withTable(t)
	for _, morph := range []string{"VNj2fs", "VNj3ms"} {
		want, wantOK := c.Passive("saber", morph)
		got, ok := c.WithNegativeJussive("não").Passive("saber", morph)
		assert.Equal(t, wantOK, ok)
		assert.Equal(t, want, got)
		assert.Contains(t, got, "que ")
	}
}
