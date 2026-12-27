package wordnet

import (
	"archive/tar"
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/ulikunitz/xz"
)

func TestReadArchive(t *testing.T) {
	var buffer bytes.Buffer
	compressed, err := xz.NewWriter(&buffer)
	require.NoError(t, err)
	archive := tar.NewWriter(compressed)
	for _, file := range [][2]string{
		{"pt/._pt.xml", "\x00\x05"},
		{"pt/README", "text"},
		{"pt/pt.xml", "<LexicalResource>" + entry("casa", "n", "00000001-n") + "</LexicalResource>"},
	} {
		require.NoError(t, archive.WriteHeader(&tar.Header{Name: file[0], Mode: 0o644, Size: int64(len(file[1]))}))
		_, err := archive.Write([]byte(file[1]))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	require.NoError(t, compressed.Close())

	l, err := ReadArchive(&buffer)

	require.NoError(t, err)
	assert.Equal(t, []string{"casa"}, l.words["00000001-n"])
}
