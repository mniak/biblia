# Tabelas

Tudo nesta pasta é **para editar**. O programa cria os arquivos e acrescenta linhas, mas nunca apaga o que
você escreveu. O que está em `gen/` é o contrário: gerado, e não deve ser editado.

## O que o programa escreve aqui

| Arquivo | O programa |
|---|---|
| `booknames.tsv`, `constants.tsv`, `nouns/`, `words/` | só lê |
| `verbs/` | o comando `verb` cria e atualiza, preservando o que foi preenchido |
| `hebrew/`, `aramaic/`, `greek/glossary.tsv` | `glossary` preserva `translated`, acrescenta lemas e **recalcula** as outras colunas e a ordem; `glossary fill` preenche só os `translated` vazios |

## `glossary.tsv`

Há um glossário para cada língua original, em `hebrew/`, `aramaic/` e `greek/`. `glossary` os gera com **todos os
livros** das fontes. No grego, o texto é o de Nestle de 1904: a coluna `lemma` é a forma de dicionário, e `academic` fica
vazia.

Uma linha por lema e classe e, nos verbos hebraicos, por tronco, da mais frequente para a menos frequente. Preencha só a coluna `translated`, a última. Use `-` para
omitir a palavra. Sem tradução, o texto mostra a transliteração.

### Preenchimento automático

`go run ./tools/biblia glossary fill` escreve em `translated`, **só onde está vazio**, uma palavra do OpenWordnet-PT escolhida
pelas glosas em inglês mais comuns de cada palavra nas fontes. Com `--dry-run`, apenas mostra o que escreveria.

Preenche substantivos, adjetivos e verbos. Ficam em branco as partículas, os troncos passivos e os nomes próprios.
Com `--names`, preenche **somente** os nomes próprios que o dicionário conhece.
As palavras são **rascunho e precisam de revisão**. Depois de gravadas, não se distinguem das suas: use o `git diff`.
Verbos irregulares precisam ter as formas na tabela do verbo, em `verbs/`.

### Verbos

Nas linhas de verbo, escreva o **infinitivo** (*guardar*, *levantar-se*, *dar à luz*). O programa conjuga conforme a
morfologia de cada ocorrência:

| Hebraico | Português |
|---|---|
| perfeito, wayyiqtol | pretérito (*guardou*) |
| imperfeito, weqatal | futuro (*guardará*) |
| coortativo, jussivo | *que* + subjuntivo (*que guarde*) |
| imperativo | imperativo (*guarda*) |
| particípio ativo e passivo | gerúndio (*guardando*) e particípio (*guardado*) |
| infinitivos | infinitivo (*guardar*) |

As regras mantêm a grafia (*fiquei*, *comecei*, *vença*), mas o programa não conhece nenhum verbo em particular: os
irregulares (*ser*, *vir*, *dizer*, *fazer* etc.) precisam de tabela em `verbs/`. O que não for infinitivo aparece exatamente como foi escrito. Depois do artigo, o
particípio ativo vira *que* + presente (*o que julga*).

### Ajustes ao contexto

O programa também ajusta as palavras preenchidas ao que está em volta: plural e gênero (veja `nouns/` e `words/`),
pronomes sufixos (*sogra dela*, *para mim*, *comigo*), contrações (*no*, *do*) e *não* + jussivo sem *que*. No texto, o
*atnach* vira ponto e vírgula e o fim do versículo, ponto. Os nomes próprios sem tradução são transliterados sempre da
mesma forma em cada livro.

### Troncos

Cada tronco tem a sua linha. Um tronco ativo em branco sai transliterado. Um passivo em branco (nifal, pual ou hofal)
vira *ser* + particípio do verbo do qal (*foi guardado*).

## `verbs/`

Um arquivo por verbo da tradução (`dizer.yaml`), para as formas que fogem da regra. Sem arquivo, o verbo é conjugado
só pela regra geral. Crie-o com:

```
go run ./tools/biblia verb dizer ir
```

A estrutura segue as formas do verbo hebraico. O comentário ao lado de cada campo é o que a regra produz:

```yaml
imperative:
  2s: "dize" # diz
  2p: "" # dizei
participle_active: "" # dizendo
participle_passive:
  ms: "" # dito
```

- **Campo vazio ou ausente:** vale a forma equivalente, se preenchida; senão, a regra.
- **Equivalentes:** `perfect` e `wayyiqtol`; `imperfect` e `weqatal`; `cohortative` e `jussive`, na mesma pessoa.
- **Pessoas:** `1s` a `3p`; o gênero do hebraico é ignorado. No `participle_passive`, `ms`, `fs`, `mp` e `fp`, e basta
  o `ms`.
- **Texto literal:** o que for preenchido aparece como está, inclusive *que* e pronomes. Só os complementos são
  acrescentados (*dar à luz* usa `dar.yaml`).
- **Verbos pronominais** têm arquivo próprio (`levantar-se.yaml`).

`present` (3ª pessoa) não é uma forma hebraica: serve para o particípio depois do artigo (*o que vê*).

### `template`

O campo `template` indica outro verbo como base para o que estiver em branco:

```yaml
template: fazer # em satisfazer.yaml: fiz vira satisfiz
```

Os dois infinitivos têm um final em comum, e o que vem antes dele no verbo base é trocado pelo que vem antes dele no
verbo: *fazer* → *satisfazer* (*fez* → *satisfez*), *pedir* → *medir* (*peça* → *meça*). O que for preenchido no próprio
arquivo tem prioridade.

Rodar o comando de novo não apaga o preenchido. O `ser.yaml` é usado nos passivos.

## `nouns/` e `words/`

As palavras da língua da tradução que não seguem as regras. O programa não conhece nenhuma palavra: sem estes
arquivos, tudo segue as regras gerais.

| Arquivo | O que lista |
|---|---|
| `nouns/masculine.txt`, `nouns/feminine.txt` | os substantivos cujo gênero a terminação não diz |
| `nouns/neutral.txt` | os de dois gêneros (*guia*, *intérprete*), que seguem o original |
| `nouns/uncountable.txt` | os que ficam no singular mesmo com o original no plural |
| `nouns/plural.tsv` | os plurais irregulares |
| `words/forms.tsv` | o feminino e o plural de artigos, numerais, possessivos e demonstrativos |
| `words/pronouns.tsv` | o que cada sufixo pronominal vira: possessivo, oblíquo, enclítico e junto da preposição |
| `words/contractions.tsv` | as contrações (*em* + *o* = *no*) |
| `words/particles.tsv` | as palavras que as regras usam pelo nome: *que* do subjuntivo e do relativo, *ser* da passiva, *todo* e *tudo*, e a preposição de *comigo* |

Nos arquivos `.txt`, uma palavra por linha, no singular. Nos `.tsv`, a primeira linha é a dos nomes das colunas.

## `booknames.tsv`

`code` é o código USFM do livro e `translated`, o nome que aparece no texto e no site. **Só os livros listados são
gerados**, na ordem das linhas. Sem nome, aparece o código.

`hebrew` é o nome tradicional em hebraico, e `academic`, `simple` e `phonetic`, as suas transliterações. São só para
consulta: não aparecem no texto gerado.

## `constants.tsv`

Textos da tradução que não vêm do original, como o rótulo "Capítulo" e os textos do site.
