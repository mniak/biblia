# Tabelas

Tudo nesta pasta é **para editar**. O programa cria os arquivos e acrescenta linhas, mas nunca apaga o que
você escreveu. O que está em `gen/` é o contrário: gerado, e não deve ser editado.

## O que o programa escreve aqui

| Arquivo | O programa |
|---|---|
| `booknames.tsv`, `constants.tsv` | só lê |
| `verb-exceptions.tsv` | só lê |
| `hebrew/`, `aramaic/`, `greek/glossary.tsv` | `glossary` preserva `translated`, acrescenta lemas e **recalcula** as outras colunas e a ordem; `glossary fill` preenche só os `translated` vazios |

## `glossary.tsv`

Há um glossário para cada língua original, em `hebrew/`, `aramaic/` e `greek/`. `glossary` os gera com **todos os
livros** das fontes. No grego, o texto de origem não traz lema escrito, glosas nem dicionário: a coluna `original` mostra
a forma mais frequente, `academic`, `english` e `strong` ficam vazias, e só os nomes indeclináveis são marcados como
`name`.

Uma linha por lema e classe e, nos verbos hebraicos, por tronco, da mais frequente para a menos frequente. Preencha só a coluna `translated`, a última. Use `-` para
omitir a palavra. Sem tradução, o texto mostra a transliteração.

As colunas `english` (glosas mais comuns) e `strong` (dicionário de Strong, de 1894) são só para
consulta e não entram no texto. Prefixos e sufixos não têm definição de Strong.

### Preenchimento automático

`go run ./tools/biblia glossary fill` escreve em `translated`, **só onde está vazio**, uma palavra do OpenWordnet-PT escolhida
pelas glosas da coluna `english`. Com `--dry-run`, apenas mostra o que escreveria.

Preenche substantivos, adjetivos e verbos. Ficam em branco as partículas, os troncos passivos e os nomes próprios.
Com `--names`, preenche **somente** os nomes próprios que o dicionário conhece.
As palavras são **rascunho e precisam de revisão**. Depois de gravadas, não se distinguem das suas: use o `git diff`.
Verbos irregulares precisam ter as formas em `verb-exceptions.tsv`.

### Verbos

Nas linhas de verbo, escreva o **infinitivo** (*guardar*, *levantar-se*, *dar à luz*). O programa conjuga por regra
regular, conforme a morfologia de cada ocorrência:

| Hebraico | Português |
|---|---|
| perfeito, wayyiqtol | pretérito (*guardou*) |
| imperfeito, weqatal | futuro (*guardará*) |
| coortativo, jussivo | *que* + subjuntivo (*que guarde*) |
| imperativo | imperativo (*guarda*) |
| particípio ativo e passivo | gerúndio (*guardando*) e particípio (*guardado*) |
| infinitivos | infinitivo (*guardar*) |

As regras mantêm a grafia (*fiquei*, *comecei*, *vença*), mas não conhecem nenhum verbo irregular. O que não for
infinitivo aparece exatamente como foi escrito.

### Troncos

Cada tronco tem a sua linha. Um tronco ativo em branco sai transliterado. Um passivo em branco (nifal, pual ou hofal)
vira *ser* + particípio do verbo do qal (*foi guardado*).

## `verb-exceptions.tsv`

As formas que fogem da regra. O programa só lê. Vale para o verbo em português, seja qual for a palavra hebraica.

| Coluna | Valores |
|---|---|
| `verb` | o infinitivo, sem `-se` |
| `tense` | `preterite`, `future`, `subjunctive`, `imperative`, `gerund` ou `participle` |
| `person` | `1s` a `3p`; no imperativo, `2s` e `2p`; no particípio, `ms`, `fs`, `mp` e `fp`; no gerúndio, vazio |
| `translated` | a forma |

No particípio basta o `ms`: as outras são derivadas. A tabela já traz as formas de *ser*, usadas nos passivos.

## `booknames.tsv`

`code` é o código USFM do livro e `translated`, o nome que aparece no texto e no site. **Só os livros listados são
gerados**, na ordem das linhas. Sem nome, aparece o código.

`hebrew` é o nome tradicional em hebraico, e `academic`, `simple` e `phonetic`, as suas transliterações. São só para
consulta: não aparecem no texto gerado.

## `constants.tsv`

Textos da tradução que não vêm do original, como o rótulo "Capítulo" e os textos do site.
