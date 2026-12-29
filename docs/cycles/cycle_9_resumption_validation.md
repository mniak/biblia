# Validação — retomada C9-DESCENT

## Estado

Implementação `d56cdf4`, com ARQ-C9-01 encerrado pelos dois revisores técnicos. Build coordenado e comparação
técnica concluídos. Pareceres finais independentes LEIGO, LETRAS e BILINGUE concluídos e aprovação narrativa
consolidada pelo LINGUISTA_ESPECIFICADOR.

## Fonte utilizada

O build obteve o recurso oficial pelo loader de produção, sem dependência da cópia temporária da auditoria:

- revisão MACULA: `47db250bd55d0d8577f2a94fba114ef16c35b23c`;
- recurso: `WLC/lowfat/08-Rut-003-lowfat.xml`;
- SHA-256: `587de0cdcfd3f20c95411d37e6b700370be4081922cb1f492af1892433a63833`;
- cache gerado em `assets/macula-hebrew/lowfat/<revision>/`, ignorado pelo Git.

O loader verificou hash e alinhamento do capítulo antes de produzir a nova glosa. As auditorias de implementação
e D2 conferiram independentemente o conjunto de 412 consumidores, as duas coocorrências e as 400 folhas alinhadas.

## Comparação técnica

- `go run ./tools/biblia build`: aprovado; cobertura 1.883/2.041 (92,3%).
- Comparador em Go: quatro campos alterados conforme manifesto; 2.037 segmentos integralmente iguais e todos
  os metadados preservados. Dois versículos alterados e 83 idênticos em texto e debug.
- Texto simples, debug, USFM e todos os 85 versículos do site correspondem à montagem compartilhada.
- Tokens iguais byte a byte à baseline C8. Todos os arquivos de dados `.tsv`/`.yaml` preexistentes conferem com
  seus hashes anteriores. As cinco tabelas novas são alterações deliberadamente autorizadas e versionadas.

| Referência | Antes | Depois |
|---|---|---|
| RUT.3.3.8.2 | cairás | descerás |
| RUT.3.3.9.1 | o | para a |
| RUT.3.6.1.2 | caiu | desceu |
| RUT.3.6.2.1 | o | para a |

A saída contém `descerás para a eira;` e `desceu para a eira;`. Nome, pausa, conjunção e continuação foram
preservados. As referências são manifesto de avaliação, não condições da regra executável.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/2-glossed/RUT.tsv` | `526727f524d9f630c9b2bce6b0b56f29a04b1201192ffe6d8e621d37c4a39ece` |
| `gen/output/debug/RUT.md` | `f42d32b54981026120e5f7cf1b65099ce386543b2d3fba8f846da32c511b3965` |
| `tables/hebrew/motion_constructions.tsv` | `08cde2f9096cf69e55a8c30ebbc50f7b103fcee7021dc9ac059f09db2c4d7329` |
| `tables/portuguese/articles.tsv` | `be18b6d165d8f150b79e773ddbc285c83072685406033a3f11fac74b77be9ecf` |
| `tables/portuguese/nouns.tsv` | `f331b8ab2ff3d911405277252e966c34618b85b6c5b4b7770df5da1815f99042` |
| `tables/portuguese/relations.tsv` | `236fc4d62e0823bddd1ca5d9bc6d7f60be18cec209ce2b1b9d798602290616cf` |
| `tables/portuguese/verb_senses.tsv` | `4750728580174e5b2562a6dcc4e440e55f83edbfe35dfef4f698d2f3da862e8d` |

## Avaliação narrativa independente

Registros solicitados com identificador `cycle_9_2026-12-29_09-52`. LEIGO e LETRAS recebem somente português
antes/depois e perguntas de compreensão/construção; BILINGUE confere fonte, dados, consumidores e controles.
Nenhum deles deve usar a conclusão final de outro como premissa. A síntese do especificador ocorrerá após as três
entregas. Contagens e testes acima não substituem a demonstração de ganho em ação e destino.

LEIGO e LETRAS entregaram pareceres independentes e aprovaram o objetivo delimitado: orientação e cumprimento do
deslocamento até a eira, sem acidente, objeto derrubado ou nova atribuição à sogra. Os controles 2:10 e 3:18 foram
preservados. Ambos registraram dificuldades restantes de 3:1–8, sem declarar a visita inteira resolvida.
BILINGUE concluiu sua avaliação sem consultar os outros pareceres finais e aprovou direção, destino, participante
e contraste de orientação/cumprimento. Recontou independentemente os 412 consumidores e as duas coocorrências,
conferiu as 400 folhas e validou os controles externos. Considerou os dados construção linguística reutilizável,
sem frase pronta.

## Síntese e aprovação

O especificador aprovou C9-DESCENT após os três pareceres independentes, em
`docs/reviews/LINGUISTA_ESPECIFICADOR/cycle_9_2026-12-29_09-52.md`. Há evidência convergente de compreensão da
orientação, movimento, destino e cumprimento, com flexão e fidelidade preservadas. Não foi identificada regressão
impeditiva no recorte. A aprovação não abrange a visita inteira: 3:7–8, propósito, negociação, nascimento e relativas
gerais continuam pendentes. O ganho decorre da relação ação–destino recuperada, não da contagem de quatro campos.
