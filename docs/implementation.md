# Implementation (delivery 1)

## Components

| Path | Responsibility |
|---|---|
| `tools/pkg/morphhb` | Reads the OSIS XML and returns the tokens |
| `tools/pkg/pipeline/tsv.go` | TSV reading and writing |
| `tools/pkg/pipeline/token.go` | Token and token file |
| `tools/pkg/pipeline/glossary.go` | Glossary update |
| `tools/pkg/pipeline/gloss.go` | Applying the glossary |
| `tools/pkg/pipeline/render.go` | Final text |
| `tools/cmd/translate` | `import`, `glossary`, `gloss`, `render` commands |

## Commands

The program runs from the repository root.

morphhb and the Byzantine text are submodules. After cloning, just run `make`: it downloads the missing
ones.

```
go -C tools build -o biblia ./cmd
tools/biblia import RUT
tools/biblia glossary -t pt-literal
tools/biblia gloss -t pt-literal RUT
tools/biblia render -t pt-literal RUT
```

Or use `make` (`make T=<name>`, `make glossary T=pt-literal`, `make test`).

`make` does not update the glossary on its own: it is your file. Run `make glossary` after importing a
new book.

## Import rules

- `<w type="x-ketiv">` becomes `kq=k`; `<w>` inside `<rdg type="x-qere">` becomes `kq=q`.
- Other notes are ignored.
- Text, lemma and morphology are split on `/`. A segment left without a lemma must be a suffix
  (`S...`); otherwise the import fails.

## How to translate

1. Open `translations/<t>/glossary.tsv`.
2. Fill in the `translation` column. The `freq` column shows which words are the most frequent.
3. Run `make T=<t>`, which reports the coverage.
4. Check `git diff output/`.

To create a new translation: `make glossary T=<name>`.

## Tests

`make test` covers qere/ketiv, suffixes, glossary preservation, omission with `-` and missing words.

## Adding an Old Testament book

All books are already in the `assets/morphhb/` submodule. Run
`make BOOK=<CODE> SOURCE=<File>.xml`, then `make glossary BOOK=<CODE> SOURCE=<File>.xml`.
