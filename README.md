# Bíblia

Uma tradução da Bíblia para o português tratada como um projeto de código aberto: o texto é gerado por um programa
a partir dos originais, e cada decisão de tradução fica registrada e versionada.

**Estágio atual:** apenas o livro de Rute, ainda sem traduções preenchidas. Onde falta tradução, o texto mostra a
[transliteração fonética](docs/transliteration.md) da palavra original.

## Como funciona

1. O texto hebraico, com lema e morfologia de cada palavra, vem de `assets/`.
2. Você preenche as tabelas em `tables/`.
3. O programa gera texto corrido, USFM, um texto de revisão e um site em `gen/`.

Nada em `gen/` é versionado: tudo pode ser gerado de novo.

## Começando

É preciso ter Git e [Go](https://go.dev). Com [direnv](https://direnv.net), rode `direnv allow` uma vez para ter o
comando `biblia`; sem ele, use `go run ./tools/biblia` no lugar.

```
biblia build
```

Os submódulos que faltarem são baixados automaticamente. O resultado:

| Arquivo | Conteúdo |
|---|---|
| `gen/output/plaintext/RUT.txt` | texto corrido |
| `gen/output/usfm/RUT.usfm` | [USFM](https://docs.usfm.bible/) |
| `gen/output/site/` | site estático |
| `gen/output/debug/RUT.md` | texto de revisão: o que aparece como `código` ainda não tem tradução |

Para ver o site enquanto trabalha:

```
biblia serve
```

Abra <http://localhost:8080>. Ao salvar uma tabela, o programa gera tudo de novo e o navegador recarrega.

## Traduzindo

| Tabela | Para quê |
|---|---|
| `tables/<língua>/glossary.tsv` | a tradução de cada lema, por língua original |
| `tables/booknames.tsv` | nomes dos livros, e quais livros são gerados |
| `tables/constants.tsv` | textos fixos, como "Capítulo" |
| `tables/verbs/` | formas verbais que fogem da regra |

Detalhes em [`tables/README.md`](tables/README.md).

## Publicação

O `vercel.json` faz a Vercel gerar o site a cada envio: basta importar o repositório nela. Não é preciso versionar
o HTML.

## Organização

| Pasta | Conteúdo |
|---|---|
| `assets/` | fontes de terceiros, somente leitura |
| `tables/` | o que se edita |
| `gen/` | o que é gerado |
| `tools/` | código |
| `docs/` | [plano](docs/plan.md), [design](docs/design.md) e [implementação](docs/implementation.md) |

## Licença

[MIT](LICENSE.md) para o conteúdo próprio do repositório. Os dados de terceiros mantêm as suas licenças: veja o
[NOTICE](NOTICE) e [`assets/README.md`](assets/README.md).
