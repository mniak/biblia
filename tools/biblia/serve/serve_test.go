package serve

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServer(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "RUT"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte("<body>home</body>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "RUT", "1.html"), []byte("<body>one</body>"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "style.css"), []byte("body{}"), 0o644))
	server := New(dir)
	http := httptest.NewServer(server)
	defer http.Close()

	get := func(path string) (int, string) {
		response, err := http.Client().Get(http.URL + path)
		require.NoError(t, err)
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		return response.StatusCode, string(body)
	}

	for path, content := range map[string]string{"/": "home", "/index.html": "home", "/RUT/1.html": "one"} {
		status, body := get(path)
		assert.Equal(t, 200, status, path)
		assert.Contains(t, body, content, path)
		assert.Contains(t, body, reloadPath, path)
	}
	_, style := get("/style.css")
	assert.Equal(t, "body{}", style)
	status, _ := get("/missing.html")
	assert.Equal(t, 404, status)
}

func TestServer_Reload(t *testing.T) {
	server := New(t.TempDir())
	test := httptest.NewServer(server)
	defer test.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, test.URL+reloadPath, nil)
	require.NoError(t, err)
	response, err := test.Client().Do(request)
	require.NoError(t, err)
	defer response.Body.Close()

	reader := bufio.NewReader(response.Body)
	event := func() string {
		line, err := reader.ReadString('\n')
		require.NoError(t, err)
		_, err = reader.ReadString('\n')
		require.NoError(t, err)
		return line
	}

	first := event()
	server.Reload()

	assert.NotEqual(t, first, event())
}

func TestWatch(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	changes := make(chan struct{}, 10)
	go Watch(ctx, dir, 10*time.Millisecond, func() { changes <- struct{}{} })
	time.Sleep(50 * time.Millisecond)

	require.NoError(t, os.WriteFile(filepath.Join(dir, "glossary.tsv"), []byte("a"), 0o644))

	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("change not detected")
	}
}
