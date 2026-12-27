# Implementação

## Componentes (`tools/biblia/`)

| Pacote | Responsabilidade |
|---|---|
| `translate` | Comandos `build`, `import`, `glossary`, `gloss`, `render`, `site` |
| `site` | Gerador do site estático (modelos embutidos) |
| `serve` | Servidor local com recarga automática |
| `verb` | Comandos `verb new hebrew` e `verb check` |
| `morphhb` | Lê o XML OSIS: tokens e troncos de cada verbo |
| `pipeline` | Tokens, glossário, glosa, texto e USFM |
| `verbtable` | Estrutura, leitura e escrita das tabelas de verbos |
| `hebrewlexicon` | Forma de dicionário de cada lema |
| `portuguese` | Tudo o que depende do português: conjugação por regra, troca de radical e transliteração fonética |

## Uso

Tudo roda a partir da raiz do repositório. Com [direnv](https://direnv.net), rode `direnv allow` uma vez, e o
`.envrc` coloca o atalho `biblia` (um `go run`) no `PATH`. Sem direnv, use `go run ./tools/biblia`.

```
biblia build            # gera texto, USFM e site dos livros de booknames.tsv
biblia glossary         # acrescenta lemas novos ao glossário
biblia verb new hebrew 559 --base dizer
biblia verb check
go test ./tools/biblia/{morphhb,pipeline,verbtable,portuguese}/
```

Os submódulos que faltarem são baixados por `build` e `verb new`. O `build` não atualiza o glossário: rode
`glossary` depois de gerar um livro novo pela primeira vez. O uso das tabelas está em
[`tables/README.md`](../tables/README.md).

## Site e publicação

Para ver o site, rode `biblia serve` e abra <http://localhost:8080> (`--address` muda o endereço). Ele observa
`tables/`, gera de novo a cada mudança e recarrega o navegador. Mudanças no código ou nos modelos do site exigem
reiniciar o comando.

Na Vercel, o `vercel.json` roda `tools/vercel-build.sh`, que instala o Go se preciso e executa o `build`, e publica
`gen/output/site`. Os submódulos precisam ser públicos.

## Regras de importação

- `<w type="x-ketiv">` vira `kq=k`; `<w>` dentro de `<rdg type="x-qere">` vira `kq=q`. Outras notas são ignoradas.
- Texto, lema e morfologia são divididos em `/`. Um segmento sem lema é identificado pela morfologia.
- Em Amós 6:14 há um lema a mais que os segmentos; os excedentes são unidos no último.

## Testes

Cobrem qere/ketiv, sufixos, a leitura de todo o AT, preservação do glossário, ordem das chaves nas tabelas de
verbos, conjugação regular e troca de radical.
