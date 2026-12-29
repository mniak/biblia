# Validação — ciclo 5

## Estado

Implementação `6203be7` aprovada pelos dois revisores, regenerada e validada tecnicamente. Avaliação linguística
local aprovada sem correções adicionais. A precisão documental solicitada foi corrigida antes do commit.

## Resultados

- Build aprovado, cobertura 1.883/2.041 (92,3%).
- Comparador confirmou exatamente três traduções `meu → mim`, conforme manifesto, em três versículos.
- Os outros 2.038 segmentos, todos os metadados e os outros 82 versículos estão integralmente preservados.
- Texto simples, debug, USFM e 85 versículos HTML conferem com a montagem compartilhada.
- Tokens iguais byte a byte; hashes da fonte e de todos os dados `.tsv`/`.yaml` intactos.

| Referência | Morfologia | Antes | Depois |
|---|---|---|---|
| RUT.2.21.7.2 | Sp1cs | meu | mim |
| RUT.3.5.6.2 | Sp1cs | meu | mim |
| RUT.3.17.9.2 | Sp1cs | meu | mim |

Ganhos locais: `disse para mim` em 2:21 e 3:17; `dirás para mim` em 3:5. Os demais `para meu`, inclusive
`deu para meu` em 3:17, permanecem como controles fora do recorte. As melhorias C1–C4 estão preservadas.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `1bf4c9999225fc85c4de5995a81fdc0d0d5382b9a85b90f8e8b5c57901695a4b` |
| `gen/output/debug/RUT.md` | `6ba1e4f5b95f8283d92375b79e57c734a6d7926fe815b981050983a02a7ed1c1` |

Baseline, manifestos e comparador em Go preservados fora do repositório no diretório temporário aprovado com
prefixo `biblia-cycle-5-`.

## Aceitação linguística

O especificador confirmou os três pares elegíveis, 16 casos de 3807a preservados e controles C1–C4 intactos.
Aprovou localmente `disse/dirás para mim`, sem regressão atribuível à regra. Permanecem os demais usos de `para meu`
e as pendências sintáticas, conforme o escopo registrado no parecer.
