# Implementação — ciclo 7: C7-WITH

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `2320a35`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Implementação

- `hebrew/comitative.go`: reconhecedor específico `ComitativeSuffixes`, retornando índices originais do sufixo.
  Reutiliza os helpers intactos de palavra inteira. Aceita 5973/5978 com R e 2967a/Sp1cs, com 2050b/C inicial
  opcional. Não recebe traduções, pausas ou informação discursiva e não altera os domínios anteriores.
- `portuguese/comitative.go`: decisão conjunta `Comitative`, positiva exclusivamente para `com/meu`.
  Retorna `comigo` com autorização ou string vazia e abstenção; a string vazia nunca é escrita nos segmentos.
- `translate/gloss.go`: lista privada por índice renomeada para `translationChange`, incluindo hospedeiro e
  sufixo C7. C3/C4/C5-C6/C7 consultam a mesma glosa antes das realizações. Uma decisão C7 agenda conjuntamente
  preposição `pipeline.Omit` e sufixo `comigo`; a conjunção fica fora das escritas.
- `applyTranslationChanges`: primeira passagem valida faixa e ausência de duplicação de todos os índices;
  segunda passagem aplica somente após sucesso integral. Duplicata com texto idêntico também é conflito.
  Erros descritivos em inglês; não há atribuição parcial, pânico esperado ou política de última regra vencedora.
- `glossTokens` passa a retornar `([]pipeline.Glossed, error)`, com `nil, err` em falha. `glossBook` verifica o
  erro antes de `WriteGlossed`, encaminhando-o pelo fluxo existente até `cobra.CheckErr` sem ajuda de uso.
- Documentação corrente atualizada com a nova exceção conjunta, alocação fixa, prefixo protegido, cobertura,
  erro antes da aplicação e limites de interpretação C6 preservados.

A atomicidade é da decisão do par e do lote contextual em memória. C1 já foi calculado na glosa local, mas erro
impede retorno utilizável e persistência desse intermediário. Não se promete transação do build inteiro nem
rollback de livros anteriormente processados. Helpers, pipeline genérico, conjugador, TSV, montador e dados
linguísticos não foram alterados. Nenhum comentário de código foi acrescentado.

## Testes

### Fonte e política portuguesa

`hebrew/comitative_test.go` cobre os dois lemas com/sem conjunção, os padrões cruzados sintéticos, idioma de todas
as posições, códigos/lemas divergentes, prefixos/interpostos/sufixos posteriores, referências inválidas, fronteiras,
índices, zeros à esquerda coerentes, blocos descontínuos e registros malformados com chave antes/depois do par.
O teste misto C3/C4/C5-C6/C7 exige disjunção de todos os índices escritos, incluindo hospedeiros C7 e excluindo
o índice da conjunção. Confere ordem, ausência de duplicação e imutabilidade da entrada.

`portuguese/comitative_test.go` cruza traduções dos dois componentes, aprovando apenas `com/meu`. Inclui todas as
formas parciais/canônicas, caixa/espaços, locuções, nomes, vazios e omissões; nenhuma falha autoriza texto parcial.

### Aplicação do lote

`translate/changes_test.go` verifica lote vazio, sucesso modificando somente Translation, duplicatas com textos
iguais/diferentes, conflito no hospedeiro ou sufixo depois de uma fusão completa e outra mudança válida, índices
negativos/fora da faixa e vetor vazio. Todos os cenários de falha comparam o vetor inteiro ao snapshot original,
comprovando ausência de qualquer atribuição anterior à validação completa.

### Composição, montagem e regressões

`translate/comitative_test.go` cobre:

- Matriz conjunta sobre os dois lemas, com/sem conjunção e prefixo regular, personalizado, vazio ou omitido.
  Comparação integral dos dois componentes e demais segmentos; ausência de alteração em toda abstenção.
- Entradas ausentes no glossário, pares `-/comigo` e `comigo/-`, pares parciais e geração repetida. A saída
  canônica usada como entrada permanece estável por abstenção, sem relocalização.
- Prefixos e interpostos omitidos por C1/glossário ou vazios, nomes/verbos, preposições encadeadas, outras pessoas
  e palavra descontínua na composição real.
- Vetor misto C1–C7 com baseline sintética explicitamente incorporando os resultados C1–C6 antes das duas fusões.
  Compara todos os campos, tokens e glossários e mantém forma explícita C2 literal.
- Pausa em todas as posições de R Sp e C R Sp, ambos os lemas, com/sem maqaf, início/fim de versículo e palavra
  seguida por outra. Texto/debug/texto simples/USFM, round-trip TSV, cobertura, única emissão e pontuação vigentes.
- Emissão, transliteração ou omissão do prefixo conforme seu preenchimento anterior; nenhum `e` é fabricado.

As chamadas privadas dos testes existentes usam o helper de teste `requireGlossTokens`, que captura o erro e
exige sucesso antes de retornar segmentos para comparação. Não mascara erro como vetor vazio ou resultado parcial.

### Ajuste de um controle histórico incompatível com o novo domínio

Na primeira execução, todos os testes novos passaram, mas `TestFirstPersonGlossOtherLemmasRemainLiteral` ainda
exigia igualdade integral para 5973/R + 2967a/Sp1cs com `com/meu`. Esse controle C6 foi expressamente substituído
pelo domínio positivo C7 na especificação atual. Renomeado para `TestFirstPersonGlossOtherLemmasRespectComitative`
e acrescentada somente essa expectativa conjunta `-/comigo`. Todos os demais lemas/preenchimentos do controle
mantêm igualdade, incluindo 854/R. Isso não altera o reconhecedor ou a matriz C5/C6 nem os registros históricos;
evita exigir simultaneamente preservação e fusão do par agora autorizado.

Os testes são sintéticos, sem dependência de `gen/`, downloads ou cópia de versículos completos.

## Comandos e resultados

1. `gofmt -w` nos treze arquivos Go novos ou alterados.
2. Primeira execução dos quatro pacotes: passou em hebraico, português e pipeline; integração apresentou somente
   a expectativa histórica incompatível descrita acima. Nenhuma correção de produção foi necessária.
3. `gofmt -w tools/biblia/translate/first_person_test.go` após o ajuste desse controle.
4. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`:
   aprovado, incluindo as suítes anteriores com o único ajuste de domínio autorizado descrito.
5. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente nove segundos.
6. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO e o DESENVOLVEDOR_2 aprovaram C7 sem bloqueadores ou correções
obrigatórias, com seus pareceres concluídos. O DESENVOLVEDOR registra concordância com ambos. As duas revisões
estão encerradas, sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

O manifesto de dois pares/quatro campos/dois versículos permanece critério de validação coordenada posterior,
não medição desta implementação. Exigir 2.037 registros integralmente iguais, 83 versículos idênticos, cobertura
1.883/2.041, dois vocábulos a menos e prefixo/pausa originais intactos. O relatório de corpus deve ligar as duas
referências de cada par à forma conjunta: preposição e pessoa continuam representadas em `comigo`.

Preservar controles C1–C6 e as ressalvas de nomeação/pertencimento/existência; C7 não reabre C6 nem contabiliza
essas pendências como ganhos. A aceitação linguística exige releitura de 1:8 e 1:11 após regeneração.

Não houve build, commit/push, edição de dados, glossários, verbos ou `gen/`. Arquivos do usuário e repositório irmão
foram preservados sem acesso. A alteração concorrente observada em `docs/cycles/cycle_7.md` não foi editada pelo
desenvolvedor.
