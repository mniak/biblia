package byzantine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokens(t *testing.T) {
	dir := t.TempDir()
	content := "chapter,verse,text\n4,15,γη 1093 {N-NSF} 1093 {N-VSF} ζαβουλων 2194 {N-PRI}\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "MAT.csv"), []byte(content), 0o644))

	tokens, err := Tokens(dir)

	require.NoError(t, err)
	assert.Equal(t, []pipeline.Token{
		{Lang: "G", Text: "γη", Lemma: "1093", Morph: "N-NSF"},
		{Lang: "G", Text: "ζαβουλων", Lemma: "2194", Morph: "N-PRI"},
	}, tokens)
}
