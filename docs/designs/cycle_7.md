# Design — ciclo 7: C7-WITH

## 1. Decisão e viabilidade

Implementar somente [C7-WITH](../specifications/cycle_7.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_7_2026-12-29_08-25.md).
**Design viável e liberado para implementação, sem bloqueadores.**

Escolha: reconhecedor específico em hebraico, decisão conjunta em português e aplicação diferida com validação
prévia de conflitos em `translate`. A saída canônica é preposição `-`, sufixo `comigo`. Ambos os segmentos
continuam representados. Não alterar helpers de palavra, conjugador, pipeline genérico, TSV, montador ou dados.
Entre/mim e as questões oracionais C6 permanecem fora do pacote.

## 2. Fonte: palavra inteira com conjunção opcional

Adicionar `tools/biblia/hebrew/comitative.go`:

```go
func ComitativeSuffixes(segments []SourceSegment) []int
```

Retornar índices originais de sufixos elegíveis, em ordem e sem duplicação; a preposição é sempre `i-1`.
Percorrer `uniqueWordBlocks`, exigindo `validHebrewWord` e tamanho dois ou três. Se houver três registros,
o primeiro precisa ser exatamente `Lemma == "2050b"` e `Morph == "C"`. Para ambos os tamanhos:

- penúltimo: `Morph == "R"` e lema exatamente `5973` ou `5978`;
- último: lema exatamente `2967a` e morfologia exatamente `Sp1cs`.

Idioma H de todos os registros, referências válidas e índices consecutivos desde 1 são assegurados pelo helper.
Reutilizá-lo sem mudança: chave textual, livro sem espaços, números ASCII positivos, malformados com chave
integrados ao bloco, barreiras sem chave e invalidação de todos os blocos reaparecidos.

Não admitir 854, outros prefixos/lemas de conjunção, R Nc Sp, R V Sp, plural, outras pessoas, 5204a, Rd/To
ou códigos incompletos/estendidos. Não saltar registro omitido/vazio. Pausas, maqaf, tradução do prefixo e
verbo regente não participam da elegibilidade. O reconhecedor não contém português ou convenção de omissão.

## 3. Decisão portuguesa conjunta

Adicionar `tools/biblia/portuguese/comitative.go`:

```go
func Comitative(preposition, suffix string) (string, bool)
```

Retornar `"comigo", true` exclusivamente para `preposition == "com" && suffix == "meu"`.
Para qualquer outro par, retornar `"", false`. O booleano autoriza o resultado conjunto; a string vazia de
abstenção nunca é escrita em segmento. A composição codifica a supressão técnica com `pipeline.Omit`.

Essa API pequena é suficiente porque a alocação é única e fixa. Não retornar uma tradução parcial, não usar
TrimPrefix, normalização, busca textual ou reparação de pares. Não acrescentar contrações gerais ou tabelas.

Preservar integralmente, por abstenção, `com/mim`, `com/comigo`, `-/meu`, `com/-`, `comigo/meu`, valores
vazios, omitidos, personalizados, locuções e variantes de caixa/espaços. `-/comigo` é estável por abstenção;
`comigo/-` também permanece, sem relocalização. Nenhuma tradução de prefixo entra nesta função.

## 4. Cálculo comum, conflitos e propagação de erro

### Representação privada de alterações

Em `translate/gloss.go`, promover o pequeno tipo privado atual para escopo de pacote e renomeá-lo:

```go
type translationChange struct {
    index int
    text string
}

func applyTranslationChanges(glossed []pipeline.Glossed, changes []translationChange) error
```

O helper tem somente duas passagens, sem motor de regras:

1. Validar todos os índices antes de escrever: faixa válida e ausência de duplicação num mapa local.
2. Após sucesso integral, atribuir `Translation` de cada índice.

Qualquer índice repetido é conflito, mesmo com texto igual. Retornar erro descritivo em inglês, por exemplo
`conflicting translation changes at segment %d (%s)`, sem aplicar qualquer mudança da lista. Índice fora de
faixa também retorna erro antes das atribuições, sem pânico. Não resolver por ordem, ignorar duplicata ou manter
parcialmente uma fusão. O mapa valida todos os índices escritos, não somente sufixos.

### Integração

Manter C1/C2 e o vetor `source` completo. Calcular C3, C4 e primeira pessoa C5/C6 como atualmente, acumulando
diferenças na lista renomeada. Acrescentar o cálculo C7 antes da aplicação:

1. Para cada índice `i` de `ComitativeSuffixes(source)`, ler as traduções `glossed[i-1]` e `glossed[i]` da
   mesma visão anterior às realizações contextuais.
2. Chamar a decisão portuguesa. Em abstenção, não agendar nenhuma escrita.
3. Quando autorizada, agendar conjuntamente `(i-1, pipeline.Omit)` e `(i, "comigo")` usando a forma retornada.
4. Depois de todos os cálculos C3/C4/C5-C6/C7, chamar `applyTranslationChanges` uma vez.

O prefixo C não recebe escrita. As regras anteriores e a nova são disjuntas por domínio de fonte, mas a validação
global protege contra conflito inesperado, inclusive hospedeiro versus sufixo. Não consultar resultados já
escritos por outra regra. Não duplicar o reconhecedor de primeira pessoa ou ampliar C4 a 5978.

### Erro de execução

Alterar apenas a função privada `glossTokens` para retornar `([]pipeline.Glossed, error)`. Se a aplicação
retornar erro, retornar `nil, err`; em sucesso, retornar as glosas. Em `glossBook`, verificar o erro antes de
`pipeline.WriteGlossed`, para não persistir glosas parciais. O erro percorre o fluxo existente até `cobra.CheckErr`,
sem ajuda de uso, sem novo comando e sem RunE.

Os testes que chamam `glossTokens` devem capturar o erro e exigir sucesso antes de comparar segmentos, mantendo
suas expectativas linguísticas anteriores. Não substituir falha por vetor vazio ou reutilizar resultado parcial.
Esta mudança é necessária para o conflito exigido pela especificação, não uma nova interface pública do pipeline.

Atomicidade aqui é da decisão do par e da aplicação do lote contextual em memória. C1 já foi calculado na glosa
local; em erro não há retorno utilizável nem escrita desse intermediário. Não prometer transação de todo o build
ou rollback de arquivos de livros anteriormente processados, que não pertencem a este contrato.

## 5. Rastreabilidade e invariantes

- Preservar todos os registros e campos fora de Translation, inclusive Pause na preposição tecnicamente omitida.
- `comigo` representa preposição e pessoa conjuntamente, embora esteja armazenado no índice do sufixo.
  Não atribuir todo seu significado exclusivamente ao morfema pessoal no relatório.
- Usar `-`, nunca `""`, na preposição. O montador continua contando ambos como traduzidos e não translitera
  o registro omitido. Nenhuma lacuna é preenchida, nenhum preenchimento `-` é desfeito.
- A pausa de qualquer segmento da palavra permanece e é emitida conforme a montagem da palavra inteira.
  Não mover acento, pontuar entre componentes ou inventar atnah em 1:8.
- Prefixo 2050b/C conserva tradução efetiva byte a byte, inclusive vazio, omissão e texto personalizado.
- C1–C6 conservam domínios e resultados. Não há nova análise de gênero, participante, nomeação ou regência.

## 6. Testes exigidos

### Fonte — `hebrew/comitative_test.go`

- Ambos os lemas 5973/5978 com e sem 2050b/C, sob outros livros, sem necessidade de verbo antecedente.
  Ordem de índices, entrada imutável e nenhum candidato duplicado.
- Variar isoladamente idioma de cada posição, lema/código da conjunção, preposição e sufixo; rejeitar 854,
  5204a, Sp1cp/Sp1ms/Sp1fs, demais pessoas, Rd/To, truncamentos/extensões, caixa e espaços.
- Prefixo extra, múltiplos prefixos, artigo/nome/verbo interposto, sufixo não final, palavra de tamanho inválido.
- Referências inválidas em cada posição, fronteiras/chaves diferentes, índices repetidos/invertidos/com lacuna,
  componentes não ASCII, sinais/zero/estouro e espaços Unicode no livro. Zeros à esquerda coerentes seguem
  o contrato existente. Malformados com chave não são descartados; chave descontínua invalida todos os blocos.
- Intercalar candidatos C3/C4/C5-C6/C7: exigir disjunção do conjunto de escritas, adicionando `i-1` e `i` para
  cada fusão. Não incluir o índice da conjunção C7 nesse conjunto.

### Português — `portuguese/comitative_test.go`

Produto das traduções dos dois componentes, com única aprovação para `com/meu`. Falha isolada de cada
componente deve produzir abstenção. Incluir `com/mim`, forma já fundida em qualquer posição, pares parciais,
vazio, `-`, nomes, locuções, caixa/espaços e textos personalizados. Na composição, verificar que abstenção
conserva os dois segmentos, não apenas o retorno booleano.

### Aplicação de alterações — `translate/gloss_test.go` ou teste dedicado

- Lote sem conflito altera só Translation; lote vazio conserva integralmente o vetor.
- Duplicação de índice com textos distintos e idênticos retorna erro e preserva o vetor inteiro.
- Agendar uma fusão completa e depois uma mudança conflitante no hospedeiro ou sufixo: erro antes de qualquer
  atribuição, inclusive de outra mudança válida que apareça antes na lista.
- Índice negativo ou além do vetor após entradas válidas: erro, nenhuma atribuição e nenhum pânico.
- Comparar snapshots integrais da glosa antes/depois da falha. Não depender de um conflito natural no corpus
  para testar esse contrato: injetar o lote diretamente no helper privado.

### Composição — `translate/comitative_test.go`

- Matriz conjunta integral e pares estáveis `-/comigo` e `comigo/-`, sem relocalização. Verificar duas mudanças
  por autorização e zero em falha de qualquer guarda. Repetir geração e avaliar a saída canônica como entrada.
- Prefixo 2050b/C com `e`, texto personalizado, vazio e `-`: não participa da guarda nem da escrita. Conservar
  sua emissão/transliteração/omissão vigente; não fabricar `e` ou ignorar registro fonte.
- Testar registros omitidos por C1/glossário e lacunas interpostos, nomes/verbos e preposições encadeadas,
  `com rapariga meu`, objetos verbais e outras pessoas. Não fabricar candidato por filtrar o vetor.
- Vetor misto C1–C7 com baseline sintética explicitamente incorporando decisões anteriores; comparar todos
  os segmentos, tokens e glossários. Confirmar resultados C3/C4/C5-C6 independentes e forma explícita C2 literal.
- Pausa em cada posição de R Sp e C R Sp, com/sem maqaf, começo/fim de versículo e palavra seguida por outra.
  Exigir uma emissão de comigo, sem `com comigo`, resíduo transliterado, espaços duplos ou pontuação extra.
- Round-trip TSV, cobertura, texto/debug/USFM e metadados de ambos os afetados. Pausa final continua virando
  ponto; pausa interna da palavra é emitida depois da realização conjunta.
- Adaptar as chamadas privadas das suítes anteriores ao retorno de erro, sem modificar suas expectativas.

Os novos testes são sintéticos, independentes de `gen/`, downloads e cópia de versículos completos. Revisão
estática deve confirmar que `WriteGlossed` só é chamado em sucesso e que todos os cálculos precedem a aplicação.

## 7. Manifesto e validação posterior

Baseline: C6 publicada, base `16fe88b`, hashes do parecer BILINGUE C7 e cópia preservada antes do build.
Exigir o conjunto exato abaixo; referências são critérios de aceitação, não condições do código:

| Campo Translation | Antes | Depois |
|---|---|---|
| `RUT.1.8.19.2` | `com` | `-` |
| `RUT.1.8.19.3` | `meu` | `comigo` |
| `RUT.1.11.7.1` | `com` | `-` |
| `RUT.1.11.7.2` | `meu` | `comigo` |

São dois pares, quatro campos e dois versículos. Os cinco segmentos das palavras permanecem: a conjunção
`RUT.1.8.19.1 = e` é preservada integralmente. Conservar Pause=true em `RUT.1.11.7.1` e todos os demais
campos dos afetados. Nos 2.041 registros, 2.037 permanecem integralmente iguais; tokens/dados em disco intactos.
Cobertura 1.883/2.041; dois vocábulos emitidos a menos no total, sem mudança na contagem de segmentos.

Debug: apenas 1:8 e 1:11 mudam; 83 versículos idênticos. Esperar localmente `e comigo.` ao fim de 1:8 e
`ireis comigo;` em 1:11. Verificar formatos compartilhados, distinguindo metadados de versão do site.
O relatório vincula explicitamente as duas referências de cada par à mesma decisão e forma conjunta.

Controles: os cinco Sp1cs preposicionais restantes excluídos (três em, um entre, um de), demais pessoas,
854/R + Sp1cs sintético, nomes prefixados, vinte Sp1cs nominais, três verbais/5204a, infinitivos/particípios,
numerais e pronomes livres. Manter C1 com 35 omissões e controles; C2 com três ganhos, quatro explícitos e
cinco afirmativos; C3 com 56 nominais; C4 com 30 preposicionais; C5 com três 413; C6 com 16 3807a.

Reler 1:8 como pessoa com quem se agiu, preservando coordenação e sem promoção a coagente; 1:11 como companhia
da pessoa que fala. Não acrescentar gênero/mesma ou declarar os versículos inteiros resolvidos.

## 8. Riscos C6 e documentação

O linguista reavaliou a leitura de Mará e manteve C6 somente como resultado formal, sem certificação semântica
da nomeação. Preservar integralmente 1:20–21, 2:21, 2:18, 3:11 e genealogia. Não criar exceção por personagem,
versículo ou verbo, nem contabilizar essas pendências como ganhos C7. Eventual revisão C6 exige decisão separada.

Atualizar `tables/README.md` e `docs/implementation.md`: nova precedência sobre dois componentes, matriz única,
alocação fixa, prefixo protegido, cobertura por segmentos e erro por conflito antes da aplicação.

## 9. Arquivos e execução futura

Produção prevista: `hebrew/comitative.go`, `portuguese/comitative.go`, adaptação privada em `translate/gloss.go`
e propagação em `translate/root.go`; testes correspondentes e adaptação mecânica das chamadas anteriores.
Nenhuma mudança de domínio C1–C6, dados linguísticos ou formato persistido.

Após implementação, aplicar gofmt e executar:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na validação coordenada, regenerar por `go run ./tools/biblia build` e comparar com a baseline preservada.
Não editar `gen/` diretamente. Nesta fase houve somente documentação, sem código, dados, testes, build,
commit ou push.
