# Design

## Flow

```
assets/morphhb ─ import ─▶ intermediate/1-tokens ─┬─ glossary ─▶ translations/<t>/glossary.tsv
                                                  │                        │
                                                  └──────── gloss ◀────────┘
                                                              ▼
                                                    intermediate/2-glossed/<t>
                                                              ▼ render
                                                        output/<t>
```

The `rules` stage (delivery 2) will go between `gloss` and `render`, writing to `intermediate/3-ruled/<t>`.

## Directories

| Directory | Content | Do you edit it? | In git? |
|---|---|---|---|
| `assets/` | Input: third-party sources (texts and fonts) | No | Yes |
| `translations/<t>/` | To be edited: your work | **Yes** | Yes |
| `intermediate/` | Intermediate files, reproducible | No | No |
| `output/<t>/` | Final result | No | Yes |
| `tools/` | Code (Go module); the `tools/biblia` binary stays out of git | | Yes |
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

### `intermediate/1-tokens/<BOOK>.tsv`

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

Rows follow the Hebrew alphabetical order of the `form` column (only consonants count).

An empty `translation` means "not translated yet". `-` means "does not appear in the text"
(for example `853`, the direct object marker).

### `intermediate/2-glossed/<t>/<BOOK>.tsv`

`ref`, `kq`, `lemma`, `text`, `translation`.

### `output/<t>/<BOOK>.txt`

One line per verse: `RUT 1:1<tab>text`. Segments are separated by spaces. The ketiv does not appear.
Where there is no translation, the simple transliteration of the original word appears. Consecutive
untranslated segments are joined into a single word.

## Limits of this stage

The output is a word-for-word gloss, not readable text: verbs in the infinitive, no plurals, articles
without gender and Hebrew word order. That is the job of the `rules` stage.
