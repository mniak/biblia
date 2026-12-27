// Package serve is a development server that rebuilds the site when the tables change
// and reloads the open pages.
package serve

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const reloadPath = "/__reload"

var processStart = time.Now().UnixNano()

const reloadScript = `<script>
(() => {
  let version;
  new EventSource("` + reloadPath + `").onmessage = (event) => {
    if (version !== undefined && version !== event.data) location.reload();
    version = event.data;
  };
})();
</script>
`

type Server struct {
	dir string

	mu      sync.Mutex
	version int
	changed chan struct{}
}

func New(dir string) *Server {
	return &Server{dir: dir, changed: make(chan struct{})}
}

// Reload tells every open page to reload.
func (s *Server) Reload() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.version++
	close(s.changed)
	s.changed = make(chan struct{})
}

func (s *Server) state() (int, <-chan struct{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version, s.changed
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == reloadPath {
		s.events(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")

	name := filepath.Join(s.dir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
	if strings.HasSuffix(r.URL.Path, "/") {
		name = filepath.Join(name, "index.html")
	}
	if filepath.Ext(name) != ".html" {
		http.FileServer(http.Dir(s.dir)).ServeHTTP(w, r)
		return
	}
	content, err := os.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(bytes.Replace(content, []byte("</body>"), []byte(reloadScript+"</body>"), 1))
}

// events sends the current version and then each new one. A page that reconnects after the server
// restarts receives a different version and reloads.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")

	for {
		version, changed := s.state()
		if _, err := fmt.Fprintf(w, "data: %d-%d\n\n", processStart, version); err != nil {
			return
		}
		flusher.Flush()
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}

// Watch calls onChange whenever a file under dir is added, removed or modified.
func Watch(ctx context.Context, dir string, interval time.Duration, onChange func()) {
	previous := snapshot(dir)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if current := snapshot(dir); current != previous {
			previous = current
			onChange()
		}
	}
}

func snapshot(dir string) string {
	var b strings.Builder
	filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		// temporary and editor swap files are not changes to the tables
		if err != nil || entry.IsDir() || strings.HasSuffix(path, ".tmp") || strings.HasPrefix(entry.Name(), ".") {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			fmt.Fprintf(&b, "%s %d %d\n", path, info.ModTime().UnixNano(), info.Size())
		}
		return nil
	})
	return b.String()
}
