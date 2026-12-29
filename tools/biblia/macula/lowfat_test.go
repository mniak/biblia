package macula

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mniak/biblia/tools/biblia/hebrew"
	"github.com/mniak/biblia/tools/biblia/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lowfatFixture(t *testing.T) ([]byte, []pipeline.Token) {
	t.Helper()
	data, err := os.ReadFile("testdata/descent.xml")
	require.NoError(t, err)
	tokens := []pipeline.Token{
		{Ref: "RUT.3.3.8.1", WordID: "o080030030081", Lang: "H", Lemma: "2050b", Morph: "C", Text: "וְ"},
		{Ref: "RUT.3.3.8.2", WordID: "o080030030082", Lang: "H", Lemma: "3381", Morph: "Vqq2fs", Text: "יָרַ֣דְתְּ"},
		{Ref: "RUT.3.3.9.1", WordID: "o080030030091", Lang: "H", Lemma: "1886a", Morph: "Td", Text: "הַ"},
		{Ref: "RUT.3.3.9.2", WordID: "o080030030092", Lang: "H", Lemma: "1637", Morph: "Ncbsa", Text: "גֹּ֑רֶן"},
	}
	return data, tokens
}

func fixtureManifest(data []byte) string {
	return fmt.Sprintf("revision\tbook\tchapter\tpath\tsha256\n%s\tRUT\t3\tWLC/lowfat/08-Rut-003-lowfat.xml\t%x\n", HebrewRevision, sha256.Sum256(data))
}

func TestLowfatLoadCacheAndIntegrity(t *testing.T) {
	data, tokens := lowfatFixture(t)
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, "/"+HebrewRevision+"/WLC/lowfat/08-Rut-003-lowfat.xml", r.URL.Path)
		w.Write(data)
	}))
	defer srv.Close()
	cache := t.TempDir()
	var log bytes.Buffer
	l, err := newLowfatLoader(cache, srv.URL, fixtureManifest(data), &log)
	require.NoError(t, err)
	e, err := l.Load("RUT", 3, tokens)
	require.NoError(t, err)
	require.Len(t, e, 1)
	assert.Equal(t, 1, calls)
	srv.Close()
	again, err := l.Load("RUT", 3, tokens)
	require.NoError(t, err)
	assert.Equal(t, e, again)
	assert.Equal(t, 1, calls)
	assert.Contains(t, log.String(), HebrewRevision)
	assert.Contains(t, log.String(), fmt.Sprintf("%x", sha256.Sum256(data)))
	file := filepath.Join(cache, HebrewRevision, "08-Rut-003-lowfat.xml")
	require.NoError(t, os.WriteFile(file, []byte("corrupt"), 0o644))
	_, err = l.Load("RUT", 3, tokens)
	require.ErrorContains(t, err, "checksum mismatch")
	unchanged, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, "corrupt", string(unchanged))
	_, err = l.Load("GEN", 1, tokens)
	require.ErrorContains(t, err, "not catalogued")
	_, err = NewLowfatLoader(t.TempDir(), nil)
	require.NoError(t, err)
}

func TestLowfatManifestAndTransferErrors(t *testing.T) {
	data, tokens := lowfatFixture(t)
	manifest := fixtureManifest(data)
	for _, bad := range []string{
		strings.Replace(manifest, HebrewRevision, "main", 1),
		strings.Replace(manifest, "WLC/lowfat/08-Rut-003-lowfat.xml", "WLC/lowfat/../../bad.xml", 1),
		strings.Replace(manifest, "WLC/lowfat/08-Rut-003-lowfat.xml", "/tmp/bad.xml", 1),
		strings.Replace(manifest, "\t3\t", "\t-3\t", 1),
		strings.Replace(manifest, fmt.Sprintf("%x", sha256.Sum256(data)), "bad", 1),
		manifest + strings.Split(manifest, "\n")[1] + "\n",
		"bad header\n",
	} {
		_, err := newLowfatLoader(t.TempDir(), "http://unused", bad, nil)
		require.Error(t, err)
	}
	for _, test := range []struct {
		name     string
		status   int
		body     []byte
		manifest string
	}{
		{"http", 404, nil, manifest}, {"hash", 200, []byte("wrong"), manifest},
		{"xml", 200, []byte("<broken>"), fixtureManifest([]byte("<broken>"))},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(test.status); w.Write(test.body) }))
			defer srv.Close()
			l, err := newLowfatLoader(t.TempDir(), srv.URL, test.manifest, nil)
			require.NoError(t, err)
			_, err = l.Load("RUT", 3, tokens)
			require.Error(t, err)
		})
	}
}

func TestLowfatAlignment(t *testing.T) {
	data, tokens := lowfatFixture(t)
	original := slices.Clone(tokens)
	want := []hebrew.MotionEvidence{{VerbID: tokens[1].WordID, ArticleID: tokens[2].WordID, NounID: tokens[3].WordID}}
	e, err := parseLowfat(data, "RUT", 3, tokens)
	require.NoError(t, err)
	assert.Equal(t, want, e)
	assert.Equal(t, original, tokens)
	trimmed := strings.ReplaceAll(string(data), `lang="H"`, `lang=" H "`)
	trimmed = strings.ReplaceAll(trimmed, `strongnumberx="3381"`, `strongnumberx=" 003381 "`)
	trimmed = strings.ReplaceAll(trimmed, `morph="Vqq2fs"`, `morph=" Vqq2fs "`)
	trimmed = strings.ReplaceAll(trimmed, ">הַ</w>", "> \nהַ \n</w>")
	e, err = parseLowfat([]byte(trimmed), "RUT", 3, tokens)
	require.NoError(t, err)
	assert.Equal(t, want, e)
	for _, replace := range [][2]string{
		{`xml:id="o080030030082"`, `xml:id="o080030030081"`}, {`xml:id="o080030030082"`, ``},
		{`lang="H"`, `lang="A"`}, {`morph="Vqq2fs"`, `morph="Vqp2fs"`}, {`strongnumberx="3381"`, `strongnumberx="3382"`},
		{`RUT 3:3!8`, `RUT 4:3!8`}, {`RUT 3:3!8`, `RUT 3:4!8`}, {`RUT 3:3!8`, `RUT 3:3!7`}, {`יָרַ֣דְתְּ`, `different`},
		{`</sentence>`, `<w xml:id="extra" ref="RUT 3:3!10" lang="H" strongnumberx="1" morph="N">א</w></sentence>`},
	} {
		_, err := parseLowfat([]byte(strings.Replace(string(data), replace[0], replace[1], 1)), "RUT", 3, tokens)
		require.Error(t, err, "%v", replace)
	}
	for _, change := range []func([]pipeline.Token) []pipeline.Token{
		func(ts []pipeline.Token) []pipeline.Token { ts[0].WordID = ""; return ts },
		func(ts []pipeline.Token) []pipeline.Token { ts[1].WordID = ts[0].WordID; return ts },
		func(ts []pipeline.Token) []pipeline.Token { return ts[:3] },
		func(ts []pipeline.Token) []pipeline.Token { ts[0].Ref = "bad"; return ts },
		func(ts []pipeline.Token) []pipeline.Token { ts[0].Text = "וְ "; return ts },
	} {
		_, err := parseLowfat(data, "RUT", 3, change(slices.Clone(tokens)))
		require.Error(t, err)
	}
	_, err = parseLowfat(data, "GEN", 3, tokens)
	require.Error(t, err)
	_, err = parseLowfat([]byte(strings.Replace(string(data), `id="RUT 3"`, `id="RUT 4"`, 1)), "RUT", 3, tokens)
	require.ErrorContains(t, err, "differs from requested")
	_, err = parseLowfat([]byte(strings.Replace(string(data), `xml:id="o080030030082"`, `xml:id=" o080030030082 "`, 1)), "RUT", 3, tokens)
	require.Error(t, err)
	unicodeXML := strings.Replace(string(data), "וְ", "é", 1)
	unicodeTokens := slices.Clone(tokens)
	unicodeTokens[0].Text = "e\u0301"
	_, err = parseLowfat([]byte(unicodeXML), "RUT", 3, unicodeTokens)
	require.Error(t, err)
}

func TestLowfatStructuralEvidence(t *testing.T) {
	data, tokens := lowfatFixture(t)
	for _, change := range [][2]string{
		{`rule="V-ADV"`, `rule="V-O"`}, {`role="adv"`, `role="o"`}, {`class="np"`, `class="pp"`},
		{`role="v"`, `role="s"`}, {`rule="DetNP"`, `rule="Other"`},
		{`<wg class="cl" rule="V-ADV">`, `<wg class="cl" rule="V-ADV"><pc/>`},
		{`<wg role="adv" class="np" rule="DetNP">`, `<wg role="adv" class="np" rule="DetNP"><c/>`},
	} {
		e, err := parseLowfat([]byte(strings.Replace(string(data), change[0], change[1], 1)), "RUT", 3, tokens)
		require.NoError(t, err)
		assert.Empty(t, e)
	}
	prefixStart := strings.Index(string(data), "  <w ")
	prefixEnd := strings.Index(string(data), "</w>") + 4
	prefix := string(data)[prefixStart:prefixEnd]
	reordered := strings.Replace(string(data), prefix, "", 1)
	reordered = strings.Replace(reordered, "</sentence>", prefix+"</sentence>", 1)
	e, err := parseLowfat([]byte(reordered), "RUT", 3, tokens)
	require.NoError(t, err)
	require.Len(t, e, 1)
	aStart := strings.Index(string(data), `      <w xml:id="o080030030091"`)
	aEnd := aStart + strings.Index(string(data)[aStart:], "</w>") + 4
	nStart := strings.Index(string(data), `      <w xml:id="o080030030092"`)
	nEnd := nStart + strings.Index(string(data)[nStart:], "</w>") + 4
	inverted := string(data[:aStart]) + string(data[nStart:nEnd]) + string(data[aEnd:nStart]) + string(data[aStart:aEnd]) + string(data[nEnd:])
	e, err = parseLowfat([]byte(inverted), "RUT", 3, tokens)
	require.NoError(t, err)
	require.Len(t, e, 1)
	source := make([]hebrew.SourceSegment, len(tokens))
	ids := make([]string, len(tokens))
	for i, tok := range tokens {
		source[i] = hebrew.SourceSegment{Ref: tok.Ref, Lang: tok.Lang, Lemma: tok.Lemma, Morph: tok.Morph}
		ids[i] = tok.WordID
	}
	cs, err := hebrew.ReadMotionConstructions("../../../tables/hebrew/motion_constructions.tsv")
	require.NoError(t, err)
	matches, err := hebrew.MotionMatches(source, ids, e, cs)
	require.NoError(t, err)
	assert.Empty(t, matches)
	arbitrary := string(data)
	other := slices.Clone(tokens)
	for i := range other {
		id := fmt.Sprintf("leaf-%d-unstructured", i)
		arbitrary = strings.ReplaceAll(arbitrary, other[i].WordID, id)
		other[i].WordID = id
		other[i].Ref = strings.Replace(other[i].Ref, "RUT.3.", "GEN.7.", 1)
	}
	arbitrary = strings.ReplaceAll(arbitrary, "RUT 3:", "GEN 7:")
	arbitrary = strings.Replace(arbitrary, `id="RUT 3"`, `id="GEN 7"`, 1)
	e, err = parseLowfat([]byte(arbitrary), "GEN", 7, other)
	require.NoError(t, err)
	require.Len(t, e, 1)
	assert.Equal(t, "leaf-1-unstructured", e[0].VerbID)
	withoutPrefix := strings.Replace(string(data), prefix, "", 1)
	_, err = parseLowfat([]byte(withoutPrefix), "RUT", 3, tokens)
	require.ErrorContains(t, err, "coverage mismatch")
}

func TestLowfatChapterEnvelope(t *testing.T) {
	data, tokens := lowfatFixture(t)
	text := string(data)
	opening := `<chapter lang="he" id="RUT 3">`
	withoutEnvelope := strings.Replace(strings.Replace(text, opening, "", 1), "</chapter>", "", 1)
	for _, test := range []struct {
		name, document, message string
	}{
		{"missing envelope", withoutEnvelope, "root must be chapter"},
		{"unknown root", strings.Replace(strings.Replace(text, opening, "<unrelated>", 1), "</chapter>", "</unrelated>", 1), "root must be chapter"},
		{"missing id", strings.Replace(text, ` id="RUT 3"`, "", 1), "differs from requested"},
		{"wrong book", strings.Replace(text, `id="RUT 3"`, `id="GEN 3"`, 1), "differs from requested"},
		{"wrong chapter", strings.Replace(text, `id="RUT 3"`, `id="RUT 4"`, 1), "differs from requested"},
		{"untrimmed id", strings.Replace(text, `id="RUT 3"`, `id=" RUT 3 "`, 1), "differs from requested"},
		{"xml id instead of id", strings.Replace(text, `id="RUT 3"`, `xml:id="RUT 3"`, 1), "differs from requested"},
		{"duplicate id", strings.Replace(text, opening, `<chapter lang="he" id="RUT 3" id="RUT 3">`, 1), "differs from requested"},
		{"default namespace", strings.Replace(text, opening, `<chapter xmlns="urn:other" lang="he" id="RUT 3">`, 1), "without a namespace"},
		{"prefixed namespace", strings.Replace(strings.Replace(text, opening, `<x:chapter xmlns:x="urn:other" id="RUT 3">`, 1), "</chapter>", "</x:chapter>", 1), "without a namespace"},
		{"nested chapter", strings.Replace(text, "<sentence>", `<sentence><chapter id="RUT 3"/>`, 1), "nested lowfat chapter"},
		{"wrapped chapter", strings.Replace(text, opening, "<unrelated>"+opening, 1) + "</unrelated>", "root must be chapter"},
		{"second root", text + `<chapter id="RUT 3"/>`, "multiple lowfat XML roots"},
	} {
		t.Run(test.name, func(t *testing.T) {
			evidence, err := parseLowfat([]byte(test.document), "RUT", 3, tokens)
			require.ErrorContains(t, err, test.message)
			assert.Nil(t, evidence)
		})
	}
}
