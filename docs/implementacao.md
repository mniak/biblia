# Implementação (entrega 1)

## Componentes

| Caminho | Responsabilidade |
|---|---|
| `tools/pkg/morphhb` | Lê o XML OSIS e devolve os tokens |
| `tools/pkg/pipeline/tsv.go` | Leitura e escrita de TSV |
| `tools/pkg/pipeline/token.go` | Token e arquivo de tokens |
| `tools/pkg/pipeline/glossary.go` | Atualização do glossário |
| `tools/pkg/pipeline/gloss.go` | Aplicação do glossário |
| `tools/pkg/pipeline/render.go` | Texto final |
| `tools/cmd/translate` | Comandos `import`, `glossary`, `gloss`, `render` |

## Comandos

O programa é executado a partir da raiz do repositório.

O morphhb e o texto bizantino são submódulos. Depois de clonar, rode
`git submodule update --init --depth 1` (o `make` baixa sozinho o morphhb quando o arquivo está faltando;
o bizantino, usado por `transliterate nt`, precisa desse comando).

```
go -C tools build -o biblia ./cmd
tools/biblia import RUT
tools/biblia glossary -t pt-literal
tools/biblia gloss -t pt-literal RUT
tools/biblia render -t pt-literal RUT
```

Ou `make` (`make T=<nome>`, `make glossary T=pt-literal`, `make test`).

O `make` não atualiza o glossário sozinho: ele é um arquivo seu. Rode `make glossary` depois de
importar um livro novo.

## Regras de importação

- `<w type="x-ketiv">` vira `kq=k`; `<w>` dentro de `<rdg type="x-qere">` vira `kq=q`.
- Outras notas são ignoradas.
- Texto, lema e morfologia são divididos em `/`. Se sobrar segmento sem lema, ele precisa ser um
  sufixo (`S...`); caso contrário a importação falha.

## Como traduzir

1. Abra `translations/<t>/glossary.tsv`.
2. Preencha a coluna `translation`. A coluna `freq` mostra quais palavras são mais frequentes.
3. Rode `make T=<t>`, que informa a cobertura.
4. Confira `git diff output/`.

Para criar uma tradução nova: `make glossary T=<nome>`.

## Testes

`make test` cobre qere/ketiv, sufixos, preservação do glossário,
omissão com `-` e palavras faltantes.

## Adicionar um livro do AT

Todos os livros já vêm no submódulo `assets/morphhb/`. Rode
`make BOOK=<CÓDIGO> SOURCE=<Arquivo>.xml`, depois `make glossary BOOK=<CÓDIGO> SOURCE=<Arquivo>.xml`.
