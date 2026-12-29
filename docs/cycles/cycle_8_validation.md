# Validação — ciclo 8

## Estado

Implementação `5618ed9` aprovada pelos revisores, regenerada e validada técnica e linguisticamente no escopo local,
distinguindo ganho relacional de correção formal com limites semânticos.

## Resultados técnicos

- Build aprovado, cobertura 1.883/2.041 (92,3%).
- Exatamente quatro traduções `meu → mim`, conforme manifesto, em quatro versículos.
- Os demais 2.037 segmentos, todos os metadados e os outros 81 versículos preservados.
- Texto simples, debug, USFM e todos os 85 versículos HTML conferem com a montagem compartilhada.
- Tokens iguais byte a byte; hashes da fonte e dados `.tsv`/`.yaml` preservados.

| Referência | Realização local observada |
|---|---|
| RUT.1.13.20.2 | partiu em mim mão Yehvá |
| RUT.1.16.5.2 | não toques em mim |
| RUT.1.17.15.2 | entre mim e entre seu |
| RUT.1.21.13.2 | respondeu em mim |

Os três contextos com `em` não receberam, pela comparação técnica, aprovação lexical ou semântica.
A leitura física/interior/instrumental precisa ser avaliada conforme as ressalvas da especificação. O comparativo
4480/de de 3:12 e todos os controles C1–C7 permanecem iguais.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `da1035e167d4d2af4bcb4540a5acc0a83f50990e5b4496e9df26703484831cda` |
| `gen/output/debug/RUT.md` | `a11ffbd4eece959f10ac34b48bb54425342c0e6685087a5cb89ee89a34afc4cc` |

Baseline e comparador preservados no diretório temporário aprovado com prefixo `biblia-cycle-8-`.

## Aceitação linguística restrita

O especificador confirmou o manifesto e todos os controles. `Entre mim` recupera o primeiro participante da
separação, com a contraparte ainda pendente. Os três `em mim` receberam aprovação somente formal: persistem riscos
de leitura física em 1:16 e corporal/interior ou instrumental em 1:13 e 1:21. Nenhuma regressão foi demonstrada
além desses limites previamente explicitados; não foram requeridas correções adicionais neste pacote.
