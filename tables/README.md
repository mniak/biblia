# Tabelas

Tudo nesta pasta é **para editar**. O programa cria os arquivos e acrescenta linhas, mas nunca apaga o que
você escreveu. O que está em `gen/` é o contrário: gerado, e não deve ser editado.

## O que o programa escreve aqui

| Arquivo | O programa |
|---|---|
| `booknames.tsv`, `constants.tsv` | só lê |
| `verb-exceptions.tsv` | só lê |
| `hebrew/*.yaml` | cria; se já existir, recusa |
| `glossary.tsv` | só o comando `glossary` escreve: preserva `translated`, acrescenta lemas e **recalcula** as outras colunas e a ordem |

## `glossary.tsv`

Uma linha por lema e classe e, nos verbos hebraicos, por tronco, da mais frequente para a menos frequente. Preencha só a coluna `translated`, a última. Use `-` para
omitir a palavra. Sem tradução, o texto mostra a transliteração.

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

## `hebrew/<verbo>-<lema>.yaml`

Uma tabela por verbo hebraico, com um bloco por tronco e, em cada bloco, a tradução de cada forma. O nome usa a
transliteração simples e o número do lema, porque só a transliteração se repete entre verbos diferentes.

```
biblia verb new hebrew 559 --base dizer
biblia verb new hebrew 398 --base comer --template 559
biblia verb new hebrew 1350a --blank
biblia verb check
```

- `--base dizer` vale para o primeiro tronco. Para os outros, use `--base niphal=ser`.
- Sem `--template` nem `--blank`, o programa conjuga pelas regras regulares do português. É um rascunho: revise os
  verbos irregulares e as mudanças de grafia.
- `--template` copia a tabela de outro verbo e troca o radical. Os dois precisam ter a mesma terminação. O que não
  começa pelo radical é copiado e avisado.
- As chaves precisam ficar todas presentes e na ordem em que foram criadas; `biblia verb check` confere.

As formas do particípio são `ms`, `fs`, `mp`, `fp`; as pessoas são `1cs`, `2ms`, `2fs`, `3ms`, `3fs`, `1cp`,
`2mp`, `2fp`, `3mp`, `3fp` (`3cp` no perfeito).

**Estas tabelas ainda não são usadas no texto gerado.**
