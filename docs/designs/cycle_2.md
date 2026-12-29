# Design — ciclo 2: C2-NEG

## Decisão e viabilidade

Implementar somente a [especificação C2-NEG](../specifications/cycle_2.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_2_2026-12-29_07-21.md).
O recorte é viável, sem pendências ou bloqueadores arquiteturais. São três mudanças previstas, preservando
os quatro casos explícitos e todos os ganhos C1. Este documento libera a implementação; não aprova resultados
ainda não executados.

Escolha: **seleção de conjugador por ocorrência**, antes da realização verbal. A seleção recebe a glosa efetiva
anterior; a análise hebraica reconhece a construção, e uma visão imutável do conjugador português aplica a guarda
`não`. Não adicionar proveniência persistida, parser sintático, regras de pós-processamento ou novas tabelas.

## 1. Transporte genérico no pipeline

Em `pipeline/gloss.go`, manter a interface `Conjugator` e a assinatura pública atual de `Gloss`.
Adicionar uma variante com seleção por ocorrência:

```go
func GlossWithConjugator(tokens []Token, glossaries map[string][]GlossaryEntry,
    selectConjugator func(index int, previous Glossed) Conjugator) []Glossed
```

Mover o corpo existente de `Gloss` para essa variante, sem duplicá-lo. `Gloss` delega passando uma função que
sempre retorna seu conjugador original. A função de seleção é obrigatória e retorna um conjugador utilizável;
não introduzir convenção de retorno nulo ou registro dinâmico de regras.

No começo de cada iteração, chamar a seleção exatamente uma vez com o índice atual e o segmento anterior já
glosado; no índice zero, passar `Glossed{}`. Usar o conjugador selecionado para todas as chamadas daquela
ocorrência, inclusive `Passive` e `Relative`. Selecionar por token, nunca pela quantidade de chamadas verbais.

O segmento anterior é passado por valor. Sua `Translation` vem do lookup vigente e sua `Pause` do critério
vigente da fonte. Para `408/Tn`, não há conjugação nem omissão C1 que altere esse resultado: a tradução efetiva
necessária à guarda está disponível sem repetir lookup ou procurar palavras no texto montado.

O pipeline não conhece `408`, `não`, proibição ou opções portuguesas. Não alterar sua precedência de glossário,
derivação passiva, relativo, fallback, normalização de nomes ou produção de metadados.

## 2. Reconhecimento hebraico

Adicionar `hebrew/negative.go` com uma função pura:

```go
func NegativeJussive(current, negative SourceSegment,
    beforeNegative *SourceSegment, negativePause bool) bool
```

Reutilizar `SourceSegment` de C1; `nil` significa ausência de token antes da negação. A função não recebe tradução
portuguesa. `negativePause` é informação da fonte, obtida da glosa anterior pelo mesmo critério de atnah que já
existe em `Gloss`; não criar interpretação alternativa de acentos.

Aplicar exatamente o predicado da seção 2 da especificação:

- Atual e negativo com `Lang == "H"`; negativo `Lemma == "408"`, `Morph == "Tn"`, sem pausa.
- Atual com seis bytes ASCII: `V`, tronco conhecido, `j`, pessoa `2/3`, gênero `m/f`, número `s/p`.
- Inventário exato `q N p P h H t Q o O r m M k K i l L f D j u c v z`, sem matriz tronco/modo.
- Ambas as referências válidas de cinco partes; livro não vazio, números decimais ASCII positivos com conversão
  válida; três primeiros componentes iguais textualmente; palavra atual menos palavra negativa igual a um;
  índices de segmento numericamente iguais a um.
- Se houver token antes da negação, validar sua referência e abster-se se inválida ou se suas quatro primeiras
  partes coincidirem com as da negação. Isso verifica a negação isolada no vetor, inclusive duplicação inconsistente
  de um segmento 1. Não exigir que esse token anterior seja hebraico ou esteja no mesmo versículo.

A composição fornece estritamente `tokens[i-1]` e, quando houver, `tokens[i-2]`; não há busca ou salto de segmentos.
Não exigir ausência de sufixos posteriores ao verbo, nem inspecionar maqaf. Prefixo no verbo faz falhar os índices
ou a identidade do antecessor. Pausa no verbo não é uma guarda negativa.

Reutilizar o parser privado de referências C1, que retorna partes validadas e índice do segmento. Converter as
partes de palavra já validadas para comparar números. Pode-se extrair o literal de troncos para uma constante
privada compartilhada no pacote, mantendo exatamente o predicado e os testes C1; não generalizar ambos os
reconhecedores em um motor de regras. Não usar `Token.Language()` nem `WordID`.

## 3. Política e realização portuguesas

### Visão contextual imutável

Adicionar ao conjugador português um campo privado booleano `negativeJussive` e um método:

```go
func (c *conjugator) WithNegativeJussive(negativeTranslation string) *conjugator
```

O método cria uma cópia rasa do valor do conjugador e define o booleano como a comparação exata
`negativeTranslation == "não"`. Retorna a cópia, nunca muda o receptor. Os mapas compartilhados continuam somente
de leitura. Mesmo se chamado sobre uma visão já negativa com outro texto, o booleano é recalculado, não herdado.
Vazio, `-`, `Não`, `nunca`, espaços ou qualquer outro texto desativam a política.

Esse método recebe uma tradução somente depois de o reconhecimento de fonte ter sido satisfeito pela composição.
A política portuguesa não procura `408`, não analisa referências e não contém lista de versículos.

### Impedir inserção, preservar texto preenchido

Em `Conjugate`, manter intactos o reconhecimento da base, lookup direto/equivalente, retorno antecipado de forma
preenchida, tratamento de infinitivos e particípios e concatenação de complemento. Somente o caminho regular
recebe a opção de supressão. A proteção aplica-se também às formas herdadas, já resolvidas por `verbtable.ReadDir`.

Para tornar o alcance explícito, acrescentar um argumento privado `omitSubjunctiveParticle bool` a `byRule`.
`Conjugate` passa `c.negativeJussive && f.name == "jussive"`; `Relative` e `VerbTable` passam sempre falso.
Na condição que acrescenta `tables.particles[particleSubjunctive]`, exigir também que a opção seja falsa.
Não mudar flexão, pessoa/número, reflexivo ou complemento. Não usar `TrimPrefix`, `CutPrefix`, substituição de
strings ou reconhecimento de uma palavra dentro do resultado.

A condição adicional em `f.name` impede que uma visão contextual seja usada acidentalmente para suprimir a
partícula de um coortativo em chamada direta. A elegibilidade completa da ocorrência continua sendo da análise
fonte. Uma partícula configurada diferente de `que` também deixa de ser inserida; vazia continua sem efeito textual.

### Passiva

`Passive` conserva a visão contextual ao chamar `c.Conjugate` para o auxiliar. Não construir um novo conjugador
sem contexto nesse ponto. Assim, o auxiliar regular recebe a opção, enquanto o preenchido retorna antes de
`byRule` e permanece literal. O particípio usa o caminho existente, incluindo forma preenchida ou concordância
vigente, sem consultar a opção. Complementos e ordem permanecem.

Tronco passivo preenchido com infinitivo continua no caminho normal de `Conjugate`; texto não infinitivo continua
literal. Qal ausente ou omitido não passa a gerar uma passiva. Não alterar `verbtable.Forms`, YAMLs, modelos ou
equivalências. Não fornecer formas contextuais para `ir`, `vir` ou `ser` neste ciclo.

## 4. Composição em `translate`

O construtor em `glossBook` já produz o conjugador português concreto. Criar ali uma pequena função adaptadora
que recebe a tradução negativa e retorna `pipeline.Conjugator`, delegando a `WithNegativeJussive`.
Não importar `pipeline` no código de produção português apenas para mudar o tipo de retorno do método.

Estender a função privada de composição para receber essa adaptação:

```go
func glossTokens(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry,
    conjugator pipeline.Conjugator,
    negativeConjugator func(string) pipeline.Conjugator) []pipeline.Glossed
```

`glossTokens` chama `pipeline.GlossWithConjugator`. Na seleção:

1. Para índice zero, retornar o conjugador original.
2. Projetar atual, antecessor e, quando existente, token anterior à negação em `hebrew.SourceSegment`.
3. Chamar `hebrew.NegativeJussive`, passando `previous.Pause` recebido do pipeline.
4. Sem reconhecimento, retornar o conjugador original; com reconhecimento, retornar
   `negativeConjugator(previous.Translation)`. A comparação com `não` fica no método português.

Essa função adaptadora é apenas uma ponte de tipos entre a instância concreta e a interface existente; não é
um novo serviço ou registro de políticas. Testes existentes da composição recebem a mesma adaptação de suas
instâncias portuguesas. O método concreto de retorno inferido pode ser chamado normalmente fora do pacote,
sem exportar o tipo `conjugator`.

Depois da glosa contextual, executar exatamente o laço atual de C1-OBJ/C1-PAR. Não remover, consumir ou reordenar
tokens ao construir contexto. Não alterar `Assemble`, formatos, site ou esquema TSV.

## 5. Invariantes e testes

### Reconhecedor de fonte

Em `hebrew/negative_test.go`, testar o produto dos troncos com as oito terminações autorizadas, referências de
outro livro e diferentes lemas verbais. Rejeitar cada alteração isolada: idioma de ambos, lema negativo, `Tn`,
primeira pessoa, gênero comum, dual, tronco desconhecido, modo diferente, bytes extras/truncados ou não ASCII.

Testar fronteiras de livro/capítulo/versículo, palavras iguais/invertidas/não consecutivas, índices diferentes de
um, referências malformadas, sinais, espaços, zero e estouro; comparação textual dos componentes compartilhados.
Testar token anterior na palavra negativa, referência inválida desse token, prefixo/interposto, pausa negativa,
e casos positivos com/sem token anterior, com/sem maqaf, sufixo verbal posterior e pausa no verbo. Os casos de
adjacência e sufixo também precisam passar pela composição real, não somente pelo reconhecedor isolado.

### Pipeline genérico

Testar que `Gloss` e a variante com seleção constante produzem segmentos idênticos. Com um conjugador de teste,
verificar índice, glosa anterior efetiva, valor zero inicial, seleção uma vez por ocorrência e uso da instância
selecionada nos caminhos normal, passivo e relativo. Os testes não devem introduzir palavras portuguesas como
regras do pipeline nem exigir mudança da interface `Conjugator`.

### Conjugação portuguesa e origem do texto

- Regular negativo versus afirmativo do mesmo verbo; forma reflexiva regular, preservando próclise e complemento.
- Literal não infinitivo e formas preenchidas diretas, equivalentes e herdadas de modelo, inclusive contendo
  `que`, pronomes e texto semelhante à partícula configurada. Resultado conforme comportamento anterior.
- Modelo real de teste carregado por `verbtable.ReadDir` em diretório temporário, sem editar tabelas do projeto.
- Partícula padrão, vazia e diversa; complemento contendo `que` ou a partícula configurada permanece literal.
- Passiva com auxiliar regular/preenchido, particípio regular/preenchido, auxiliar por equivalência/modelo,
  preservando gênero/número e complemento. Usar configuração sintética de auxiliar regular; não remover `ser.yaml`.
- `Relative`, `VerbTable`, coortativo e chamadas sem contexto inalterados. Intercalar negativo/afirmativo e repetir
  chamadas na mesma instância; comparar mapas e sugestões antes/depois. Testar visão negativa seguida de visão
  obtida com tradução não elegível, confirmando ausência de estado residual.

### Composição, preservação e saídas

Cobrir toda a tabela de decisões de tradução negativa, sem trim/capitalização; omissão e lacuna verbal; tronco
passivo derivado, preenchido com infinitivo, literal e sem qal utilizável. Confirmar que a negação não é duplicada,
apagada ou inserida e que o sufixo posterior continua no vetor.

Comparar o vetor inteiro com a baseline: só a tradução verbal autorizada pode mudar; `Ref`, `Lemma`, `Morph`,
`Text`, `Pause`, quantidade e ordem devem ser idênticos. Comparar `Text` com a glosa anterior, respeitando a
normalização existente de nomes. Preservar integralmente tokens e glossários de entrada. Fazer round-trip TSV
com pausa no verbo afetado e conferir a mesma política de pontuação em texto/debug/USFM.

Executar a suíte C1 inteira, adaptando apenas a construção da chamada privada de `glossTokens`; conservar suas
expectativas. Nenhum teste unitário novo depende de `gen/`, downloads ou frases completas copiadas do corpus.

## 6. Manifesto e validação: exatamente três mudanças

Preservar antes do build uma baseline dos artefatos aprovados do ciclo 1 (`e823ed4`, código de implementação
`ba61bd2`), com hashes dos tokens, glosas, saídas, fontes e tabelas, conforme o parecer bilíngue do ciclo 2.
Usar armazenamento temporário aprovado fora de `gen/`. Conferir divergências antes de interpretar resultados.

| Referência | Antes | Depois |
|---|---|---|
| `RUT.1.16.4.1` | `que toques` | `toques` |
| `RUT.1.20.4.1` | `que chameis` | `chameis` |
| `RUT.3.11.4.1` | `que temas` | `temas` |

Essas referências são manifesto de avaliação, nunca condições do programa. Comparar cabeçalho, posição e
referência dos 2.041 registros: exatamente esses três campos `translation` mudam; 2.038 registros permanecem
integralmente iguais, assim como todos os outros campos dos três afetados. Tokens, glossários e tabelas verbais
permanecem iguais. Cobertura: 1.883/2.041, sem alteração.

No debug, somente 1:16, 1:20 e 3:11 mudam; os demais 82 versículos são idênticos. Confirmar as mesmas diferenças
nos formatos compartilhados, distinguindo metadados de versão do site de texto bíblico. Listar no relatório a
negação anterior, sua realização, a morfologia do verbo e a realização antes/depois.

Controles explícitos:

- `RUT.2.8.9.1`, `RUT.3.3.11.1`, `RUT.3.14.15.1`, `RUT.3.17.11.1`: manter os quatro preenchimentos e passivas.
- Cinco afirmativos: `RUT.1.8.11.1`, `RUT.2.12.4.2`, `RUT.2.19.9.1`, `RUT.3.4.1.2`, `RUT.4.12.1.2`.
- Negação seguida de nome em 1:13, `chamai` em 1:20, coortativos em 2:2, `3808/Tn` com imperfeito em 2:8 e 2:15,
  infinitivo negativo em 2:9, relativas pendentes em 2:17–19 e 3:4.
- As 35 omissões C1 e seus controles: sete `854/R`, um `854/To`, dois `Sd`, preposição independente de 4:4,
  genealogia 4:18–22 e ganhos de 4:13/4:16.

Os três ganhos devem ser relidos como pedido/proibição/encorajamento, sem alterar pessoa ou número e preservando
o contraste com `chamai`. Não declarar resolvidos os quatro explícitos, léxico, pronomes ou predicados seguintes.

## 7. Arquivos, documentação e execução posterior

Mudanças previstas: variante genérica em `pipeline/gloss.go`; reconhecedor em `hebrew/negative.go`; método
contextual e controle de inserção em `portuguese`; composição em `translate/gloss.go` e `root.go`; testes dos
quatro pacotes. Ajustar documentação de conjugação/montagem em `tables/README.md` e responsabilidades em
`docs/implementation.md`, declarando que apenas inserção automática muda e quatro casos locais permanecem.

Após implementação, aplicar `gofmt` e executar a partir da raiz:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/pipeline ./tools/biblia/translate
go test ./tools/biblia/...
```

Na fase de validação coordenada, regenerar somente pelo comando `go run ./tools/biblia build`, sem editar `gen/`.
Registrar resultados e comparação do manifesto. Publicação em repositório irmão e hook de encerramento pertencem
à coordenação e não integram este design linguístico. Não há bloqueador real identificado para iniciar o recorte.
