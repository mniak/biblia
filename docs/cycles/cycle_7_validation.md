# Validação — ciclo 7

## Estado

Implementação `e3e637f` aprovada pelos revisores, regenerada e validada técnica e linguisticamente no escopo local.

## Resultados

- Build aprovado, cobertura 1.883/2.041 (92,3%).
- Dois pares, quatro campos de tradução alterados exatamente conforme manifesto.
- Os demais 2.037 segmentos, todos os metadados e os outros 83 versículos permanecem idênticos.
- Texto simples, debug, USFM e todos os 85 versículos HTML correspondem à montagem compartilhada.
- Tokens iguais byte a byte; hashes da fonte e dados `.tsv`/`.yaml` preservados.

| Referência | Antes | Depois |
|---|---|---|
| RUT.1.8.19.2 | com | - |
| RUT.1.8.19.3 | meu | comigo |
| RUT.1.11.7.1 | com | - |
| RUT.1.11.7.2 | meu | comigo |

Saídas observadas: 1:8 termina `e comigo.`; 1:11 contém `ireis comigo;`. A conjunção permanece no segmento original;
a pausa do hospedeiro foi preservada, com pontuação após a palavra inteira. Não surgiram `com comigo`, espaços
duplicados ou resíduo transliterado. C1–C6 e seus limites semânticos permanecem no conjunto inalterado.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `3be90639ccc87d34bc5b18b33e5ea354854dbbfc4700045615261c019e3fa700` |
| `gen/output/debug/RUT.md` | `31ebcbdeed35695f6942389b0ae6582d8c076a9c07c054582757cfb4778db51d` |

Baseline e comparador preservados no diretório temporário aprovado com prefixo `biblia-cycle-7-`.

## Aceitação linguística

O especificador confirmou independentemente os dois pares, a alocação `-/comigo`, a conjunção, a pausa e os controles
C1–C6. Aprovou os ganhos locais de trato e companhia com a locutora, sem regressão atribuível à fusão.
Nomeação de Mará, pertencimento em 2:21 e demais riscos C6 continuam pendentes, sem aprovação semântica completa.
