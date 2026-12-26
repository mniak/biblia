# Plano

## Objetivo

Uma tradução própria da Bíblia tratada como projeto open source: texto gerado por programa a partir dos
originais, versionado, comparável por `git diff` e publicado como texto estruturado.

## Princípios

- A tradução parte do hebraico e do grego. A transliteração é só apoio de leitura.
- Ninguém edita o texto gerado. Toda decisão humana fica em um glossário, uma regra ou uma exceção.
- Cada fase grava um arquivo intermediário, que pode ser inspecionado.
- Dados de terceiros ficam em `third_party/`, com licença e crédito no `NOTICE`.

## Entregas

| # | Entrega | Situação |
|---|---|---|
| 1 | Rute: `import`, `glossary`, `gloss`, `render` e glossário de exemplo | Feita |
| 2 | Fase `rules` (artigo, contrações, ordem das palavras) e exceções por versículo | Próxima |
| 3 | Regras de morfologia (plural, gênero, conjugação) | Futura |
| 4 | Outros livros do AT (incluindo aramaico) | Futura |
| 5 | NT, começando por 1 João (texto bizantino com Strong e morfologia) | Futura |
| 6 | Exportação USFM/OSIS e publicação de versões | Futura |

## Critérios de aceite da entrega 1

- Rute completo: 85 versículos.
- O texto segue o qere; o ketiv fica registrado nos arquivos intermediários.
- Prefixos e sufixos separados, cada um traduzível.
- Atualizar o glossário nunca apaga uma tradução preenchida.
- Várias traduções convivem, cada uma com seu glossário.
- `make` refaz só o que mudou.

## Pendências e decisões em aberto

- Licença da tradução (CC0 ou CC BY), antes da primeira publicação.
- O transliterador grego simples tem um erro conhecido, e seu teste falha. Será corrigido na entrega 5.
- `TestPredefinedRanges` (`pkg/bible`) já falhava antes da entrega 1 e precisa ser investigado.
- O leitor antigo do WLC (tanach.us) ignora o qere. O AT agora vem do morphhb, então ele não é usado aqui.
