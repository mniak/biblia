# Implementação — ciclo 1

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `cebd82c`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Alterações

- `tools/biblia/hebrew/markers.go`: tipos `Marker` e `SourceSegment`, reconhecimento puro de C1-OBJ e C1-PAR,
  imperativo no domínio fechado e validação das duas referências consecutivas.
- `tools/biblia/portuguese/markers.go`: política portuguesa de omissão exclusivamente das duas funções reconhecidas.
- `tools/biblia/translate/gloss.go` e `root.go`: composição depois de `pipeline.Gloss` e antes da persistência;
  somente o campo `Translation` dos marcadores elegíveis recebe `pipeline.Omit`.
- Testes em `hebrew/markers_test.go`, `portuguese/markers_test.go`, `pipeline/markers_test.go` e
  `translate/gloss_test.go`.
- `tables/README.md`: contrato explícito de precedência, distinção entre lacuna e omissão, contexto exigido e política
  de pausas. `docs/implementation.md`: responsabilidades e ponto de composição atualizados.

## Decisões e invariantes

Seguido o recorte mínimo do design, sem mudança de interfaces existentes, estrutura de segmentos ou formato TSV.
O inventário privado de letras de tronco no reconhecedor é comparado por teste ao `hebrewStems` existente para todos
os 256 valores possíveis de byte. Os testes de fonte também cobrem cada tronco com as quatro terminações autorizadas.

C1-OBJ não depende de referência ou antecessor. C1-PAR exige idioma explícito `H` nos dois registros, adjacência no
vetor, referências válidas da mesma palavra e índices consecutivos. Prefixos antes do verbo são aceitos; segmentos
interpostos, inclusive um objeto também omitido, impedem C1-PAR. `WordID` não participa do agrupamento.

A comparação de preservação usa `pipeline.Gloss` como baseline, inclusive para `Text`: a normalização de nomes
próprios já existente pode mudar esse campo em relação ao token. Os testes comparam todos os segmentos e todos os
campos, preservam tokens e glossários de entrada e verificam serialização/leitura do intermediário com pausas.

Cobertos preenchimento arbitrário, `com`, `para`, vazio e `-` para ambas as regras; idiomas incompatíveis ou ausentes;
verbos regulares e formas explícitas; nomes, locuções, sufixos pessoais, lacunas e omissões não elegíveis; determinismo
e realização já omitida. Testes sintéticos usam referências de Gênesis e Êxodo, sem condições de execução por livro.

Os testes de montagem verificam texto, debug, texto simples e USFM; cobertura e capitalização; pausa com material na
mesma palavra ou em palavra anterior; ausência de pontuação inicial ou deslocada; pausa final convertida em ponto;
versículo inteiramente omitido; e manutenção da transliteração de lacunas e sufixos.

## Execução e resultados

1. `gofmt -w` nos oito arquivos Go novos ou alterados.
2. Primeira execução dos testes dos quatro pacotes: falhou somente uma expectativa do novo teste de sufixo.
   O controle removia o marcador da sequência e esperava equivalência, mas o transliterador considera a palavra
   inteira: sem o marcador, produzia `Vo`; com o marcador preservado e omitido, produzia `O`.
   Corrigido o teste para comparar com a omissão explícita prévia via `pipeline.Gloss`, mantendo todos os segmentos.
   Nenhuma alteração no transliterador ou no montador foi necessária.
3. `gofmt -w tools/biblia/translate/gloss_test.go` após a correção.
4. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`: aprovado.
5. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente dez segundos.
6. `git diff --check`: aprovado.

Os novos testes usam dados sintéticos, leitura das tabelas existentes para o conjugador e arquivos em `t.TempDir()`;
não dependem de `gen/` nem de downloads.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO revisou a implementação e atualizou seu parecer com aprovação,
sem impedimentos nem correções solicitadas. O DESENVOLVEDOR registra o aceite desse parecer.

O [parecer do DESENVOLVEDOR_2](../reviews/DESENVOLVEDOR_2/cycle_1_2026-12-29_07-07.md) foi lido e também aprova
a implementação sem bloqueadores, divergências técnicas ou correções obrigatórias. O DESENVOLVEDOR concorda com
ambos os pareceres, incluindo seus limites: aprovação de código e testes, sem antecipar resultados do corpus.

As duas revisões estão concluídas e não exigem ajustes. O código e este registro estão prontos para integração e
commit da fase de implementação pelo coordenador. Permanece pendente apenas a validação do corpus, incluindo
a aprovação linguística posterior à regeneração.

## Validação do corpus pendente

- Validar pelo build do coordenador o manifesto de **32 C1-OBJ + 3 C1-PAR**, os **2.041 segmentos**, os controles
  negativos e a cobertura inalterada. Os testes sintéticos não estabelecem essas contagens do corpus.
- Comparar saídas e hashes com as baselines já preservadas pelo coordenador, sem confundir metadados de versão do
  site com alterações do texto bíblico.

Não houve build, edição de `gen/`, alterações em tabelas de dados, verbos ou glossários, acesso às baselines temporárias,
commit ou push pelo desenvolvedor. A alteração concorrente observada em `docs/cycles/cycle_1.md` não pertence a esta
implementação e não foi editada pelo desenvolvedor. A aprovação linguística depende da validação posterior.
