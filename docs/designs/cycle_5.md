# Design — ciclo 5: C5-FIRST

## 1. Decisão e viabilidade

Implementar somente [C5-FIRST](../specifications/cycle_5.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_5_2026-12-29_08-00.md).
**Design liberado para implementação, sem bloqueadores ou pendências linguísticas.**

O núcleo é específico: palavra H/413/R + H/2967a/Sp1cs, preposição realizada exatamente como `para` e
sufixo `meu` ou já `mim`. Reutilizar os helpers de palavra inteira existentes e a composição diferida de sufixos.
Não ampliar C4 para primeira pessoa, adicionar valores a `Referent`, alterar tabelas ou criar paradigma geral.
As três mudanças previstas ainda dependem de implementação e validação posterior.

## 2. Reconhecimento específico em `hebrew`

Adicionar `tools/biblia/hebrew/first_person.go` com:

```go
func FirstPersonPrepositionalSuffixes(segments []SourceSegment) []int
```

O retorno contém somente índices de sufixos elegíveis, em ordem original e sem duplicação. Não há necessidade
de enumeração ou struct adicional: todos os candidatos têm a mesma primeira pessoa singular, comum aos gêneros.
O hospedeiro é sempre o índice anterior. A função não contém palavras portuguesas.

Percorrer `uniqueWordBlocks(segments)`, sem mudar esse helper. Para cada bloco, exigir:

1. Exatamente dois registros e `validHebrewWord(word)` verdadeiro.
2. Primeiro registro: `Lemma == "413"` e `Morph == "R"`.
3. Segundo registro: `Lemma == "2967a"` e `Morph == "Sp1cs"`.

Comparações exatas asseguram caixa, extensão completa e domínio ASCII dos identificadores. A validação comum
já exige H nos dois registros, índices numéricos 1/2, referência completa, componentes numéricos ASCII positivos,
livro sem espaços e chave textual comum. Não usar `Token.Language()` ou `WordID`.

Preservar o algoritmo de blocos: referência com chave extraível e conteúdo inválido integra e invalida o bloco;
referência sem chave é barreira; chave reaparecida invalida todos os blocos. Nenhum prefixo, terceiro segmento,
lacuna ou omissão pode ser filtrado para fabricar um par. Não procurar preposição fora do hospedeiro imediato.
Pausas e maqaf não participam do reconhecimento; permanecem nos registros originais.

Não reconhecer `3807a` ou qualquer outro lema de preposição, mesmo com a tradução `para`. Não aceitar `5204a`,
Sp1cp, Sp1ms/Sp1fs, outras pessoas, nomes, numerais, pronomes livres, verbos, infinitivos ou particípios.
Não consultar verbo regente, personagem ou referência específica: o domínio não é um detector de fala.

Manter `PrepositionalSuffixes`, `NominalSuffixes`, `Referent` e os helpers compartilhados inalterados. O novo
reconhecedor apenas os reutiliza no nível estrutural, sem reutilizar matrizes lexicais ou autorizações pessoais.

## 3. Realização portuguesa

Adicionar `tools/biblia/portuguese/first_person.go`:

```go
func FirstPersonPrepositionalPronoun(preposition, suffix string) string
```

Retornar `mim` somente quando `preposition == "para"` e `suffix` for exatamente `meu` ou `mim`.
Em qualquer outra combinação, retornar `suffix` literalmente. O hospedeiro não é retornado nem alterado.

A identidade 413 é garantida pelo reconhecimento antes desta chamada; não precisa ser repetida na função
portuguesa porque não há alternativas lexicais dentro de C5. Isso difere de C4, cuja guarda precisa discriminar
dois grupos de lemas, e não modifica seu contrato.

Não normalizar, aparar espaços, converter caixa, cortar prefixo ou analisar locuções. Ausente/vazio e `-`
continuam lacuna/omissão; `eu`, `me`, `minha`, `meus`, `nosso`, `nós`, `de mim`, nomes ou qualquer outro
preenchimento não são reinterpretados. `Para`, `com`, `entre`, `a`, `contra`, `até`, `para com`, `para mim`
e outras realizações do hospedeiro não habilitam a regra.

O ponto fixo é **`mim → mim` em caixa exata**. A expressão com inicial maiúscula da frase explicativa da
especificação não revoga sua matriz nem a exclusão explícita de `Mim`: esse valor deve permanecer literalmente
`Mim`, sem normalização. A capitalização da saída montada continua no montador vigente.

`mim` e essa matriz estreita ficam nesta função, conforme autorização linguística. Não alterar o glossário,
YAMLs de verbos ou `words/pronouns.tsv`, nem produzir contração/fusão ou construção com `ter`.

## 4. Integração sem cascata

Em `translate.glossTokens`, conservar C2, C1 e a projeção original `source`. Manter os cálculos C3/C4 existentes
e acrescentar um terceiro cálculo **antes** do único laço que aplica `suffixTranslations`:

1. Obter índices de `hebrew.FirstPersonPrepositionalSuffixes(source)`.
2. Para cada índice `i`, consultar `glossed[i-1].Translation` e `glossed[i].Translation`, ainda anteriores
   às três realizações de sufixo.
3. Calcular a função portuguesa específica e acrescentar à lista privada apenas quando o resultado diferir.
4. Depois dos cálculos C3, C4 e C5, executar o laço único de atribuição já existente.

Os domínios são disjuntos: C3 exige hospedeiro nominal e terceira pessoa; C4 exige preposição e terceira pessoa;
C5 exige 413/R e primeira pessoa singular. Demonstrar a interseção vazia em testes, sem lógica de “última regra
vence”. 413 com terceira pessoa continua C4. Nome + Sp1cs continua excluído de C3 e de C5.

Somente `Translation` do sufixo elegível pode mudar. Não consumir, concatenar, remover ou reordenar segmentos.
Não ampliar pipeline, interface de conjugação, persistência, formatos ou montador. A glosa anterior à C5 não
é o resultado de C4 aplicado: todas as consultas usam a mesma visão anterior a C3/C4/C5.

## 5. Testes exigidos

### Fonte — `hebrew/first_person_test.go`

- Positivo sob referências de outros livros, sem exigir verbo ou contexto de fala; retorno em ordem e sem
  duplicação, entrada preservada, vazio sem candidatos.
- Alterar isoladamente H de ambas as posições; lema 413 versus 3807a, 5973, 854 e desconhecidos; R versus Rd/To,
  nome, verbo/infinitivo/particípio; 2967a versus 5204a/desconhecido; código Sp1cs versus plural, outras pessoas,
  Sp1ms/Sp1fs, truncamento, extensão, caixa, espaços ou caracteres não ASCII.
- Palavra de dois segmentos versus C R Sp, preposição encadeada, nome/verbo interposto, sufixo não final e
  registro extra. Índices 1/2 versus duplicados, invertidos, lacuna ou início diferente de 1.
- Referências inválidas em cada posição: livro vazio/com espaços Unicode, componentes vazios, não numéricos,
  sinais, zero, caracteres não ASCII, conversão excedida, menos/mais partes, fronteiras ou chaves textuais
  diferentes. Zeros à esquerda coerentes seguem o helper vigente, sem normalização de chave.
- Chave reaparecida após palavra ou barreira sem chave invalida inclusive o primeiro candidato; malformado
  com chave extraível antes/depois do par invalida o bloco. Outra palavra válida permanece elegível.
- Intercalar palavras C3, C4, C5 e exclusões e verificar índices de decisão disjuntos. Manter aceitação C4
  de 413 + terceira pessoa e exclusão C5 de 3807a + Sp1cs.

### Português — `portuguese/first_person_test.go`

Cruzar a matriz inteira com entradas aceitas/prontas e todas as abstenções documentadas: preposição vazia,
omitida, com caixa/espaços, outras preposições, locuções, preenchimento já pessoal e texto arbitrário; sufixo
vazio, `-`, `eu/me/minha/meus/nosso/nós/de mim`, nomes, locuções, `Meu/Mim` e espaços extras. Somente
`para/meu` produz mudança; `para/mim` fica estável. Reaplicação confirma idempotência. Não usar C4 para executar
essa matriz e não adicionar testes que aprovem `com mim` ou uma generalização a 3807a.

### Integração — `translate/first_person_test.go`

- Confirmar realização com outro livro, contexto verbal diferente de dizer e ausência de verbo antecedente.
  A regra local não depende de papel discursivo ou lema do regente.
- Comparar vetor completo contra baseline que incorpora C1–C4 quando esses casos estiverem na entrada.
  Apenas a tradução C5 esperada difere. Preservar tokens e glossários, contagem, ordem e todos os metadados.
- Hospedeiro/sufixo ausente no glossário, vazio, omitido, arbitrário, já `mim`, caixa/espaços e locuções.
  3807a com `para/meu` permanece; 413 com tradução diferente de `para` permanece. Testar primeira pessoa
  nominal, verbal/5204a, plural, segunda pessoa e pronomes livres sem conversão.
- Inserir segmento omitido por C1, por glossário e lacuna entre preposição e sufixo: nenhum produz par elegível.
  Testar palavra descontínua na composição real e prefixo C proibido.
- Intercalar C3/C4/C5, incluindo `para` nominal prefixado, 413 com terceira pessoa, 413 com primeira pessoa,
  3807a/Sp1cs, ganho C2 regular e forma explícita protegida. Não adaptar expectativas antigas para ampliar domínio.
- Pausa em preposição e no sufixo, maqaf presente/ausente, round-trip TSV, texto/debug/USFM, cobertura e pontuação
  vigente. Os três casos reais não exercitam pausa; os casos sintéticos são obrigatórios.
- Repetir geração e testar entrada já contextualizada `mim`. Confirmar por inspeção que todos os cálculos de
  sufixo precedem o único laço de aplicação. Preservar todas as suítes C1–C4.

Testes novos usam dados sintéticos curtos e temporários, sem depender de `gen/`, downloads ou versículos completos.

## 6. Manifesto e validação posterior

Baseline: artefatos aprovados após C4, base `36eddf2`, com hashes no parecer BILINGUE C5. Preservar cópia antes
do build e comparar as mesmas entradas. As referências abaixo são critérios de avaliação, nunca condições
de execução:

| Referência do sufixo | Antes | Depois |
|---|---|---|
| `RUT.2.21.7.2` | `meu` | `mim` |
| `RUT.3.5.6.2` | `meu` | `mim` |
| `RUT.3.17.9.2` | `meu` | `mim` |

Exigir três palavras elegíveis e exatamente três campos `translation` modificados nos 2.041 registros;
2.038 registros integralmente iguais, todos os demais campos dos afetados intactos. Tokens e dados linguísticos
em disco não mudam. Cobertura 1.883/2.041, inalterada. Não há par real já `mim`; esse controle é sintético.

No debug, somente 2:21, 3:5 e 3:17 mudam, uma substituição em cada; 82 versículos ficam idênticos. Preservar
preposições, verbos, demais palavras, espaços e pontuação. Conferir formatos compartilhados, separando eventuais
metadados de versão do site do texto bíblico. Registrar referência, lema/código dos dois componentes e
traduções antes/depois, sem alterar o formato persistido.

Controles reais obrigatórios:

- Todos os 16 pares 3807a/R + Sp1cs, inclusive destinatários claros, posse/existência, pertencimento e nomeação.
  Não selecionar alguns por verso ou contexto textual. Em 2:21, manter os dois `que para meu`; em 3:17,
  manter `deu para meu`.
- Sete outros Sp1cs preposicionais: dois `com meu`, três `em meu`, um `entre meu`, um `de meu`. Com os 16,
  são 23 controles singulares fora do domínio.
- Os 20 Sp1cs nominais e três verbais/5204a. O plural `RUT.2.20.19.2`, `para nós`, continua igual.
  O inventário de 27 preposicionais de primeira pessoa inclui 26 singulares e esse plural; não contar os três
  elegíveis duas vezes.
- C1: 35 omissões e controles 854/Sd/preposição 4:4. C2: três ganhos, quatro proibições explícitas e cinco
  afirmativos. C3: 56 nominais, com 28 `dele`, 26 `dela`, dois `delas`.
- C4: os 30 pares, com sete `ele`, 19 `ela`, dois `eles`, dois `elas`; nove ganhos e 21 controles preservados.
- 2:18 integralmente igual, além da genealogia e da delimitação pendente de 3:11. `Não que venhas` de 3:17
  permanece protegido; não modificar pessoa/tempo dos verbos ou alcance da fala.

A releitura deve confirmar complemento pessoal singular sem decidir gênero, identidade da locutora ou papel
semântico universal. Não declarar corrigidos outros `para meu`, regência global, posse existencial ou citações.

## 7. Arquivos e execução futura

Produção: `hebrew/first_person.go`, `portuguese/first_person.go` e pequena integração em `translate/gloss.go`.
Testes nos respectivos pacotes. Documentar a exceção e as exclusões em `tables/README.md` e a etapa conjunta
em `docs/implementation.md`. Helpers de palavra, reconhecedores C3/C4 e seus contratos permanecem intactos.

Após implementação, aplicar `gofmt` e executar:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na validação coordenada, regenerar por `go run ./tools/biblia build` e comparar com a baseline preservada.
Não editar `gen/` diretamente. Nesta fase foram produzidos somente documentos, sem código, dados, testes,
build, commit ou push.
