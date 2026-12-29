# Implementação — ciclo 6: C6-LAMED

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `545307d`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Alteração mínima de produção

Em `tools/biblia/hebrew/first_person.go`, a condição lexical passou de `413` para `(413 || 3807a)`, agrupada antes
das demais conjunções. Essa é a única mudança no código de produção. Mantidos exatamente R, 2967a/Sp1cs, palavra
inteira de dois registros, validação estrutural e retorno de índices originais.

Helpers, parser, reconhecedores anteriores, `Referent`, função portuguesa, composição, pipeline, conjugador,
persistência e montador permanecem intactos. Não há etapa C6 adicional nem filtro por verbo, relativo, personagem
ou referência. C5/413 e C6/3807a são ramos lexicais da mesma análise. A lista existente continua calculando C3,
C4 e primeira pessoa sobre a mesma glosa, antes do único laço de aplicação.

`tables/README.md` e `docs/implementation.md` foram atualizados para distinguir o adiamento histórico C5 da nova
autorização C6. Os documentos históricos C5 não foram editados. A autorização é de forma pessoal local, inclusive
nos contextos de existência, pertencimento e nomeação; não se afirma resolução de função semântica ou oração.

## Ajustes e ampliação de testes

### Fonte hebraica

Em `hebrew/first_person_test.go`, os mesmos controles de domínio, referências e blocos passaram a executar para
ambos os lemas. Apenas 3807a saiu da lista de proibições lexicais; variantes de caixa, espaços e zero inicial foram
acrescentadas como negativas. Guardas de idioma, R/Rd/To, 2967a/5204a, pessoa, gênero/número, prefixos, interpostos,
sufixo não final, índices, malformados e blocos descontínuos mantêm as expectativas de abstenção.

O teste de domínios disjuntos agora contém 413 e 3807a na mesma lista de primeira pessoa e mantém 5973 como controle
excluído, além dos candidatos C3/C4. Outros livros e ausência de verbo anterior continuam cobertos para ambos.

### Português e composição

- A matriz portuguesa permaneceu intacta em produção e expectativas; acrescentadas as abstenções explícitas `de/em`.
- A matriz de integração passa a autorizar ambos os lemas somente com `para/meu`. Mantidos os controles de vazio,
  omissão, texto arbitrário, caixa/espaços, `Mim`, locuções e outras preposições. Entradas ausentes no glossário
  agora são verificadas para ambos os lemas.
- Os controles de contexto, interpostos omitidos/vazios e blocos descontínuos executam para 413 e 3807a. Sufixos
  nominais, verbais/5204a, plural, segunda pessoa e pronomes livres conservam suas expectativas.
- No vetor misto, a baseline sintética inclui explicitamente os resultados anteriores C1–C5; somente os dois
  candidatos incrementais 3807a passam a `mim`. Incluídos contextos verbais distintos e ocorrência sem verbo
  antecedente. Formas explícitas C2 permanecem literais, C3/C4 mantêm seus resultados e os candidatos 413 ficam
  estáveis. Tokens, glossários e todos os campos dos segmentos são comparados integralmente.
- Pausas em ambos os componentes, com/sem maqaf, sufixo `meu/mim`, round-trip TSV, texto/debug/texto simples/USFM
  e cobertura agora são exercitados para ambos os lemas. Testes adicionais cobrem a palavra sozinha no versículo
  e no fim após outra palavra: `Para mim.` e `Casa para mim.`, sem pausa interna entre preposição e pronome.
- Outros lemas com `para/com/entre/de/em` continuam literais, inclusive quando a realização seria `para/meu`.
  Geração repetida e resultado já contextualizado permanecem estáveis.

Nenhum critério estrutural ou de preenchimento foi enfraquecido. Os testes usam dados sintéticos e temporários,
sem `gen/`, downloads ou versículos completos copiados. Não foram acrescentados comentários de código.

## Comandos e resultados

1. `gofmt -w tools/biblia/hebrew/first_person.go tools/biblia/hebrew/first_person_test.go tools/biblia/portuguese/first_person_test.go tools/biblia/translate/first_person_test.go`.
2. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`:
   aprovado na primeira execução.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes, com resultados em cache quando aplicável.
4. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO e o DESENVOLVEDOR_2 aprovaram C6 sem bloqueadores ou correções
obrigatórias, com seus pareceres concluídos. O DESENVOLVEDOR registra concordância com ambos. As duas revisões
estão encerradas, sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

O manifesto incremental de 16 campos em 12 versículos permanece critério para validação coordenada após commit
e build, não medição desta implementação. Exigir 2.025 registros integralmente iguais, 73 versículos idênticos,
cobertura 1.883/2.041 e três resultados 413/C5 estáveis. Conferir a pausa real do hospedeiro de 3:17, o Sh omitido
antes do par de 4:4 e todos os controles C1–C5 e de primeira pessoa fora do domínio.

A leitura linguística deve separar ganho de forma, leituras concorrentes e dívida de construção, especialmente
em existência, nomeação e pertencimento/citação. Não declarar recuperados destinatários universais, regência,
construção com ter ou identidade dos participantes. Eventual regressão além desses limites volta ao linguista.

Não houve build, commit/push, edição de dados, verbos, glossários ou `gen/`. Arquivos do usuário e repositório
irmão foram preservados sem acesso. A alteração concorrente observada em `docs/cycles/cycle_6.md` não foi editada
pelo desenvolvedor.
