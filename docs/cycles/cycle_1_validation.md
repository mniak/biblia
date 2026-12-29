# Validação — ciclo 1

## Estado

Validação técnica e avaliação linguística local aprovadas após o commit de implementação `ba61bd2`.

## Comparações previstas

A baseline foi gerada com `424185f`. Sua identificação está em [cycle_1.md](cycle_1.md).

1. Conferir os hashes da fonte, dos tokens e dos dados de tabelas.
2. Regenerar com `go run ./tools/biblia build`.
3. Comparar os 2.041 segmentos com a baseline e o manifesto do design: exatamente 32 omissões C1-OBJ e três C1-PAR;
   todos os demais campos e 2.006 segmentos preservados.
4. Conferir os 25 versículos atingidos e a preservação integral dos outros 60.
5. Conferir texto simples, debug, USFM e os 85 versículos do site contra a montagem comum.
6. Encaminhar texto e resultados ao LINGUISTA_ESPECIFICADOR, registrando ganhos locais e pendências.

Comparadores temporários em Go foram preparados fora do repositório, no diretório temporário aprovado, para conferir
os segmentos, o manifesto, os versículos e os quatro formatos. Não geram nem alteram o texto bíblico.

## Resultados observados

- `go run ./tools/biblia build`: aprovado; 1.883/2.041 segmentos traduzidos (92,3%).
- Comparador de TSV e manifesto: exatamente 32 C1-OBJ e três C1-PAR; todos os 2.041 registros preservados e todos os
  campos fora das 35 traduções idênticos. As 35 referências coincidem exatamente com o manifesto do design.
- `cmp` entre tokens da baseline e tokens regenerados: igualdade byte a byte.
- Comparador de versículos: somente os 25 versículos elegíveis mudaram; os outros 60 ficaram integralmente iguais
  tanto em texto quanto em debug.
- Comparador de formatos: texto simples, debug e USFM correspondem à montagem; cada um dos 85 versículos do site
  contém exatamente o texto correspondente da mesma montagem.
- Fonte MACULA: hash preservado. Dados `.tsv` e `.yaml` das tabelas: hashes conferidos e preservados.

Comandos dos comparadores executados a partir da raiz (o prefixo temporário completo está no registro do ciclo):

```sh
go run <temp>/biblia-cycle-1-compare.go <temp>/biblia-cycle-1-baseline.tsv gen/intermediate/2-glossed/RUT.tsv
go run <temp>/biblia-cycle-1-verses.go <temp>/biblia-cycle-1-baseline.tsv gen/intermediate/2-glossed/RUT.tsv
go run <temp>/biblia-check-formats.go
cmp <temp>/biblia-cycle-1-tokens.tsv gen/intermediate/1-tokens/RUT.tsv
```

Todos encerraram com sucesso. O primeiro compara campos e conjunto de referências com o manifesto; o segundo usa
o mesmo montador nas duas versões e verifica exatamente quais versículos mudaram. O terceiro compara os arquivos
publicáveis com a montagem atual, incluindo os elementos de cada versículo no HTML. Os testes unitários versionados
cobrem generalidade e contraexemplos; esses comparadores complementam a verificação com o corpus real desta execução.

### Hashes posteriores à geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `e3972e6c6ee5bbf04d6d89ddaf6b7a716629306b3dfd43ceb949a110efa5191d` |
| `gen/output/debug/RUT.md` | `47174a27760cdc3a51e924619218d35079f73f021889fa0acb82ebf0885ab995` |

### Rastreabilidade das alterações

Todas as linhas abaixo têm idioma `H`. C1-OBJ tem lema `853`, morfologia `To`, realização anterior `com` e posterior
`-`. C1-PAR tem lema `1886j`, morfologia `Sh`, realização anterior `para` e posterior `-`.

| Regra | Referência | Hospedeiro exigido para C1-PAR |
|---|---|---|
| C1-OBJ | RUT.1.6.14.1 | — |
| C1-OBJ | RUT.2.9.9.1 | — |
| C1-OBJ | RUT.2.15.5.1 | — |
| C1-OBJ | RUT.2.17.6.1 | — |
| C1-OBJ | RUT.2.18.6.1 | — |
| C1-OBJ | RUT.2.18.12.1 | — |
| C1-OBJ | RUT.2.19.14.1 | — |
| C1-OBJ | RUT.2.21.16.1 | — |
| C1-OBJ | RUT.3.2.12.1 | — |
| C1-OBJ | RUT.3.4.4.1 | — |
| C1-OBJ | RUT.3.4.17.1 | — |
| C1-OBJ | RUT.3.14.11.1 | — |
| C1-OBJ | RUT.3.16.10.1 | — |
| C1-PAR | RUT.4.1.13.2 | RUT.4.1.13.1, Vqv2ms |
| C1-PAR | RUT.4.1.14.2 | RUT.4.1.14.1, Vqv2ms |
| C1-PAR | RUT.4.4.18.2 | RUT.4.4.18.1, Vhv2ms |
| C1-OBJ | RUT.4.6.10.1 | — |
| C1-OBJ | RUT.4.6.15.1 | — |
| C1-OBJ | RUT.4.9.11.1 | — |
| C1-OBJ | RUT.4.9.15.2 | — |
| C1-OBJ | RUT.4.10.2.1 | — |
| C1-OBJ | RUT.4.11.10.1 | — |
| C1-OBJ | RUT.4.11.20.1 | — |
| C1-OBJ | RUT.4.13.3.1 | — |
| C1-OBJ | RUT.4.15.6.1 | — |
| C1-OBJ | RUT.4.16.3.1 | — |
| C1-OBJ | RUT.4.18.6.1 | — |
| C1-OBJ | RUT.4.19.3.1 | — |
| C1-OBJ | RUT.4.19.7.1 | — |
| C1-OBJ | RUT.4.20.3.1 | — |
| C1-OBJ | RUT.4.20.7.1 | — |
| C1-OBJ | RUT.4.21.3.1 | — |
| C1-OBJ | RUT.4.21.7.1 | — |
| C1-OBJ | RUT.4.22.3.1 | — |
| C1-OBJ | RUT.4.22.7.1 | — |

### Efeitos locais e controles

- 4:18–22: as nove ocorrências de `gerou com` tornaram-se `gerou`, mantendo nomes e verbos.
- 4:1: `parte para vive para aqui` tornou-se `parte vive aqui`.
- 4:4: `conta para para meu` tornou-se `conta para meu`, preservando a preposição independente.
- 1:6: `castigou Yehvá com povo dele` perdeu somente `com`; o problema lexical de `castigou` permanece.
- Os sete `854/R`, o `854/To` de 4:5 e os dois `1886c/Sd` pertencem ao conjunto de registros integralmente preservados.
- Construções como `viu sogra ela que colheu` em 2:18 continuam exigindo trabalho de sintaxe; a validação técnica
  não afirma que a remoção de um marcador conclua a tradução da oração.

O parecer do LINGUISTA_ESPECIFICADOR confirmou independentemente as 35 omissões, a preservação dos demais segmentos,
os 25 versículos alterados e os 60 preservados. Aprovou localmente C1-OBJ e C1-PAR, sem regressão demonstrada no escopo
e sem correções adicionais para este pacote. Relativas truncadas, regência e problemas lexicais permanecem pendentes.
