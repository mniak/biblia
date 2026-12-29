# Implementação — ciclo 2: C2-NEG

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design e especificação autorizados:** `5fd4c43`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Implementação

- `pipeline/gloss.go`: variante `GlossWithConjugator`, com seleção exatamente uma vez por token e glosa anterior
  passada por valor. `Gloss` mantém a assinatura e delega com seleção constante; o corpo não foi duplicado.
- `hebrew/negative.go`: reconhecimento puro de jussivo negativo com idioma explícito, identidade da negação,
  código morfológico inteiro, referências validadas, palavras consecutivas, índices 1, negação isolada e sem pausa.
  Reutiliza o parser de referências C1. O inventário de troncos foi extraído para constante privada compartilhada
  com o imperativo, mantendo as condições e os testes C1.
- `portuguese/conjugate.go`: `WithNegativeJussive` retorna cópia do conjugador e recalcula a guarda exata `não`.
  Apenas `byRule` recebe a opção de impedir inserção da partícula; somente o jussivo a ativa. Lookup direto,
  equivalente ou herdado continua com retorno antecipado. `Passive` já usa o mesmo receptor ao conjugar o auxiliar,
  propagando a visão contextual sem alteração desse fluxo. `Relative` e `VerbTable` passam a opção falsa.
- `translate/gloss.go` e `root.go`: composição com os tokens imediatamente anteriores e adaptação do conjugador
  concreto à interface. As omissões C1 continuam no laço posterior à glosa contextual.
- `tables/README.md` e `docs/implementation.md`: documentados o reconhecimento, a guarda portuguesa, a preservação
  de formas preenchidas, a propagação ao auxiliar e o limite dos quatro casos explícitos atuais.

Não houve desvio do design nem necessidade de ampliar o domínio linguístico. A implementação é em Go, sem novas
tabelas, dependências ou comentários de código adicionais.

## Testes

### Fonte hebraica

`hebrew/negative_test.go` percorre os 25 troncos e as oito terminações, com lemas diferentes e referência de outro
livro. Verifica idiomas, identidade lexical/morfológica, modos indevidos, primeira pessoa, gênero comum, dual,
códigos truncados/estendidos e não ASCII; fronteiras, índices, lacunas, inversão de palavras, comparação textual,
referências inválidas, sinais, espaços, zeros e estouros. Testa o token anterior à negação na mesma palavra,
referência inválida e antecessor válido de outro livro/idioma, além da pausa negativa.

### Pipeline e português

`pipeline/gloss_context_test.go` verifica a seleção uma vez por ocorrência, índice, valor inicial zero e glosa
anterior efetiva com pausa. Uma instância de teste identifica o conjugador usado nos caminhos normal, passivo e
relativo. Seleção constante e `Gloss` produzem os mesmos segmentos.

`portuguese/negative_test.go` verifica:

- Intercalação de chamadas regulares negativas e afirmativas na mesma instância, reflexivo e complemento literal.
- Guarda exata de tradução, incluindo desativação de uma visão previamente negativa.
- Preservação de coortativo, imperativo, perfeito, infinitivo, particípio, relativo e sugestões de tabelas.
- Igualdade dos mapas antes/depois; partícula padrão, vazia ou diversa.
- Formas preenchidas diretas e equivalentes, pronomes e partículas literais; modelo real temporário carregado por
  `verbtable.ReadDir`, incluindo uso da forma herdada por equivalência.
- Passiva com auxiliar regular, explícito, equivalente ou herdado; particípio regular e preenchido, concordância
  e complemento. Auxiliares reais preenchidos continuam com o mesmo texto.

### Composição e regressão C1

`translate/negative_test.go` compara vetores inteiros com `pipeline.Gloss`, alterando somente o campo verbal esperado.
Confere tokens e glossários não mutados, chamadas repetidas, sufixo posterior preservado, pausa no verbo, serialização
e leitura, negação ausente/vazia/omitida/divergente, texto verbal literal, omissão e lacuna. Inclui prefixo verbal,
segmento interposto omitido por C1, duplicação da palavra negativa, antecessor inválido, fronteiras, modo e idioma.
Maqaf é controle positivo, sem alterar o predicado.

Os caminhos passivos incluem derivação do qal, tronco preenchido com infinitivo ou literal, omissão e ausência de qal
utilizável. A montagem confere texto, debug, texto simples, USFM, pausa e cobertura, com jussivo negativo e afirmativo
do mesmo verbo no mesmo vetor. A suíte C1 foi mantida com as mesmas expectativas; suas chamadas privadas receberam
somente a adaptação exigida pelo design.

Os testes novos usam dados sintéticos e arquivos temporários ou leitura das tabelas existentes. Não dependem de
`gen/`, downloads ou cópia de versículos completos.

## Comandos e resultados

1. `gofmt -w` nos onze arquivos Go novos ou alterados.
2. Primeira execução dos quatro pacotes: reconhecimento, português e pipeline aprovados; cinco subcasos de integração
   falharam porque o controle tentava serializar a tradução sintética `não\n`. O formato TSV existente rejeita
   quebras de linha. O teste foi corrigido para exigir esse erro após verificar preservação e abstenção em memória;
   não houve alteração no serializador ou no comportamento de produção.
3. `gofmt -w tools/biblia/translate/negative_test.go` após o ajuste.
4. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/pipeline ./tools/biblia/translate`: aprovado.
5. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente 14 segundos.
6. `git diff --check`: aprovado.

## Limites e encaminhamento

### Aceite dos pareceres e conclusão da implementação

Lida a conclusão da revisão de implementação no [parecer do ARQUITETO](../reviews/ARQUITETO/cycle_2_2026-12-29_07-21.md).
O DESENVOLVEDOR concorda com a aprovação arquitetural para integração, sem bloqueadores ou correções obrigatórias,
e com os limites registrados: revisão estática, testes relatados pelo desenvolvedor e manifesto ainda sujeito à
comparação após regeneração.

Lida também a conclusão do [parecer do DESENVOLVEDOR_2](../reviews/DESENVOLVEDOR_2/cycle_2_2026-12-29_07-21.md),
que aprova a integração sem bloqueadores, bugs ou correções obrigatórias. O revisor confirmou os testes focais C2
e controles C1 sem cache, a formatação e a ausência de problemas em `git diff --check`.

O DESENVOLVEDOR concorda com ambos os pareceres. As duas revisões estão concluídas, sem divergências técnicas
ou ajustes pendentes. O código e este registro estão prontos para o commit da implementação pelo coordenador.
Permanece pendente apenas a validação do corpus, incluindo sua aprovação linguística após a regeneração.

### Validação do corpus pendente

A aprovação dos testes não confirma o manifesto do corpus: cabe ao coordenador regenerar e comparar exatamente
três traduções alteradas, 2.038 segmentos integralmente iguais, cobertura 1.883/2.041, as omissões C1 e todos os
controles previstos. A expectativa de mudança em 1:16, 1:20 e 3:11 permanece previsão até essa validação.

Os quatro casos com formas preenchidas de `ir`, `vir` e do auxiliar `ser` permanecem pendentes por decisão linguística.
Não se declara resolvida a construção completa dos versículos nem problemas lexicais, pronominais ou de relativas.

Não houve build, commit ou push pelo desenvolvedor, nem edição de `gen/`, dados de tabelas, verbos ou glossários.
`docs/biblia.code-workspace` e `../biblia_ptbr` foram preservados sem acesso. Alterações concorrentes observadas em
`docs/cycles/cycle_2.md` e `docs/cycles/cycle_2_validation.md` não foram editadas pelo desenvolvedor.
