# Implementação

## Componentes (`tools/biblia/`)

| Pacote | Responsabilidade |
|---|---|
| `translate` | Comandos `build`, `import`, `glossary`, `gloss`, `render`, `site` |
| `site` | Gerador do site estático (modelos embutidos) |
| `serve` | Servidor local com recarga automática |
| `macula` | Baixa a tabela do MACULA e a divide em tokens |
| `strong` | Lê o dicionário de Strong |
| `wordnet` | Sugere palavras para as glosas, cruzando dois wordnets |
| `download` | Baixa dados de terceiros em versão fixa |
| `pipeline` | Tokens, glossário, glosa, texto e USFM |
| `portuguese` | Tudo o que depende do português: conjugação por regra e transliteração fonética |

## Uso

Tudo roda a partir da raiz do repositório. Com [direnv](https://direnv.net), rode `direnv allow` uma vez, e o
`.envrc` coloca o atalho `biblia` (um `go run`) no `PATH`. Sem direnv, use `go run ./tools/biblia`.

```
biblia build            # gera texto, USFM e site dos livros de booknames.tsv
biblia glossary         # atualiza o glossário de cada língua com todos os livros
go test ./tools/biblia/{download,wordnet,macula,strong,pipeline,portuguese,hebrew,serve,sources/byzantine}/
```

Os submódulos e a tabela do MACULA (84 MB) que faltarem são baixados pelo `build`. O `build` não atualiza o glossário: rode
`glossary` depois de atualizar as fontes. O uso das tabelas está em
[`tables/README.md`](../tables/README.md).

## Site e publicação

Para ver o site, rode `biblia serve` e abra <http://localhost:8080> (`--address` muda o endereço). Ele observa
`tables/`, gera de novo a cada mudança e recarrega o navegador. Mudanças no código ou nos modelos do site exigem
reiniciar o comando.

Na Vercel, o `vercel.json` roda `tools/vercel-build.sh`, que instala o Go se preciso e executa o `build`, e publica
`gen/output/site`. Os submódulos precisam ser públicos.

## Regras de importação

- A referência `RUT 1:1!2` dá o livro, o capítulo, o versículo e a palavra; os segmentos são numerados na ordem.
- Só são lidas as colunas `xml:id`, `ref`, `text`, `strongnumberx`, `stronglemma`, `english`, `morph` e `lang`.
- A tabela vem de uma versão fixa, conferida por SHA-256.
- A definição de Strong só é usada quando as consoantes do verbete batem com as do lema, porque os números de prefixos e
  sufixos coincidem com números de Strong de outras palavras.

## Testes

Cobrem a leitura do MACULA e de todo o AT, o download, o dicionário, preservação do glossário, classes e troncos, conjugação,
passivos, exceções, transliteração e o servidor local.
