# Validação — ciclo 4

## Estado

Implementação `c8f1545` aprovada pelos dois revisores, regenerada e validada tecnicamente. Avaliação linguística
local aprovada sem correções adicionais.

## Resultados

- Build aprovado: 1.883/2.041 segmentos traduzidos (92,3%).
- Comparador temporário em Go leu o manifesto da especificação e confirmou exatamente nove mudanças:
  sete `dele → ele` e duas `eles → elas`.
- Todos os 2.032 outros segmentos e todos os metadados preservados.
- Somente oito versículos mudaram; os outros 77 são idênticos em texto e debug.
- Texto simples, debug, USFM e os 85 versículos do site correspondem à montagem compartilhada.
- Tokens iguais byte a byte à baseline; hashes da fonte e de todos os dados `.tsv`/`.yaml` preservados.

| Referência | Antes | Depois |
|---|---|---|
| RUT.1.9.10.2 | eles | elas |
| RUT.1.20.2.2 | eles | elas |
| RUT.2.4.11.2 | dele | ele |
| RUT.2.10.7.2 | dele | ele |
| RUT.2.19.17.2 | dele | ele |
| RUT.2.19.23.2 | dele | ele |
| RUT.4.13.6.2 | dele | ele |
| RUT.4.16.8.2 | dele | ele |
| RUT.4.17.2.2 | dele | ele |

As diferenças locais incluem `disseram para ele`, `fez com ele` e `disse para elas`. Em 4:16, `colocou dele em braço
dela` permanece, enquanto somente o complemento de `para` passa a `ele`. As construções maiores continuam pendentes.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `fe0b4259ef6af1af299aa51102a486baa8385c44e5e4f34030faadacec898510` |
| `gen/output/debug/RUT.md` | `b57d554788fe0dacd73a2b92d699f5b863a73126fda5d17678647c4de787c93c` |

A baseline foi preservada no diretório temporário aprovado com prefixo `biblia-cycle-4-`; o comparador verifica
campos, conjunto exato de referências, cobertura e versículos. Os controles C1/C2/C3 integram o conjunto preservado.

## Aceitação linguística

O especificador confirmou independentemente 30 pares elegíveis, nove mudanças, 21 pares estáveis e 56 pares C3
preservados, além dos controles C1/C2. Aprovou localmente `para ele`, `com ele` e `para elas`, sem regressão
atribuível à regra. Regência, predicação e referência continuam pendentes; a relativa de 2:18 permanece intacta.
