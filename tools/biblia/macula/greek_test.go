package macula

import (
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseGreek(t *testing.T) {
	table := "xml:id\tref\tclass\ttype\tnormalized\tlemma\tmorph\tgloss\n" +
		"n1\tMAT 1:1!3\tnoun\tproper\tἸησοῦ\tἸησοῦς\tN-GSM\tof Jesus\n"

	tokens, err := ParseGreek(strings.NewReader(table))

	require.NoError(t, err)
	assert.Equal(t, []pipeline.Token{{
		Ref: "MAT 1:1!3", WordID: "n1", Lang: "G", Text: "Ἰησοῦ", Lemma: "Ἰησοῦς", Morph: "Np-GSM", English: "of Jesus",
	}}, tokens)
}
