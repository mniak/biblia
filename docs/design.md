# Design

## Fluxo

```
assets/macula ─ import ─▶ gen/intermediate/1-tokens ─┬─ glossary ─▶ tables/<língua>/glossary.tsv
                                                      │                    │
                                                      └────── gloss ◀──────┘
                                                               ▼
                                                  gen/intermediate/2-glossed
                                                       │               │
                                                     render           site
                                                       ▼               ▼
                                          gen/output/{plaintext,usfm,debug}  gen/output/site
```

`tables/booknames.tsv` define os livros gerados.
`tables/verbs/` traz, em um arquivo por verbo, as formas que fogem da regra.

## Pastas

| Pasta | Conteúdo | Você edita? | No git? |
|---|---|---|---|
| `assets/` | Entrada: fontes de terceiros | Não | Sim |
| `tables/` | Seu trabalho | **Sim** | Sim |
| `gen/intermediate/` | Intermediários, recriáveis | Não | Não |
| `gen/output/` | Resultado final: texto, USFM e site | Não | Não |
| `tools/<ferramenta>/` | Código, um módulo Go por ferramenta, ligados pelo `go.work` | | Sim |
| `tools/bin/` | Scripts de atalho, incluídos no `PATH` pelo `.envrc` | | Sim |
| `docs/` | Documentação | | Sim |

## Unidade de tradução: o segmento

`וַ/יְהִ֗י` são dois segmentos: `c` (e) e `1961` (ser). Cada um é uma linha.

A chave de cada lema é o número usado pelo MACULA: o de Strong (`776`), com uma letra quando distingue homônimos
(`1254a`). Prefixos e sufixos têm números próprios, que não são de Strong (`2050b` é o *e*, `3807a` é o *para*). O
artigo que a preposição absorve é um segmento sem letras.

## Formatos

Os arquivos TSV são UTF-8, com cabeçalho. Campos não podem conter tab nem quebra de linha.

### `gen/intermediate/1-tokens/<LIVRO>.tsv`

`ref` (`LIVRO.capítulo.versículo.palavra.segmento`), `word_id`, `lang` (`H` hebraico, `A` aramaico), `text`,
`lemma`, `lemma_hebrew`, `morph`, `english`, `translit_academic`, `translit_simple`.

### `tables/<língua>/glossary.tsv`

Um por língua original (`hebrew`, `aramaic`, `greek`), com todos os livros das fontes. O grego vem do MACULA Greek (Nestle 1904), baixado em `assets/macula-greek/`.


`lemma`, `class` (`noun`, `name`, `adjective`, `verb` ou `particle`), `stem` (o tronco, nos verbos hebraicos), `freq` (total nas fontes), `original` (forma mais frequente, sem acentos), `academic`, `english` (as três glosas mais frequentes), `strong` (a definição do dicionário) e `translated`, a única que
você preenche. Ordenado por `freq` e, no empate, pelo alfabeto da língua.

### `tables/verbs/<verbo>.yaml`

Um arquivo por verbo da tradução, organizado pelas formas do verbo hebraico. Criado pelo comando `verb`. Campo vazio
usa a forma equivalente e, sem ela, a regra. Detalhes em `tables/README.md`.

### `gen/intermediate/2-glossed/<LIVRO>.tsv`

`ref`, `lemma`, `morph`, `text`, `translation`.

### `tables/booknames.tsv` e `tables/constants.tsv`

`code`, `hebrew`, `academic`, `simple`, `phonetic` e `translated`; `key` e `value`. As chaves usadas são
`language`, `site_title`, `chapter`, `contents`, `previous` e `next`.

Toda tabela com transliterações usa a mesma sequência: identificação, `hebrew`, as transliterações (a partir de `academic`, na ordem `academic`, `simple`, `phonetic`) e,
por último, `translated`. O glossário só tem a `academic`.

### `gen/output/plaintext/<LIVRO>.txt`

Nome do livro; para cada capítulo, o rótulo com o número e uma linha `<versículo>. <texto>` por versículo.

### `gen/output/debug/<LIVRO>.md`

O mesmo texto corrido em Markdown, para revisão. As palavras sem tradução, só transliteradas, aparecem como `código`.

### `gen/output/usfm/<LIVRO>.usfm`

Um arquivo por livro em [USFM](https://docs.usfm.bible/), com `\id`, `\usfm`, `\h`, `\mt1`, `\c`, `\p` e `\v`. Por
enquanto há um parágrafo por capítulo.

O texto segue o *qere*, a única leitura que o MACULA traz. Sem tradução, sai a [transliteração fonética](transliteration.md) da palavra original; segmentos
seguidos sem tradução são reunidos em uma só palavra.

Nomes próprios (morfologia `Np`) começam com maiúscula; um prefixo sem tradução se liga a eles com hífen.

### `gen/output/site/`

`index.html` com os livros, uma página por capítulo (`RUT/1.html`) e `style.css`. Os links são relativos.

## Limites atuais

A saída é uma glosa palavra a palavra: não faz plural nem concordância de substantivos, não insere pronomes sujeitos e
mantém a ordem do hebraico.
