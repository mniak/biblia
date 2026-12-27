# Plano

## Objetivo

Uma tradução própria da Bíblia tratada como projeto open source: texto gerado por programa a partir dos originais,
versionado, comparável por `git diff` e publicado como texto estruturado.

## Princípios

- A tradução parte do hebraico e do grego. A transliteração é só apoio de leitura.
- Nada gerado vai para o git; qualquer versão pode ser gerada de novo.
- Ninguém edita o texto gerado. Toda decisão humana fica em uma tabela, uma regra ou uma exceção.
- Cada fase grava um arquivo intermediário, que pode ser inspecionado.
- Dados de terceiros ficam em `assets/`, com licença e crédito no `NOTICE`.
- Por enquanto há uma única tradução, em português, e programa e tradução ficam no mesmo repositório.

## Entregas

| # | Entrega | Situação |
|---|---|---|
| 1 | Rute: `import`, `glossary`, `gloss`, `render` em USFM | Feita |
| 2 | Glossário por lema, classe e tronco | Feita |
| 3 | Texto corrido, USFM, site estático e publicação na Vercel | Feita |
| 4 | Conjugação dos verbos por regra, passivos, exceções e maiúscula nos nomes | Feita |
| 5 | Plural e gênero dos substantivos e adjetivos, artigos e junções (*no*, *da*) | Próxima |
| 6 | Ordem das palavras e exceções por versículo | Futura |
| 7 | Outros livros do AT, com os troncos aramaicos | Futura |
| 8 | NT, começando por 1 João, com os verbos gregos | Futura |
| 9 | Diagramação (`layout.tsv`), PDF com PTXprint e releases com o USFM | Futura |

## Pendências e decisões em aberto

- `biblia diff <versão> <versão>`, para comparar o texto de duas versões.
- A licença MIT cobre hoje todo o conteúdo próprio; avaliar se o texto da tradução merece CC0 ou CC BY.
- Testar a publicação na Vercel.
- O transliterador grego simples tem um erro conhecido, e seu teste falha.
- `TestPredefinedRanges` (pacote `bible`) já falhava antes da entrega 1 e precisa ser investigado.
- O leitor antigo do WLC (tanach.us) ignora o qere. O AT agora vem do morphhb, então ele não é usado na tradução.
