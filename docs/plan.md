# Plano

## Objetivo

Uma tradução própria da Bíblia tratada como projeto open source: texto gerado por programa a partir dos originais,
versionado, comparável por `git diff` e publicado como texto estruturado.

## Princípios

- A tradução parte do hebraico e do grego. A transliteração é só apoio de leitura.
- Ninguém edita o texto gerado. Toda decisão humana fica em uma tabela, uma regra ou uma exceção.
- Cada fase grava um arquivo intermediário, que pode ser inspecionado.
- Dados de terceiros ficam em `assets/`, com licença e crédito no `NOTICE`.
- Por enquanto há uma única tradução, em português, e programa e tradução ficam no mesmo repositório.

## Entregas

| # | Entrega | Situação |
|---|---|---|
| 1 | Rute: `import`, `glossary`, `gloss`, `render` em USFM | Feita |
| 2 | Tabelas de verbos hebraicos e seu gerador | Feita |
| 3 | Usar as tabelas de verbos no texto gerado | Próxima |
| 4 | Fase `rules` (artigo, contrações, ordem das palavras) e exceções por versículo | Futura |
| 5 | Outros livros do AT, com tabelas de verbos aramaicos | Futura |
| 6 | NT, começando por 1 João, com tabelas de verbos gregos | Futura |
| 7 | Diagramação (`layout.tsv`), PDF com PTXprint e publicação de versões | Futura |

## Pendências e decisões em aberto

- Licença da tradução (CC0 ou CC BY), antes da primeira publicação.
- O transliterador grego simples tem um erro conhecido, e seu teste falha.
- `TestPredefinedRanges` (pacote `bible`) já falhava antes da entrega 1 e precisa ser investigado.
- O leitor antigo do WLC (tanach.us) ignora o qere. O AT agora vem do morphhb, então ele não é usado na tradução.
