# Implementação — ciclo 5: C5-FIRST

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design e especificação autorizados:** `638ccdb`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos,
  com correção documental aplicada; código pronto para o commit de implementação pelo coordenador.
  Pendente apenas a validação coordenada do corpus, incluindo a avaliação linguística do resultado regenerado.

## Implementação e decisões

- `tools/biblia/hebrew/first_person.go`: `FirstPersonPrepositionalSuffixes` retorna índices de sufixos em palavras
  inteiras `H/413/R + H/2967a/Sp1cs`, usando `uniqueWordBlocks` e `validHebrewWord` sem alterações. Exige dois
  segmentos, preservando as guardas de referência, idioma, sequência e unicidade do bloco.
- `tools/biblia/portuguese/first_person.go`: função específica realiza `mim` somente para preposição `para` e
  sufixo `meu` ou `mim`, em caixa exata. Demais combinações retornam o sufixo literalmente.
- `tools/biblia/translate/gloss.go`: cálculo C5 acrescentado depois dos cálculos C3/C4 e antes do único laço de
  aplicação. Todas as consultas usam a mesma visão anterior às três realizações de sufixo; somente diferenças
  são armazenadas na lista privada.
- `tables/README.md` e `docs/implementation.md`: documentados o domínio específico, a nova exceção sobre
  preenchimento, matriz, exclusão integral de 3807a e aplicação conjunta sem cascata.

A errata foi respeitada: `mim → mim` é estável; `Mim` permanece literalmente `Mim`, por abstenção. Não houve
desvio do design, ampliação de C4 ou acréscimo a `Referent`. Helpers, reconhecedores e matrizes anteriores,
pipeline, conjugador, persistência e montador permanecem intactos. Código em Go, sem novos comentários.

## Testes

### Fonte — `hebrew/first_person_test.go`

- Referências de outros livros, ausência de verbo regente, ordem de índices, ausência de duplicação e entrada
  preservada. O reconhecedor não recebe nem consulta contexto de fala.
- Idioma em ambas as posições; lemas de preposição, código R, lema/código do sufixo, caixa, espaços,
  truncamento/extensão, caracteres não ASCII e exclusões nominais/verbais, plural, segunda/terceira pessoa.
- Prefixo C, preposição encadeada, nome/verbo/marcador interposto, sufixo não final e terceiro segmento.
- Referências inválidas em ambas as posições, livro vazio ou com espaços Unicode, números inválidos/estourados,
  fronteiras, chaves textuais diferentes e índices repetidos/invertidos/não consecutivos. Zeros à esquerda
  coerentes continuam aceitos pelo contrato existente.
- Blocos descontínuos após palavra ou barreira, malformados com chave extraível antes/depois do par e preservação
  de outras palavras válidas.
- Teste conjunto C3/C4/C5 exige índices disjuntos, com C4 aceitando 413/terceira pessoa e C5 rejeitando 3807a/Sp1cs.

### Português — `portuguese/first_person_test.go`

Produto das entradas de preposição e sufixo documentadas: aceitas/prontas, ausentes/vazias, omitidas, outras
preposições, locuções, formas já pessoais, caixa/espaços, nomes e textos arbitrários. Somente `para/meu` muda;
`para/mim` é estável e `Meu/Mim` permanecem literais. Reaplicação confirma idempotência.

### Composição — `translate/first_person_test.go`

- Guarda de realização efetiva com 413 e controle 3807a sob os mesmos preenchimentos; entrada ausente no glossário,
  omissão, lacuna, texto personalizado e formas prontas. Comparação integral de segmentos, tokens e glossários.
- Nome, verbo, infinitivo, particípio, numeral, pronome livre, plural e segunda pessoa; sufixo verbal `5204a`
  preservado. Prefixos, omissão interposta C1/glossário e lacuna interposta não fabricam candidato.
- Mesmo vetor com C1–C5: nome prefixado, 413/terceira pessoa, 413/primeira pessoa, 3807a/Sp1cs, verbo de contexto
  diferente de dizer, jussivo regular C2 e forma explícita protegida. A baseline sintética incorpora C1–C4 antes
  das duas mudanças C5 esperadas. Também há positivo sem verbo antecedente.
- Palavra descontínua na composição real, geração repetida e `mim` já contextualizado.
- Pausa em cada posição, maqaf presente/ausente, round-trip TSV, texto/debug/texto simples/USFM, cobertura e
  pontuação vigentes. `WordID` compartilhado não interfere no agrupamento por referência.

As suítes C1–C4 permaneceram sem alterações de expectativas. Novos testes usam entradas sintéticas e arquivos
temporários, sem dependência de `gen/`, downloads ou cópia de versículos completos. A composição mantém os três
cálculos antes do único laço de aplicação; não há política de última regra vencedora.

## Comandos e resultados

1. `gofmt -w tools/biblia/hebrew/first_person.go tools/biblia/hebrew/first_person_test.go tools/biblia/portuguese/first_person.go tools/biblia/portuguese/first_person_test.go tools/biblia/translate/gloss.go tools/biblia/translate/first_person_test.go`.
2. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`:
   aprovado na primeira execução, incluindo C1–C4.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente nove segundos.
4. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Lido o [parecer do ARQUITETO](../reviews/ARQUITETO/cycle_5_2026-12-29_08-00.md), o DESENVOLVEDOR concorda com a
aprovação sem bloqueadores de implementação e com a observação documental não bloqueadora. Corrigida a descrição
em `docs/implementation.md` para domínios disjuntos **por hospedeiro e pessoa do sufixo**: C4 e C5 compartilham 413/R,
mas se distinguem por terceira versus primeira pessoa. O ajuste é exclusivamente documental e não muda o escopo.
Conforme confirmação do coordenador, o DESENVOLVEDOR_2 também aprovou a implementação, com o mesmo único achado
documental. O DESENVOLVEDOR concorda com ambos os pareceres; a correção usa a expressão exata solicitada.
As duas revisões estão encerradas, sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

As três mudanças em três versículos são critérios para a validação coordenada após commit/build, não medições
realizadas aqui. Exigir os três campos do manifesto, 2.038 registros integralmente iguais, 82 versículos idênticos,
cobertura 1.883/2.041 e preservação dos controles C1–C4. Manter os 23 controles singulares preposicionais fora do
domínio, os 20 nominais e três verbais, além do plural preposicional. Não declarar resolvidos outros `para meu`,
regência, posse existencial ou identidade de interlocutores.

Não houve build, commit/push, alteração de dados de tabelas, glossários, verbos ou `gen/`. Arquivos do usuário e
repositório irmão foram preservados sem acesso. A alteração concorrente observada em `docs/cycles/cycle_5.md`
não foi editada pelo desenvolvedor. A aprovação linguística permanece para a releitura do corpus regenerado.
