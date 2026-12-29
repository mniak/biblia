# Implementação — ciclo 4: C4-PREP

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design e especificação autorizados:** `349c73a`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Alterações e decisões

- `tools/biblia/hebrew/word.go`: extração privada de `wordBlock`, `uniqueWordBlocks` e `validHebrewWord`.
  Mantém agrupamento textual em duas passagens, barreiras sem chave, inclusão de registros malformados com chave
  extraível e invalidação de todos os blocos reaparecidos. A validação estrutural exige referência, idioma,
  índices e chave comum; sua comparação explícita de chave também protege chamadas diretas com slices mistos.
- `hebrew/nominal.go`: adaptação mecânica ao reuso privado. API, domínio nominal, prefixos e pares de sufixo C3
  permanecem iguais. `segmentReference` e os contratos C1/C2 não foram alterados.
- `hebrew/prepositional.go`: `PrepositionalSuffixes` exige palavra inteira de dois segmentos, `R` com um dos quatro
  lemas autorizados e um dos quatro pares de sufixo. Compartilha somente os traços `Referent` e a infraestrutura
  de palavra; não herda a autorização nominal dos alomorfes `1930a` e `4993c`.
- `portuguese/prepositional.go`: `PrepositionalPronoun` aplica exatamente a guarda lema/preposição e a matriz
  pronominal por referente. Abstenções retornam o sufixo original; nenhuma contração ou remoção textual de `de`.
- `translate/gloss.go`: lista privada renomeada para alterações de sufixo. Calcula C3 e C4 sobre a mesma glosa
  posterior a C1/C2; o único laço de atribuição vem depois dos dois cálculos. Somente diferenças são armazenadas.
- `tables/README.md` e `docs/implementation.md`: documentadas a exceção contextual C4, suas duas matrizes,
  exclusões, preservação de dados e composição sem cascata.

Não houve desvio do design nem nova decisão linguística. Pipeline genérico, conjugador, persistência, montador e
formatos permanecem intactos. A implementação usa Go e não acrescenta comentários de código.

## Testes

### Fonte e reuso privado

`hebrew/prepositional_test.go` cobre:

- Produto dos quatro lemas preposicionais com os quatro pares de sufixo, referências de Gênesis e Êxodo,
  ordem, índice, ausência de duplicação e preservação da entrada.
- Idiomas, classes, lemas e códigos inválidos; primeira/segunda pessoa, gênero comum, dual, caixa,
  truncamento/extensão e caracteres não ASCII. `1930a/Sp3ms` e `4993c/Sp3fp` são rejeitados em C4 e aceitos em C3.
- Referências inválidas em ambas as posições, livro com espaços Unicode, números inválidos/estourados,
  índices repetidos/invertidos/não consecutivos e chaves diferentes ou textualmente distintas.
- Registros malformados com a mesma chave antes/depois do par, barreiras sem chave e blocos descontínuos;
  outras palavras válidas permanecem elegíveis.
- Prefixos, preposições encadeadas, nomes/verbos interpostos e sufixo não final. Teste conjunto exige interseção
  vazia entre índices C3/C4, incluindo nome prefixado.
- Contrato direto de `validHebrewWord`, inclusive vazio, chaves distintas e índices com zeros à esquerda válidos.

As suítes C3 existentes permaneceram sem alterações de arquivos ou expectativas, incluindo todas as combinações
nominais e os testes de blocos/referências. As suítes C1/C2 também foram preservadas integralmente.

### Português

`portuguese/prepositional_test.go` percorre ambas as matrizes e seus cruzamentos, com lemas conhecidos e inválidos,
referentes zero/desconhecido, preposições elegíveis/inelegíveis, locuções, formas já fundidas, caixa e espaços.
Confere todas as entradas pronominais permitidas, prontas e incompatíveis, nomes próprios, texto personalizado,
`com ele`, `de ele`, `seu/sua`, vazio e omissão. Reaplicação à saída comprova idempotência.

### Composição e regressões

`translate/prepositional_test.go` verifica:

- Traduções efetivas de preposição/sufixo, entradas ausentes, guardas cruzadas, preservação integral dos tokens,
  glossários e segmentos, com alteração somente no sufixo autorizado. `WordID` compartilhado não agrupa palavras.
- Mesmo vetor com C1, C2, C3 e C4: nome prefixado e simples, nomes com traços divergentes do referente,
  complemento pessoal, objeto verbal, infinitivo, particípio, numeral, pronome livre e primeira/segunda pessoa.
- Omissões interpostas por C1 ou glossário e lacuna interposta não criam candidato. Jussivo reflexivo mantém ganho
  C2, forma preenchida permanece literal, C1-PAR omite somente seu marcador e nomes próprios seguem a normalização
  anterior. A baseline sintética incorpora explicitamente C1/C2/C3 antes das mudanças esperadas C4.
- Blocos descontínuos na integração real, chamadas repetidas e formas já adequadas.
- Pausa na preposição e no sufixo, maqaf presente/ausente, round-trip TSV, texto/debug/texto simples/USFM,
  pontuação e cobertura preservadas.

Os testes novos usam dados sintéticos e diretórios temporários, sem dependência de `gen/`, downloads ou versículos
completos copiados. A ausência de cascata também é verificável na composição: os dois cálculos precedem o único
laço que escreve as traduções de sufixo; os reconhecedores são estruturalmente disjuntos.

## Comandos e resultados

1. `gofmt -w tools/biblia/hebrew/word.go tools/biblia/hebrew/nominal.go tools/biblia/hebrew/prepositional.go tools/biblia/hebrew/prepositional_test.go tools/biblia/portuguese/prepositional.go tools/biblia/portuguese/prepositional_test.go tools/biblia/translate/gloss.go tools/biblia/translate/prepositional_test.go`.
2. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`:
   aprovado na primeira execução, incluindo os controles C1/C2/C3.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente dez segundos.
4. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO e o DESENVOLVEDOR_2 aprovaram C4 sem bloqueadores, com seus
pareceres concluídos. O DESENVOLVEDOR registra concordância com ambos. As duas revisões estão encerradas,
sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

As nove mudanças em oito versículos são critérios a confirmar pelo coordenador após commit e build, não resultados
medidos aqui. Exigir os 30 pares elegíveis, nove diferenças, 21 estáveis, 2.032 registros integralmente iguais,
77 versículos idênticos e cobertura 1.883/2.041. Preservar C1/C2 e todos os 56 resultados nominais C3. Dos antigos
49 controles Sp3 não nominais, nove são mudanças autorizadas C4 e 40 permanecem iguais.

A avaliação linguística permanece pendente; a regra não resolve regência, identidade de referente, objetos verbais,
contrações, primeira/segunda pessoa ou predicações completas. Não houve build, commit/push ou alteração de dados,
glossários, verbos ou `gen/`. Arquivos do usuário e repositório irmão foram preservados sem acesso. A alteração
concorrente observada em `docs/cycles/cycle_4.md` não foi editada pelo desenvolvedor.
