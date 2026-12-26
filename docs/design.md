# Design

## Fluxo

```
assets/morphhb ─ import ─▶ gen/intermediate/1-tokens ─┬─ glossary ─▶ tables/glossary.tsv
                                                      │                    │
                                                      └────── gloss ◀──────┘
                                                               ▼
                                                  gen/intermediate/2-glossed
                                                               ▼ render
                                                        gen/output/usfm
```

`biblia verb new` cria as tabelas em `tables/hebrew/`, que ainda não entram no fluxo.

## Pastas

| Pasta | Conteúdo | Você edita? | No git? |
|---|---|---|---|
| `assets/` | Entrada: fontes de terceiros | Não | Sim |
| `tables/` | Seu trabalho | **Sim** | Sim |
| `gen/intermediate/` | Intermediários, recriáveis | Não | Não |
| `gen/output/` | Resultado final | Não | Sim |
| `tools/<ferramenta>/` | Código, um módulo Go por ferramenta, ligados pelo `go.work` | | Sim |
| `tools/bin/` | Scripts de atalho, incluídos no `PATH` pelo `.envrc` | | Sim |
| `docs/` | Documentação | | Sim |

## Unidade de tradução: o segmento

`וַ/יְהִ֗י` são dois segmentos: `c` (e) e `1961` (ser). Cada um é uma linha.

Sufixos não têm lema no morphhb. A chave deles é `+` seguido do código morfológico, por exemplo `+Sp3ms` (dele)
ou `+Td` (artigo aramaico). Letras depois do número distinguem homônimos (`1350 a`). O `+` no fim (`1035+`) marca
a primeira parte de um nome composto (Belém).

## Formatos

Os arquivos TSV são UTF-8, com cabeçalho. Campos não podem conter tab nem quebra de linha.

### `gen/intermediate/1-tokens/<LIVRO>.tsv`

`ref` (`LIVRO.capítulo.versículo.palavra.segmento`), `word_id`, `kq` (vazio, `k` ketiv ou `q` qere), `lang`
(`H` hebraico, `A` aramaico), `text`, `lemma`, `morph`, `translit_simple`, `translit_academic`.

### `tables/glossary.tsv`

`lemma`, `form` (forma mais frequente, sem acentos), `translit`, `freq` (total nos livros importados) e
`translation`, a única que você preenche. Ordenado por `freq` e, no empate, pelo alfabeto hebraico.

### `tables/hebrew/<verbo>-<lema>.yaml`

`lemma`, `headword` (forma de dicionário) e um bloco por tronco em que o verbo ocorre no AT. Cada bloco tem `base`
(o infinitivo na língua da tradução) e, nesta ordem: `perfect`, `weqatal`, `imperfect`, `wayyiqtol`,
`cohortative`, `jussive`, `imperative`, `participle_active`, `participle_passive`, `infinitive_construct`,
`infinitive_absolute`. As pessoas seguem a ordem eu, tu, ele, nós, vós, eles.

A ordem é validada pelo programa: chave faltando, sobrando ou fora de lugar é erro. O `e` de *wayyiqtol* e
*weqatal* é um segmento à parte (`c`), então não entra na tabela.

### `gen/intermediate/2-glossed/<LIVRO>.tsv`

`ref`, `kq`, `lemma`, `text`, `translation`.

### `gen/output/usfm/<LIVRO>.usfm`

[USFM](https://docs.usfm.bible/) com os marcadores `\id`, `\usfm`, `\c`, `\p` e `\v`: uma linha por versículo e, por
enquanto, um parágrafo por capítulo. O ketiv não aparece. Sem tradução, sai a transliteração simples da palavra
original; segmentos seguidos sem tradução são reunidos em uma só palavra.

## Limites atuais

A saída é uma glosa palavra a palavra: não usa as tabelas de verbos, não faz plural nem concordância e mantém a
ordem do hebraico.
