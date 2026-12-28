package translate

import (
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/wordnet"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggester(t *testing.T) {
	lexicon := func(words ...[2]string) wordnet.Lexicon {
		source := "<LexicalResource>"
		for _, w := range words {
			source += `<LexicalEntry><Lemma writtenForm="` + w[0] + `" partOfSpeech="n"/><Sense synset="x-` + w[1] + `-n"/></LexicalEntry>`
		}
		l, err := wordnet.Parse(strings.NewReader(source + "</LexicalResource>"))
		require.NoError(t, err)
		return l
	}
	english := lexicon([2]string{"Ruth", "00000001"}, [2]string{"ruth", "00000002"}, [2]string{"house", "00000003"})
	target := lexicon([2]string{"Babe Rute", "00000001"}, [2]string{"Rute", "00000001"}, [2]string{"compaixão", "00000002"}, [2]string{"casa", "00000003"})

	name := pipeline.GlossaryEntry{Lemma: "Ruth", Class: pipeline.ClassName}
	noun := pipeline.GlossaryEntry{Lemma: "house", Class: pipeline.ClassNoun}
	onlyCommon := pipeline.GlossaryEntry{Lemma: "house", Class: pipeline.ClassName}
	glosses := func(e pipeline.GlossaryEntry) []string { return []string{e.Lemma} }

	words := suggester(english, target, glosses, false)
	assert.Empty(t, words(name))
	assert.Equal(t, "casa", words(noun))

	names := suggester(english, target, glosses, true)
	assert.Equal(t, "Rute", names(name))
	assert.Empty(t, names(noun))
	assert.Empty(t, names(onlyCommon))
}
