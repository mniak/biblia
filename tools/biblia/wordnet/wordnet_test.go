package wordnet

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lexicon(t *testing.T, entries string) Lexicon {
	l, err := Parse(strings.NewReader("<LexicalResource><Lexicon>" + entries + "</Lexicon></LexicalResource>"))
	require.NoError(t, err)
	return l
}

func entry(text, pos string, synsets ...string) string {
	s := `<LexicalEntry><Lemma writtenForm="` + text + `" partOfSpeech="` + pos + `"/>`
	for _, synset := range synsets {
		s += `<Sense synset="x-` + synset + `"/>`
	}
	return s + "</LexicalEntry>"
}

func TestSuggest(t *testing.T) {
	english := lexicon(t,
		`<LexicalEntry><Lemma writtenForm="say" partOfSpeech="v"/><Form writtenForm="said"/>
			<Sense synset="en-00000002-v"><Count>1</Count></Sense>
			<Sense synset="en-00000001-v"><Count>9</Count></Sense></LexicalEntry>`+
			entry("answer", "v", "00000003-v")+
			entry("rule", "v", "00000004-v")+
			entry("day", "n", "00000005-n")+
			entry("good", "s", "00000006-s"))
	target := lexicon(t,
		entry("falar", "v", "00000001-v")+
			entry("dizer", "v", "00000001-v", "00000002-v")+
			entry("alegar", "v", "00000002-v")+
			entry("responder", "v", "00000003-v")+
			entry("governar", "v", "00000004-v")+
			entry("dia", "n", "00000005-n")+
			entry("bom", "a", "00000006-a"))
	accept := func(string, string) bool { return true }

	for _, c := range []struct {
		glosses []string
		pos     string
		want    string
	}{
		{[]string{"said"}, "v", "dizer"},
		{[]string{"and.he.said"}, "v", "dizer"},
		{[]string{"answered", "said"}, "v", "responder"},
		{[]string{"ruled"}, "v", "governar"},
		{[]string{"the.days"}, "n", "dia"},
		{[]string{"good"}, "a", "bom"},
		{[]string{"unknown", "days"}, "n", "dia"},
		{[]string{"days"}, "v", ""},
		{[]string{"said answered"}, "v", ""},
		{nil, "n", ""},
	} {
		assert.Equal(t, c.want, Suggest(english, target, c.glosses, c.pos, accept), "%v", c.glosses)
	}
	assert.Equal(t, "falar", Suggest(english, target, []string{"said"}, "v", func(w, _ string) bool { return w == "falar" }))
}
