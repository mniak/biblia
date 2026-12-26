# Design

## Fluxo

```
assets/morphhb ─ import ─▶ intermediate/1-tokens ─┬─ glossary ─▶ translations/<t>/glossary.tsv
                                                │                        │
                                                └──────── gloss ◀────────┘
                                                            ▼
                                                  intermediate/2-glossed/<t>
                                                            ▼ render
                                                      output/<t>
```

A fase `rules` (entrega 2) entrará entre `gloss` e `render`, gravando em `intermediate/3-ruled/<t>`.

## Pastas

| Pasta | Conteúdo | Você edita? | No git? |
|---|---|---|---|
| `assets/` | Entrada: fontes de terceiros (textos e tipografia) | Não | Sim |
| `translations/<t>/` | Para editar: seu trabalho | **Sim** | Sim |
| `intermediate/` | Arquivos intermediários, recriáveis | Não | Não |
| `output/<t>/` | Resultado final | Não | Sim |
| `tools/` | Código (módulo Go); o binário `tools/biblia` fica fora do git | | Sim |
| `docs/` | Documentação | | Sim |

## Fonte do AT

morphhb (Open Scriptures Hebrew Bible): texto do WLC, lema (número de Strong) e morfologia por parte
de palavra. Lemas e morfologia são CC BY 4.0; o texto é domínio público.

## Unidade de tradução: o segmento

`וַ/יְהִ֗י` são dois segmentos: `c` (e) e `1961` (ser). Cada um é uma linha.

Sufixos pronominais não têm lema no morphhb. A chave deles é `+` seguido do código morfológico,
por exemplo `+Sp3ms` (dele).

Letras depois do número distinguem homônimos (`1350 a`). O `+` no fim (`1035+`) marca a primeira
parte de um nome composto (Belém).

## Formatos

Todos os intermediários são TSV (UTF-8, com cabeçalho). Campos não podem conter tab nem quebra de linha.

### `intermediate/1-tokens/<LIVRO>.tsv`

| Coluna | Significado |
|---|---|
| `ref` | `LIVRO.capítulo.versículo.palavra.segmento` |
| `word_id` | Identificador da palavra no morphhb |
| `kq` | vazio, `k` (ketiv, escrito) ou `q` (qere, lido) |
| `lang` | `H` hebraico, `A` aramaico |
| `text` | Segmento com vogais e acentos |
| `lemma` | Chave do glossário |
| `morph` | Código morfológico OSHM |
| `translit_simple`, `translit_academic` | Apoio de leitura |

### `translations/<t>/glossary.tsv`

| Coluna | Quem preenche |
|---|---|
| `lemma` | programa |
| `form` | programa (forma mais frequente, sem acentos) |
| `translit` | programa |
| `freq` | programa (total nos livros importados) |
| `translation` | **você** |

As linhas seguem a ordem alfabética hebraica da coluna `form` (só as consoantes contam).

`translation` vazio significa "ainda não traduzido". `-` significa "não aparece no texto"
(por exemplo, `853`, o marcador de objeto direto).

### `intermediate/2-glossed/<t>/<LIVRO>.tsv`

`ref`, `kq`, `lemma`, `text`, `translation`.

### `output/<t>/<LIVRO>.txt`

Uma linha por versículo: `RUT 1:1<tab>texto`. Segmentos separados por espaço. Ketiv não aparece.
Sem tradução, aparece a transliteração simples da palavra original. Segmentos seguidos sem tradução são
reunidos em uma só palavra.

## Limites desta fase

A saída é uma glosa palavra a palavra, não um texto legível: verbos no infinitivo, sem plural,
artigo sem gênero e ordem do hebraico. Isso é trabalho da fase `rules`.
