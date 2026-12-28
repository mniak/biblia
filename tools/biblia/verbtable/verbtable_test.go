package verbtable

import (
	"os"
	"testing"

	"github.com/mniak/biblia/tools/biblia/bible"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTables(t *testing.T) {
	dir := t.TempDir()
	path := Path(dir, "dizer")
	regular := []bible.VerbForm{{Verb: "dizer", Form: "perfect", Person: "3s", Translated: "dizeu"}}

	require.NoError(t, Update(path, regular))
	forms, err := ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, forms)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), `3s: "" # dizeu`)

	require.NoError(t, os.WriteFile(path, []byte("perfect:\n  3s: disse\njussive:\n  1s: que diga\nparticiple_active: dizendo\n"), 0o644))
	require.NoError(t, Update(path, regular))
	forms, err = ReadDir(dir)
	require.NoError(t, err)
	assert.ElementsMatch(t, []bible.VerbForm{
		{Verb: "dizer", Form: "perfect", Person: "3s", Translated: "disse"},
		{Verb: "dizer", Form: "jussive", Person: "1s", Translated: "que diga"},
		{Verb: "dizer", Form: "participle_active", Translated: "dizendo"},
	}, forms)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), `3s: "disse" # dizeu`)

	for _, invalid := range []string{"present:\n  3s: x\n", "perfect:\n  3fs: x\n", "imperative:\n  1s: x\n", "perfect: x\n"} {
		require.NoError(t, os.WriteFile(path, []byte(invalid), 0o644))
		_, err = ReadDir(dir)
		assert.Error(t, err, invalid)
		assert.Error(t, Update(path, regular), invalid)
	}
}
