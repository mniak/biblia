// Package site generates a static website to browse the translation.
package site

import (
	"bytes"
	"embed"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/mniak/biblia/tools/biblia/gitinfo"
	"github.com/mniak/biblia/tools/biblia/pipeline"
)

//go:embed templates
var templates embed.FS

var layout = template.Must(template.ParseFS(templates, "templates/*.html"))

type page struct {
	Constants map[string]string
	Git       gitinfo.Info
	// Root is the relative path to the site root, so that the site works under any URL.
	Root     string
	Books    []pipeline.Book
	Book     pipeline.Book
	Chapter  pipeline.Chapter
	Previous *link
	Next     *link
}

type link struct {
	Path, Label string
}

// Generate replaces the content of dir. It only removes stale files at the end, so that a live server
// watching dir never sees it empty.
func Generate(dir string, books []pipeline.Book, constants map[string]string, git gitinfo.Info) error {
	files := map[string][]byte{}
	render := func(path, name string, data page) error {
		data.Constants, data.Git = constants, git
		var buffer bytes.Buffer
		if err := layout.ExecuteTemplate(&buffer, name, data); err != nil {
			return err
		}
		files[path] = buffer.Bytes()
		return nil
	}

	style, err := templates.ReadFile("templates/style.css")
	if err != nil {
		return err
	}
	files["style.css"] = style

	if err := render("index.html", "index.html", page{Books: books}); err != nil {
		return err
	}

	var chapters []link
	for _, book := range books {
		for _, chapter := range book.Chapters {
			number := strconv.Itoa(chapter.Number)
			chapters = append(chapters, link{book.Code + "/" + number + ".html", book.Name + " " + number})
		}
	}
	i := 0
	for _, book := range books {
		for _, chapter := range book.Chapters {
			data := page{Root: "../", Book: book, Chapter: chapter}
			if i > 0 {
				data.Previous = &chapters[i-1]
			}
			if i < len(chapters)-1 {
				data.Next = &chapters[i+1]
			}
			if err := render(chapters[i].Path, "chapter.html", data); err != nil {
				return err
			}
			i++
		}
	}

	return replace(dir, files)
}

func replace(dir string, files map[string][]byte) error {
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if _, ok := files[filepath.ToSlash(name)]; !ok {
			return os.Remove(path)
		}
		return nil
	})
}
