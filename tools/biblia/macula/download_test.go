package macula

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDownload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("abc"))
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "sub", "table.tsv")
	const sum = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	assert.Error(t, download(path, server.URL, "wrong", io.Discard))
	assert.NoFileExists(t, path)

	require.NoError(t, download(path, server.URL, sum, io.Discard))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "abc", string(data))

	require.NoError(t, download(path, "http://invalid.invalid", sum, io.Discard))
}
