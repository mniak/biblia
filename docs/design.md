# Design

## Flow

```
assets/morphhb ─ import ─▶ gen/intermediate/1-tokens ─┬─ glossary ─▶ translations/<t>/glossary.tsv
                                                      │                        │
                                                      └──────── gloss ◀────────┘
                                                                  ▼
                                                    gen/intermediate/2-glossed/<t>
                                                                  ▼ render
                                                           gen/output/<t>
```

The `rules` stage (delivery 2) will go between `gloss` and `render`, writing to `gen/intermediate/3-ruled/<t>`.

## Directories

| Directory | Content | Do you edit it? | In git? |
|---|---|---|---|
| `assets/` | Input: third-party sources (texts and fonts) | No | Yes |
| `translations/<t>/` | To be edited: your work | **Yes** | Yes |
| `gen/intermediate/` | Intermediate files, reproducible | No | No |
| `gen/output/<t>/` | Final result | No | Yes |
| `tools/<tool>/` | Code, one Go module per tool, tied together by `go.work` | | Yes |
| `tools/bin/` | Shortcut scripts, added to the `PATH` by `.envrc` | | Yes |
| `docs/` | Documentation | | Yes |

## Old Testament source

morphhb (Open Scriptures Hebrew Bible): WLC text, lemma (Strong's number) and morphology for each part
of a word. Lemmas and morphology are CC BY 4.0; the text is public domain.

## Translation unit: the segment

`וַ/יְהִ֗י` is two segments: `c` (and) and `1961` (to be). Each one is a row.

Pronominal suffixes have no lemma in morphhb. Their key is `+` followed by the morphology code,
for example `+Sp3ms` (his).

Letters after the number tell homonyms apart (`1350 a`). A trailing `+` (`1035+`) marks the first
part of a compound name (Bethlehem).

## Formats

All intermediate files are TSV (UTF-8, with a header). Fields cannot contain tabs or line breaks.

### `gen/intermediate/1-tokens/<BOOK>.tsv`

| Column | Meaning |
|---|---|
| `ref` | `BOOK.chapter.verse.word.segment` |
| `word_id` | Word identifier in morphhb |
| `kq` | empty, `k` (ketiv, written) or `q` (qere, read) |
| `lang` | `H` Hebrew, `A` Aramaic |
| `text` | Segment with vowels and accents |
| `lemma` | Glossary key |
| `morph` | OSHM morphology code |
| `translit_simple`, `translit_academic` | Reading aid |

### `translations/<t>/glossary.tsv`

| Column | Filled in by |
|---|---|
| `lemma` | program |
| `form` | program (most frequent form, without accents) |
| `translit` | program |
| `freq` | program (total over the imported books) |
| `translation` | **you** |

Rows are sorted by `freq`, most frequent first. Ties follow the Hebrew alphabetical order of the `form`
column (only consonants count).

An empty `translation` means "not translated yet". `-` means "does not appear in the text"
(for example `853`, the direct object marker).

### `gen/intermediate/2-glossed/<t>/<BOOK>.tsv`

`ref`, `kq`, `lemma`, `text`, `translation`.

### `gen/output/<t>/usfm/<BOOK>.usfm`

[USFM](https://docs.usfm.bible/) with `\id`, `\usfm`, `\c`, `\p` and `\v` markers: one line per verse and, for
now, one paragraph per chapter. Segments are separated by spaces. The ketiv does not appear.
Where there is no translation, the simple transliteration of the original word appears. Consecutive
untranslated segments are joined into a single word.

## Limits of this stage

The output is a word-for-word gloss, not readable text: verbs in the infinitive, no plurals, articles
without gender and Hebrew word order. That is the job of the `rules` stage.
