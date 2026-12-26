# Implementation (delivery 1)

## Components

| Path | Responsibility |
|---|---|
| `tools/biblia/morphhb` | Reads the OSIS XML and returns the tokens |
| `tools/biblia/pipeline/tsv.go` | TSV reading and writing |
| `tools/biblia/pipeline/token.go` | Token and token file |
| `tools/biblia/pipeline/glossary.go` | Glossary update |
| `tools/biblia/pipeline/gloss.go` | Applying the glossary |
| `tools/biblia/pipeline/render.go` | Final text |
| `tools/biblia/translate` | `import`, `glossary`, `gloss`, `render` commands |

## Commands

Everything runs from the repository root. With [direnv](https://direnv.net), run `direnv allow` once and
`.envrc` puts the `biblia` script (`tools/bin/biblia`, a wrapper around `go run`) in your `PATH`.

```
biblia build                        # import, gloss and render Ruth in pt-literal
biblia build RUT -t pt-literal      # the same, explicitly
biblia glossary -t pt-literal       # update the glossary
go test ./tools/biblia/morphhb/ ./tools/biblia/pipeline/
```

Without direnv, use `go run ./tools/biblia` instead of `biblia`. The single stages (`import`, `gloss`,
`render`) are also available.

`go.work` at the root lets Go and VS Code find the module in `tools/biblia`.

morphhb and the Byzantine text are submodules; `biblia build` downloads the missing ones.

`build` does not update the glossary: it is your file. Run `glossary` after building a new book for the
first time.

## Import rules

- `<w type="x-ketiv">` becomes `kq=k`; `<w>` inside `<rdg type="x-qere">` becomes `kq=q`.
- Other notes are ignored.
- Text, lemma and morphology are split on `/`. A segment left without a lemma must be a suffix
  (`S...`); otherwise the import fails.

## How to translate

1. Open `translations/<t>/glossary.tsv`.
2. Fill in the `translation` column. The `freq` column shows which words are the most frequent.
3. Run `biblia build -t <t>`, which reports the coverage.
4. Check `git diff gen/output/`.

To create a new translation: `biblia glossary -t <name>`.

## Tests

The `go test` command above covers qere/ketiv, suffixes, glossary preservation, omission with `-` and missing
words.

## Adding an Old Testament book

All books are already in the `assets/morphhb/` submodule. Run `biblia build <CODE>`, then
`biblia glossary -t <t>`.
