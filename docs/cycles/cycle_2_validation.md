# Validação — ciclo 2

## Estado

Validação técnica e linguística local aprovadas após implementação `ad14a61`, revisões e regeneração.

## Critérios

- Comparar a baseline posterior ao ciclo 1 com o resultado regenerado: exatamente três campos `Translation`,
  em `RUT.1.16.4.1`, `RUT.1.20.4.1` e `RUT.3.11.4.1`.
- Preservar integralmente os outros 2.038 segmentos, todos os metadados e os 82 versículos não atingidos.
- Confirmar cobertura 1.883/2.041, arquivos de dados intactos e igualdade dos tokens.
- Conferir todos os formatos e os 85 versículos do site contra a montagem compartilhada.
- Obter aprovação linguística local e publicar em `../biblia_ptbr` pelo PUBLICADOR, com hook de `-12h` verificado.

O comparador temporário em Go `biblia-cycle-2-compare.go` confere o manifesto, metadados, cobertura e versículos.
O comparador de formatos usado no ciclo 1 será reutilizado. Ambos ficam fora do repositório no diretório temporário
aprovado; não alteram arquivos gerados.

## Resultados executados

- `go run ./tools/biblia build`: aprovado, cobertura 1.883/2.041 (92,3%).
- Comparador de segmentos e versículos: exatamente três traduções e três versículos alterados; 2.038 segmentos,
  metadados de todos os registros e os demais 82 versículos preservados.
- Comparador dos formatos: texto simples, debug, USFM e todos os 85 versículos HTML correspondem à montagem comum.
- `cmp` dos tokens: igualdade byte a byte com a baseline dos ciclos anteriores.
- Hashes de todos os dados `.tsv` e `.yaml` das tabelas: preservados. Fonte MACULA: hash preservado.

| Referência verbal | Morfologia | Negação anterior | Antes | Depois |
|---|---|---|---|---|
| RUT.1.16.4.1 | Vqj2fs | RUT.1.16.3.1, `não` | que toques | toques |
| RUT.1.20.4.1 | Vqj2fp | RUT.1.20.3.1, `não` | que chameis | chameis |
| RUT.3.11.4.1 | Vqj2fs | RUT.3.11.3.1, `não` | que temas | temas |

As três negações são `H/408/Tn`. Somente a tradução do verbo mudou. Os quatro verbos com formas explícitas,
os cinco jussivos afirmativos, as 35 omissões C1 e todos os demais controles pertencem ao conjunto inalterado.
Nenhuma palavra ou referência de versículo foi introduzida como condição de execução do código.

## Identificação dos artefatos

| Arquivo | SHA-256 após a geração |
|---|---|
| `assets/macula-hebrew/macula-hebrew.tsv` | `965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124` |
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `20a37f20efb98ba5075ef0bac9e6368dcacfeb03627fa6cada6cc73b80f189a9` |
| `gen/output/debug/RUT.md` | `7c0998e3e7dd00a5e741c26c0cb9846d61740ee3b7a852abafa672a8cbbc4f9a` |

Os hashes anteriores são os resultados aprovados do ciclo 1. A comparação utilizou as cópias preservadas
`biblia-cycle-2-baseline.tsv` e `biblia-cycle-2-baseline.md`, e não a saída anterior às omissões C1.

## Aceitação linguística

O LINGUISTA_ESPECIFICADOR confirmou independentemente o manifesto e os controles, aprovando C2-NEG sem correções
adicionais. As formas `não toques`, `não chameis` e `não temas` preservam negação, pessoa e número. Nenhuma regressão
nova foi identificada no escopo. A delimitação de `não temas todo que dirás…`, os quatro casos explícitos e os demais
problemas dos versículos continuam pendentes. O parecer completo está em `docs/reviews/LINGUISTA_ESPECIFICADOR/`.
