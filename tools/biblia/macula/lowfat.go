package macula

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/mniak/biblia/tools/biblia/download"
	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/mniak/biblia/tools/biblia/utils"
)

//go:embed lowfat_manifest.tsv
var lowfatManifest string

type LowfatResource struct {
	Revision, Book string
	Chapter        int
	Path, SHA256   string
}

type LowfatLoader struct {
	cache, baseURL string
	resources      map[string]LowfatResource
	progress       io.Writer
}

func NewLowfatLoader(cache string, progress io.Writer) (*LowfatLoader, error) {
	return newLowfatLoader(cache, "https://raw.githubusercontent.com/Clear-Bible/macula-hebrew", lowfatManifest, progress)
}

func newLowfatLoader(cache, baseURL, manifest string, progress io.Writer) (*LowfatLoader, error) {
	rows, err := utils.ParseStrictTable(strings.NewReader(manifest), "lowfat_manifest.tsv", []string{"revision", "book", "chapter", "path", "sha256"})
	if err != nil {
		return nil, err
	}
	l := &LowfatLoader{cache, baseURL, map[string]LowfatResource{}, progress}
	if l.progress == nil {
		l.progress = io.Discard
	}
	paths := map[string]bool{}
	for i, r := range rows {
		chapter, err := positiveNumber(r[2])
		hash, he := hex.DecodeString(r[4])
		if err != nil || he != nil || len(hash) != 32 || r[0] != HebrewRevision || strings.ContainsFunc(r[1], unicode.IsSpace) ||
			!strings.HasPrefix(r[3], "WLC/lowfat/") || path.Clean(r[3]) != r[3] || strings.ContainsAny(r[3], "\\?#") ||
			path.Ext(r[3]) != ".xml" || strings.Contains(r[3], "/../") {
			return nil, fmt.Errorf("lowfat_manifest.tsv:%d: invalid resource", i+2)
		}
		key := r[1] + "." + strconv.Itoa(chapter)
		if _, exists := l.resources[key]; exists || paths[path.Base(r[3])] {
			return nil, fmt.Errorf("lowfat_manifest.tsv:%d: duplicate resource", i+2)
		}
		paths[path.Base(r[3])] = true
		l.resources[key] = LowfatResource{r[0], r[1], chapter, r[3], strings.ToLower(r[4])}
	}
	return l, nil
}

func (l *LowfatLoader) Load(book string, chapter int, tokens []pipeline.Token) ([]hebrew.MotionEvidence, error) {
	r, ok := l.resources[book+"."+strconv.Itoa(chapter)]
	if !ok {
		return nil, fmt.Errorf("lowfat resource not catalogued: %s %d", book, chapter)
	}
	url := l.baseURL + "/" + r.Revision + "/" + r.Path
	file := filepath.Join(l.cache, r.Revision, path.Base(r.Path))
	if err := download.File(file, url, r.SHA256, l.progress); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	actual := fmt.Sprintf("%x", sha256.Sum256(data))
	if actual != r.SHA256 {
		return nil, fmt.Errorf("%s: lowfat checksum mismatch: got %s, expected %s", file, actual, r.SHA256)
	}
	fmt.Fprintf(l.progress, "lowfat book=%s chapter=%d revision=%s path=%s sha256=%s url=%s\n", r.Book, r.Chapter, r.Revision, r.Path, actual, url)
	evidence, err := parseLowfat(data, book, chapter, tokens)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return evidence, nil
}

type lowfatNode struct {
	kind, class, rule, role, id, ref, lang, lemma, morph, text string
	children                                                   []*lowfatNode
}

func parseLowfat(data []byte, book string, chapter int, tokens []pipeline.Token) ([]hebrew.MotionEvidence, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	var root *lowfatNode
	var stack []*lowfatNode
	var leaves []*lowfatNode
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid lowfat XML: %w", err)
		}
		switch t := token.(type) {
		case xml.StartElement:
			n := &lowfatNode{kind: t.Name.Local}
			if len(stack) == 0 {
				if root != nil {
					return nil, fmt.Errorf("multiple lowfat XML roots")
				}
				if t.Name.Local != "chapter" || t.Name.Space != "" {
					return nil, fmt.Errorf("lowfat root must be chapter without a namespace")
				}
				chapterID := ""
				idCount := 0
				for _, a := range t.Attr {
					if a.Name.Local == "id" && a.Name.Space == "" {
						chapterID = a.Value
						idCount++
					}
				}
				if idCount != 1 || chapterID != fmt.Sprintf("%s %d", book, chapter) {
					return nil, fmt.Errorf("lowfat chapter %q differs from requested %s %d", chapterID, book, chapter)
				}
			} else if n.kind == "chapter" {
				return nil, fmt.Errorf("nested lowfat chapter is not allowed")
			}
			for _, a := range t.Attr {
				value := strings.TrimSpace(a.Value)
				switch a.Name.Local {
				case "class":
					n.class = value
				case "rule":
					n.rule = value
				case "role":
					n.role = value
				case "id":
					if a.Name.Space == "http://www.w3.org/XML/1998/namespace" {
						n.id = a.Value
					}
				case "ref":
					n.ref = value
				case "lang":
					n.lang = value
				case "strongnumberx":
					n.lemma = strings.TrimLeft(value, "0")
				case "morph":
					n.morph = value
				}
			}
			if len(stack) == 0 {
				root = n
			} else {
				p := stack[len(stack)-1]
				p.children = append(p.children, n)
			}
			stack = append(stack, n)
			if n.kind == "w" {
				leaves = append(leaves, n)
			}
		case xml.CharData:
			if len(stack) == 0 {
				if strings.TrimSpace(string(t)) != "" {
					return nil, fmt.Errorf("text outside lowfat root")
				}
				continue
			}
			for _, n := range stack {
				if n.kind == "w" {
					n.text += string(t)
				}
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.Directive:
			return nil, fmt.Errorf("unsupported lowfat XML directive")
		}
	}
	if root == nil || len(stack) != 0 || len(leaves) == 0 {
		return nil, fmt.Errorf("empty or incomplete lowfat XML")
	}
	byID := map[string]pipeline.Token{}
	for _, t := range tokens {
		parts, err := tokenRef(t.Ref)
		if err != nil {
			return nil, err
		}
		ch, _ := strconv.Atoi(parts[1])
		if parts[0] != book || ch != chapter {
			continue
		}
		if t.WordID == "" {
			return nil, fmt.Errorf("missing WordID at %s", t.Ref)
		}
		if _, ok := byID[t.WordID]; ok {
			return nil, fmt.Errorf("duplicate WordID %q", t.WordID)
		}
		byID[t.WordID] = t
	}
	seen := map[string]bool{}
	for _, n := range leaves {
		if n.id == "" || seen[n.id] {
			return nil, fmt.Errorf("missing or duplicate lowfat xml:id %q", n.id)
		}
		seen[n.id] = true
		t, ok := byID[n.id]
		if !ok {
			return nil, fmt.Errorf("unmatched lowfat leaf %q", n.id)
		}
		parts, err := sourceRef(n.ref)
		if err != nil {
			return nil, err
		}
		local, _ := tokenRef(t.Ref)
		if strings.Join(parts, ".") != strings.Join(local[:4], ".") || n.lang != t.Lang || n.lemma != t.Lemma || n.morph != t.Morph || strings.TrimSpace(n.text) != t.Text {
			return nil, fmt.Errorf("lowfat leaf %q does not align with %s", n.id, t.Ref)
		}
	}
	if len(seen) != len(byID) {
		return nil, fmt.Errorf("lowfat/token coverage mismatch: %d leaves, %d tokens", len(seen), len(byID))
	}
	var evidence []hebrew.MotionEvidence
	var visit func(*lowfatNode)
	visit = func(n *lowfatNode) {
		if n.kind == "wg" && n.class == "cl" && n.rule == "V-ADV" && len(n.children) == 2 {
			v, g := n.children[0], n.children[1]
			if v.kind == "w" && v.role == "v" && len(v.children) == 0 && g.kind == "wg" && g.role == "adv" && g.class == "np" && g.rule == "DetNP" && len(g.children) == 2 {
				a, b := g.children[0], g.children[1]
				if a.kind == "w" && b.kind == "w" && len(a.children) == 0 && len(b.children) == 0 {
					evidence = append(evidence, hebrew.MotionEvidence{VerbID: v.id, ArticleID: a.id, NounID: b.id})
				}
			}
		}
		for _, child := range n.children {
			visit(child)
		}
	}
	visit(root)
	return evidence, nil
}

func positiveNumber(s string) (int, error) {
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid number %q", s)
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return n, nil
}

func tokenRef(ref string) ([]string, error) {
	p := strings.Split(ref, ".")
	if len(p) != 5 || p[0] == "" || strings.ContainsFunc(p[0], unicode.IsSpace) {
		return nil, fmt.Errorf("invalid token reference %q", ref)
	}
	for _, v := range p[1:] {
		if _, err := positiveNumber(v); err != nil {
			return nil, fmt.Errorf("invalid token reference %q", ref)
		}
	}
	return p, nil
}

func sourceRef(ref string) ([]string, error) {
	book, rest, ok := strings.Cut(ref, " ")
	ch, rest, ok2 := strings.Cut(rest, ":")
	verse, word, ok3 := strings.Cut(rest, "!")
	if !ok || !ok2 || !ok3 {
		return nil, fmt.Errorf("invalid lowfat reference %q", ref)
	}
	p, err := tokenRef(strings.Join([]string{book, ch, verse, word, "1"}, "."))
	if err != nil {
		return nil, err
	}
	return p[:4], nil
}
