# Implementação — ciclo 8: C8-OBLIQUE

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `3b192db`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Implementação e decisões

- `tools/biblia/hebrew/oblique.go`: `ObliqueSuffixes` reconhece palavras inteiras de dois registros H, hospedeiro
  871a/996 com R e sufixo 2967a/Sp1cs, retornando índices originais. Reutiliza os helpers de palavra intactos.
- `tools/biblia/portuguese/oblique.go`: `ObliquePronoun` exige os pares exatos 871a/em ou 996/entre, com condições
  agrupadas. Apenas meu/mim retornam mim; toda abstenção preserva o sufixo literalmente. A preposição não é escrita.
- `tools/biblia/translate/gloss.go`: cálculo C8 acrescentado antes da aplicação única, sobre a mesma glosa e todos
  os tokens originais. Acumula somente diferenças de Translation no sufixo.
- `docs/implementation.md` e `tables/README.md`: documentadas as guardas inseparáveis, a nova exceção sobre
  preenchimento, a exclusão 4480 e a avaliação distinta de entre versus em.

Reconhecedores e matrizes C1–C7, helpers, `Referent`, pipeline, conjugação, persistência e montador não foram
alterados. `applyTranslationChanges`, retorno de erro e verificação antes de persistir permanecem intactos.
Não houve novo tipo público, prioridade entre regras, filtro semântico ou comentário de código adicional.

## Testes

### Fonte e realização portuguesa

`hebrew/oblique_test.go` cobre ambos os lemas, idioma nas duas posições, classes e pares de lema/código,
5204a, plural, outras pessoas, caixa/espaços, truncamentos/extensões e lemas excluídos. Inclui prefixos,
nomes/verbos/artigos interpostos, sufixo não final, referências inválidas, fronteiras, índices e chaves textuais
diferentes. Zeros à esquerda coerentes conservam o contrato existente. Blocos descontínuos e malformados com
chave antes/depois do par invalidam todos os candidatos afetados, preservando outra palavra válida.

Um vetor conjunto C3–C8 verifica índices de escrita disjuntos, incluindo hospedeiro e sufixo C7 e excluindo
sua conjunção. Confere ordem de candidatos e entrada preservada, com referências de outros livros.

`portuguese/oblique_test.go` cruza lemas autorizados/excluídos, em/entre e todas as combinações indevidas,
outras preposições, lacunas/omissões, caixa/espaços, locuções, nomes e textos personalizados. Meu/mim são as
únicas entradas autorizadas sob a guarda completa; Mim permanece literal. Reaplicação confirma idempotência.

### Composição e preservação

`translate/oblique_test.go` verifica:

- Matriz efetiva com 871a/996, 4480 e 413/3807a, mantendo as guardas antigas para para/mim e rejeitando
  cruzamentos em/entre. Compara vetores, tokens e glossários integralmente e repete a geração.
- Entradas ausentes, vazias, omitidas, prontas e arbitrárias; nenhuma preposição é inserida ou alterada.
- Prefixos, preposições encadeadas, nome/verbo/artigo interposto, omissão C1/glossário e lacuna interposta,
  sufixo posterior, nomes, verbos, infinitivos, particípios, numerais, pronome livre e outras pessoas.
- Bloco descontínuo na integração real, alterando somente outra palavra válida.
- Vetor C1–C8 com baseline sintética incorporando explicitamente C1–C7 antes das duas mudanças C8.
  Inclui nome prefixado C3, terceira pessoa C4, 413/3807a, fusão C7 prefixada, ganho regular e forma explícita C2,
  regente diferente dos exemplos, 4480/de, objeto verbal/5204a e nome próprio. Preserva todos os metadados e entradas.
- Lote sintético com sufixo C8, ambos os componentes de fusão C7 e conflito posterior no sufixo C8, hospedeiro
  C7 ou sufixo C7; também índice fora da faixa. Exige erro e snapshot integralmente igual antes/depois da falha,
  inclusive para duplicatas de texto idêntico. O aplicador não precisou de alteração.
- Pausas em preposição/sufixo, maqaf presente/ausente, palavra no início e fim do versículo ou seguida de outra,
  round-trip TSV, texto/debug/texto simples/USFM, cobertura e pontuação vigentes, com meu e mim já pronto.

Atualizado apenas o controle antigo que exigia exclusão ampla de 871a/996: agora espera mim exclusivamente em
871a/em/meu e 996/entre/meu. Mantidas a autorização C7 de 5973/com/meu, as combinações cruzadas e 4480/de.
O teste foi renomeado para `TestFirstPersonGlossOtherLemmasRespectContextualRules`. Nenhum documento histórico
foi reescrito. Os testes novos são sintéticos, sem gen, downloads ou versículos completos copiados.

## Comandos e resultados

1. `gofmt -w tools/biblia/hebrew/oblique.go tools/biblia/hebrew/oblique_test.go tools/biblia/portuguese/oblique.go tools/biblia/portuguese/oblique_test.go tools/biblia/translate/gloss.go tools/biblia/translate/first_person_test.go tools/biblia/translate/oblique_test.go`.
2. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`:
   aprovado na primeira execução.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente nove segundos.
4. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO e o DESENVOLVEDOR_2 aprovaram C8 sem bloqueadores ou correções
obrigatórias, com seus pareceres concluídos. O DESENVOLVEDOR registra concordância com ambos. As duas revisões
estão encerradas, sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

Os quatro campos em quatro versículos são critérios para validação coordenada após commit/build, não medições
realizadas aqui. Exigir 2.037 registros integralmente iguais, 81 versículos idênticos, cobertura 1.883/2.041
e todos os controles C1–C7, com dados linguísticos e tokens intactos.

A avaliação linguística deverá separar ganho de forma, relação local de separação em entre mim e dívida
lexical/regencial dos três em mim. Não certificar leitura física de tocar ou interior de responder, nem
reabrir nomeação/pertencimento C6. Comparação 4480/de, relativas, demais pessoas e contrações continuam adiadas.

Não houve build, commit/push, edição de dados, glossários, verbos ou gen. Arquivos do usuário e repositório irmão
foram preservados sem acesso. A alteração concorrente observada em `docs/cycles/cycle_8.md` não foi editada pelo
desenvolvedor.
