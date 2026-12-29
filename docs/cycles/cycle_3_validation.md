# Validação — ciclo 3

## Estado

Revisões arquitetural e de código aprovadas. Implementação `c8b2b00` regenerada e validação técnica aprovada;
avaliação linguística local aprovada sem correções adicionais.

## Protocolo

Após o commit da implementação, regenerar e comparar com a baseline publicada C2:

- 56 pares nominais reconhecidos, 28 traduções alteradas conforme o manifesto da especificação;
- 2.013 segmentos integralmente iguais e todos os metadados preservados;
- 21 versículos alterados, 64 idênticos, cobertura 1.883/2.041;
- tokens e dados de tabelas intactos; controles C1/C2 preservados;
- texto simples, debug, USFM e todos os versículos do site consistentes;
- aprovação linguística local e publicação pelo PUBLICADOR no repositório irmão.

As cópias `biblia-cycle-3-baseline.tsv` e `biblia-cycle-3-baseline.md`, os manifestos SHA-256 e o comparador
`biblia-cycle-3-compare.go` estão no diretório temporário aprovado, fora de `gen/` e do repositório.

## Resultados observados

- Build: aprovado; cobertura 1.883/2.041, 92,3%.
- Comparação de todos os registros contra a baseline e o manifesto da especificação: exatamente 26 `ela → dela`
  e dois `eles → delas`; 2.013 segmentos integralmente iguais e metadados de todos os registros preservados.
- Montagem antes/depois: somente os 21 versículos do manifesto mudaram; outros 64 idênticos em texto e debug.
- Texto simples, debug, USFM e todos os 85 versículos HTML correspondem à montagem compartilhada.
- Tokens iguais byte a byte; fonte e dados `.tsv`/`.yaml` das tabelas com hashes preservados.
- C1/C2 e seus controles estão no conjunto inalterado; o manifesto completo das 28 referências está na especificação.

Exemplos locais confirmados: `dois filho dela` (1:3), `nora dela com ela` (1:7), `voz delas` (1:9 e 1:14),
`para sogra dela` (1:14), `sogra dela` e `de fartura dela`, preservando `para ela` (2:18), `comandou ela sogra dela`
(3:6) e `em braço dela`, preservando `colocou dele` (4:16). Essas diferenças não corrigem os demais problemas.

## Hashes posteriores

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `8e179c72825ec551693d0055446899f622c51da49fe0b3a9409d7723caf5b0b4` |
| `gen/output/debug/RUT.md` | `ec9e48183bc9fc8a581d9cab769f802cdd9fadb1ea3284d49aca81002d2f0dd0` |

## Aceitação linguística

O LINGUISTA_ESPECIFICADOR confirmou independentemente os 56 pares elegíveis, 28 mudanças e 28 `dele` preservados,
além dos 49 sufixos não nominais intactos. Releu os 21 versículos e aprovou localmente C3-NOM, sem regressão atribuível
à regra. Concordância, léxico e ambiguidades de referência continuam pendentes, especialmente a relativa de 2:18.
