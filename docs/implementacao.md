# Implementação (entrega 1)

## Componentes

| Caminho | Responsabilidade |
|---|---|
| `pkg/morphhb` | Lê o XML OSIS e devolve os tokens |
| `pkg/pipeline/tsv.go` | Leitura e escrita de TSV |
| `pkg/pipeline/token.go` | Token e arquivo de tokens |
| `pkg/pipeline/glossary.go` | Atualização do glossário |
| `pkg/pipeline/gloss.go` | Aplicação do glossário |
| `pkg/pipeline/render.go` | Texto final |
| `cmd/translate` | Comandos `import`, `glossary`, `gloss`, `render` |

## Comandos

```
go run ./cmd import RUT
go run ./cmd glossary -t pt-literal
go run ./cmd gloss -t pt-literal RUT
go run ./cmd render -t pt-literal RUT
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

`go test ./pkg/morphhb/ ./pkg/pipeline/` cobre qere/ketiv, sufixos, preservação do glossário,
omissão com `-` e palavras faltantes.

## Adicionar um livro do AT

Copie o XML do mesmo commit do morphhb para `third_party/morphhb/` e rode
`make BOOK=<CÓDIGO> SOURCE=<Arquivo>.xml`, depois `make glossary`.
