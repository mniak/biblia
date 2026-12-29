# Design — ciclo 1

## 1. Decisão e exequibilidade

Implementar C1-OBJ e C1-PAR conforme [a especificação](../specifications/cycle_1.md), com reconhecimento da função
na fonte separado da decisão de realização portuguesa. O pacote é exequível com os dados já disponíveis em
`pipeline.Token`; não exige dependências sintáticas, novas tabelas ou mudança no TSV intermediário.

A precedência sobre preenchimentos explícitos é uma exceção deliberadamente autorizada pela especificação,
e não preservação literal do conteúdo do marcador. As decisões sobre pausas e domínio morfológico do imperativo
estão confirmadas pelo linguista na especificação e no parecer. Este design está liberado para implementação,
sem pendências de negociação; a aprovação dos resultados depende dos testes e da validação posterior.

A conferência de leitura nesta fase confirmou 2.041 tokens e 2.041 segmentos em Rute, 32 `H/853/To` com `com` e
três `H/1886j/Sh` com `para`. Os três hospedeiros são hebraicos, imediatamente anteriores na mesma palavra:
`RUT.4.1.13.1` e `RUT.4.1.14.1`, ambos `Vqv2ms`, e `RUT.4.4.18.1`, `Vhv2ms`.

Este documento define implementação e verificação futuras. Não houve implementação, execução de testes ou build
nesta fase; a aprovação do resultado linguístico depende da regeneração e da avaliação posterior.

## 2. Recorte mínimo em Go

### 2.1. Análise da fonte: `hebrew/markers.go`

Adicionar ao pacote existente `tools/biblia/hebrew`:

- `type Marker uint8`, com valores `NoMarker`, `ObjectMarker` e `ParagogicHe`;
- `type SourceSegment struct { Ref, Lang, Lemma, Morph string }`;
- `func MarkerOf(current, previous SourceSegment) Marker`;
- auxiliares privados para reconhecer imperativo e consecutividade das referências.

Essas assinaturas são o contrato proposto, não um framework de regras. `SourceSegment` é apenas a projeção dos
quatro campos necessários. Evita importar `pipeline` em `hebrew`, o que criaria ciclo: `pipeline` já usa `hebrew`.
O valor zero de `previous` representa ausência de antecessor. A análise é pura: não recebe nem altera tradução,
texto original, pausas, tabelas, nomes próprios ou saídas montadas.

`MarkerOf` retorna:

1. `ObjectMarker` somente para `current.Lang == "H"`, `Lemma == "853"` e `Morph == "To"`;
2. `ParagogicHe` somente para `current.Lang == "H"`, `Lemma == "1886j"`, `Morph == "Sh"`, antecessor hebraico
   imperativo e referências consecutivas da mesma palavra;
3. `NoMarker` em qualquer outro caso.

C1-OBJ não adquire requisitos de vizinhança ou referência: sua conjunção é exatamente a da especificação.
C1-PAR usa o antecessor imediato do vetor, sem procurar outro verbo nem pular segmentos.

#### Imperativo reconhecido

Validar o código inteiro do hospedeiro, não procurar `v` em qualquer posição nem reutilizar o parser permissivo
da conjugação portuguesa. O recorte reconhecido é um código OSHM de seis caracteres: `V`, letra de tronco hebraico
conhecida, `v`, pessoa `2`, gênero `m` ou `f`, número `s` ou `p`. Rejeitar campos extras, códigos truncados,
troncos desconhecidos, pessoa diferente, gênero ou número desconhecidos.

Precisão para o desenvolvedor: o conjunto de troncos proposto é sensível a maiúsculas e contém exatamente
`q N p P h H t Q o O r m M k K i l L f D j u c v z`. Aqui “tronco” é a letra morfológica,
não uma lista de radicais lexicais. A forma proposta é `V` + uma dessas letras + `v2` + gênero + número,
sem prefixo de idioma e com exatamente seis bytes ASCII. A presença de `v` como letra de tronco não basta:
`Vvv2ms` satisfaz a posição de modo; um código com `v` apenas na segunda posição não a satisfaz.

**Decisão linguística confirmada na especificação e no parecer:** reconhecer exatamente seis bytes ASCII,
`V` + tronco conhecido + `v` + uma das terminações `2ms`, `2fs`, `2mp`, `2fp`. Rejeitar explicitamente
`2cs` e `2cp`. A validação é estrutural sobre todos os troncos enumerados acima, sem matriz adicional de
combinações tronco/modo e sem restringir aos troncos encontrados na amostra. Segundo a conferência registrada
pelo linguista, os 4.273 imperativos locais têm somente gêneros `m/f`. O comportamento permissivo de
`parseForm` não define esse reconhecimento. A pendência morfológica está encerrada.

O inventário de letras de tronco já está explícito em `pipeline/class.go`, em `hebrewStems`. Usar esse inventário
como referência para a validação fonte; não limitar a `q` e `h`, que são apenas os troncos dos três exemplos.
Para este incremento, um conjunto privado de letras reconhecidas em `hebrew/markers.go` evita refatorar a
classificação geral. Os testes devem cobrir a correspondência com o inventário existente; futuras mudanças de
esquema precisarão manter os dois pontos consistentes. Não é necessário criar um parser completo de OSHM.

#### Referências e sequência

Para C1-PAR, decompor ambas as referências em exatamente cinco partes `book.chapter.verse.word.segment`.
Exigir livro não vazio e quatro componentes numéricos decimais positivos, sem sinal ou espaços, com conversão
sem erro. Comparar exatamente as quatro primeiras partes; exigir que o número do segmento atual menos o do
anterior seja um. Referência malformada provoca abstenção, sem pânico nem reparo automático.

Essa é a validade local do par necessária à regra: ambos os registros são adjacentes no vetor e seus índices
de segmento são consecutivos. Prefixos antes do hospedeiro são permitidos; o verbo não precisa ser segmento 1.
Não comparar `WordID`: ele é o identificador importado do morfema, não a chave usada pelo montador para agrupar
palavras. Não restringir livro, capítulo, versículo, lema do verbo ou nome do complemento.

### 2.2. Realização portuguesa: `portuguese/markers.go`

Adicionar `func OmitMarker(marker hebrew.Marker) bool` ao pacote `tools/biblia/portuguese`.

Retornar verdadeiro exclusivamente para `ObjectMarker` e `ParagogicHe`, com falso para o valor zero e valores
desconhecidos. Essa função contém a política de realização lexical nula desta tradução. O reconhecedor hebraico
não sabe que o português omite esses marcadores, e a política portuguesa não repete os predicados de fonte.

O retorno booleano expressa somente esta decisão de omissão; não é um protocolo genérico de transformação.
Não acrescentar métodos a `pipeline.Conjugator` nem restaurar `Agree`.

### 2.3. Composição: `translate/gloss.go` e `translate/root.go`

Extrair uma pequena função privada e testável em `translate/gloss.go`:

`func glossTokens(tokens []pipeline.Token, glossaries map[string][]pipeline.GlossaryEntry, conjugator pipeline.Conjugator) []pipeline.Glossed`

Fluxo:

1. Obter os segmentos pelo `pipeline.Gloss` existente, preservando integralmente sua lógica verbal e de nomes.
2. Percorrer os tokens da fonte na ordem original. Projetar atual e antecessor imediato em `hebrew.SourceSegment`.
3. Consultar `hebrew.MarkerOf` e depois `portuguese.OmitMarker`.
4. Somente quando a política retornar verdadeiro, atribuir `pipeline.Omit` ao campo `Translation` do segmento
   correspondente. Não executar outras atribuições nos segmentos.
5. Retornar os segmentos; `glossBook` persiste o resultado com `pipeline.WriteGlossed`, usando a nova função
   no lugar da chamada direta a `pipeline.Gloss`.

Aplicar a sobreposição depois de `Gloss` e antes da persistência satisfaz a precedência exigida: os dois marcadores
não são verbos, o reconhecimento consulta exclusivamente tokens originais e o resultado final do marcador é `-`
para qualquer preenchimento anterior, inclusive vazio ou `-`. Não há dependência de outra transformação.

O tamanho e a ordem dos dois vetores já são garantidos por `pipeline.Gloss`, que aloca exatamente `len(tokens)`.
Não expor uma API pública que aceite vetores de tokens e segmentos independentes e potencialmente desalinhados.
Testes podem comparar o resultado desta função com o `pipeline.Gloss` anterior usando as mesmas entradas.

Não alterar `bible.Segment`, cabeçalhos TSV, `pipeline.Gloss`, `Assemble`, os formatos ou a geração do site.
A montagem comum já reconhece `pipeline.Omit` e mantém a contagem de cobertura e as pausas.

### 2.4. Documentação

Atualizar a seção “Montagem do texto” de `tables/README.md` para declarar as duas exceções e sua precedência
sobre preenchimentos, inclusive arbitrários. Explicar que lacuna e omissão são diferentes e que somente o marcador
reconhecido é omitido. Preservar a indicação de ausência de concordância geral, contrações e resolução de sufixos
pessoais. Não modificar glossários, tabelas verbais nem valores linguísticos em outras tabelas.

## 3. Invariantes

- Mesma quantidade, ordem e identidade de segmentos que `pipeline.Gloss` produziria sem a nova sobreposição.
- `Ref`, `Lemma`, `Morph`, `Text` e `Pause` de cada segmento são idênticos ao resultado anterior; somente
  `Translation` pode mudar. Comparar `Text` com o resultado de `Gloss`, não diretamente com o token: a normalização
  existente de nomes próprios já pode mudar esse campo antes desta etapa.
- Todos os campos dos tokens, inclusive `Lang`, `WordID` e transliterações, permanecem inalterados. O idioma
  continua disponível no TSV de tokens; não se acrescenta uma coluna ao TSV de segmentos.
- Idioma deve ser explicitamente `H`. Não usar `Token.Language()` para a elegibilidade: esse método assume hebraico
  quando o idioma está vazio ou é desconhecido.
- Tradução não elegível, omissão explícita e lacuna não elegível seguem exatamente o comportamento anterior.
- `-` é a única realização das duas classes reconhecidas; nunca substituir por string vazia, remover registro,
  alterar hospedeiro ou modificar sufixos pessoais.
- C1-OBJ e C1-PAR são disjuntas. Reconhecimento repetido sobre a mesma fonte é determinístico; repetir a atribuição
  de `-` não muda mais nada. Gerar novamente com as mesmas entradas produz os mesmos intermediários.
- As pausas permanecem nos segmentos, inclusive nos omitidos. A pontuação continua sendo responsabilidade do
  montador existente; este ciclo não redefine pontuação de palavras ou versículos sem material emitido.

## 4. Testes exigidos

### Análise da fonte — `hebrew/markers_test.go`

Usar casos tabelados sintéticos, sem frases completas de versículos.

| Grupo | Positivos | Negativos e abstenções |
|---|---|---|
| C1-OBJ | `H/853/To`; outro livro; posição inicial ou após outros tokens | `854/To`, `854/R`, `853/R`, outro lema, código `To` com sufixo extra, idioma `A`, `G`, vazio, desconhecido ou `h` |
| C1-PAR | `H/1886j/Sh` após `Vqv2ms`, `Vhv2ms`, outro tronco conhecido e combinações válidas de gênero/número; verbo como segmento 2 após prefixo | `1886c/Sd`, lema divergente, morfologia diferente, idioma incompatível de qualquer dos dois tokens, ausência de antecessor |
| Hospedeiro | Imperativo completo em posição imediatamente anterior; todos os troncos conhecidos com as quatro terminações autorizadas | Nome, preposição, jussivo, perfeito, código com `v` fora da posição, código curto/longo, tronco desconhecido, pessoa/gênero/número inválidos, explicitamente `2cs` e `2cp` |
| Fronteiras | Mesmo livro/capítulo/versículo/palavra e índices consecutivos | Mudança isolada de cada fronteira; índices repetidos, invertidos ou com lacuna; referências vazias, incompletas, com parte extra, zero, número negativo, não numérico ou fora do intervalo de conversão |

O teste de um prefixo deve demonstrar que ele não impede a relação verbo–Sh; um segmento interposto entre verbo
e Sh deve impedir o reconhecimento. Não chamar o conjugador português nesses testes.

### Política portuguesa — `portuguese/markers_test.go`

Verificar realização nula das duas funções reconhecidas e abstenção para `NoMarker` e um valor desconhecido.
Esses testes fixam a fronteira de responsabilidade da política, independentemente da grafia da tradução.

### Integração — `translate/gloss_test.go`

- Para cada regra, testar marcador preenchido com texto arbitrário, `com`, `para`, vazio e `-`: resultado `-`.
- Comparar contra `pipeline.Gloss` na mesma entrada: igualdade completa dos segmentos não elegíveis e igualdade
  de todos os metadados dos elegíveis, além de contagem e ordem. Confirmar também que a entrada não foi mutada.
- Incluir hospedeiro com forma verbal explícita, verbo conjugado regularmente, nome próprio, locução contendo
  `com`/`para`, sufixo pessoal e lacuna lexical. Nenhum desses vizinhos muda por causa da nova etapa.
- Usar outro livro e outro verbo como caso de generalidade; não codificar referências de Rute na implementação.
- Confirmar comportamento idempotente com realização já omitida e determinismo em chamadas repetidas.
- Passar o resultado a `pipeline.Assemble` usando o transliterador habitual: marcador elegível vazio não aparece
  transliterado; sufixo pessoal ou outra lacuna continuam representados pelo comportamento anterior; não surgem
  espaços duplicados nem palavras vazias.
- Incluir marcador omitido portador de `Pause`, com material emitido na palavra/versículo, e verificar que a pausa
  continua produzindo a pontuação vigente. Incluir caso de capitalização inicial após omissão.
- Verificar `Text` e `Debug` e os formatadores compartilhados. A geração completa cobre a integração com o site;
  não acrescentar um novo caminho de realização por formato.

Testes devem ser independentes de `gen/` e de downloads; usar entradas sintéticas curtas e as facilidades existentes
para tabelas/conjugador quando necessário. A validação de corpus abaixo é uma etapa distinta, não um teste unitário
que dependa de arquivos gerados locais.

#### Esclarecimento: pausa sem material emitido

**Decisão linguística confirmada:** esta seção incorpora as seções 7 e 8 da
[especificação](../specifications/cycle_1.md) e o esclarecimento “pausa sem texto precedente” do
[parecer do LINGUISTA_ESPECIFICADOR](../reviews/LINGUISTA_ESPECIFICADOR/cycle_1_2026-12-29_07-07.md).
Não há pendência de negociação sobre pontuação neste ciclo.

Preservar `Pause` significa manter seu valor no segmento intermediário, inclusive após serialização e leitura.
Não significa exigir que toda pausa produza um sinal visível independentemente do estado do montador.

O teste positivo de ponto e vírgula deve ter material já emitido quando a palavra com `Pause` é fechada e uma
palavra posterior no versículo, para não confundir a pausa com a substituição normal por ponto no fim do versículo.
Pode haver material emitido na própria palavra ou em palavra anterior do mesmo versículo.

Acrescentar um controle de limite: primeira palavra do versículo composta somente por marcador omitido com
`Pause == true`, seguida por outra palavra. O intermediário mantém `Pause == true`, mas a saída não ganha ponto
e vírgula inicial nem transfere a pausa para a palavra seguinte. Esse é o comportamento vigente de
`pipeline.Assemble`: só acrescenta `;` se `len(words) > 0` ao fechar aquela palavra (`render.go:104–107`).
Também preservar a conversão vigente de pausa final em ponto, quando aplicável (`render.go:113–116`).

Não alterar `Assemble` para satisfazer uma expectativa mais ampla. A decisão confirmada exige precisamente
preservação do metadado e manutenção dessa política, sem sinal isolado nem transferência para texto futuro.

## 5. Baseline: exatamente 35 mudanças

Antes de implementar, preservar uma cópia de leitura dos intermediários, entradas e saídas usados como baseline
em diretório temporário aprovado, fora de `gen/`. Registrar commit e hashes dos arquivos de fonte, glossários e
tabelas verbais. Confirmar que os dados correspondem às contagens abaixo; qualquer divergência suspende a
interpretação dos números até ser explicada ao coordenador. Não sobrescrever a baseline com o build novo.

As referências abaixo são exclusivamente o manifesto de validação, nunca uma lista de execução da regra.

### C1-OBJ: 32 campos `Translation`, de `com` para `-`

```text
RUT.1.6.14.1
RUT.2.9.9.1
RUT.2.15.5.1
RUT.2.17.6.1
RUT.2.18.6.1
RUT.2.18.12.1
RUT.2.19.14.1
RUT.2.21.16.1
RUT.3.2.12.1
RUT.3.4.4.1
RUT.3.4.17.1
RUT.3.14.11.1
RUT.3.16.10.1
RUT.4.6.10.1
RUT.4.6.15.1
RUT.4.9.11.1
RUT.4.9.15.2
RUT.4.10.2.1
RUT.4.11.10.1
RUT.4.11.20.1
RUT.4.13.3.1
RUT.4.15.6.1
RUT.4.16.3.1
RUT.4.18.6.1
RUT.4.19.3.1
RUT.4.19.7.1
RUT.4.20.3.1
RUT.4.20.7.1
RUT.4.21.3.1
RUT.4.21.7.1
RUT.4.22.3.1
RUT.4.22.7.1
```

### C1-PAR: três campos `Translation`, de `para` para `-`

```text
RUT.4.1.13.2
RUT.4.1.14.2
RUT.4.4.18.2
```

### Comparação obrigatória

Comparar os TSVs antes/depois por posição e referência, verificando primeiro cabeçalho, quantidade e ordem.
Exigir igualdade dos 2.041 registros em todos os campos exceto exatamente os 35 campos `translation` enumerados.
Os 2.006 segmentos restantes são integralmente iguais. Exigir igualdade de todo o TSV de tokens.

Confirmar explicitamente a preservação dos sete `854/R`, do `854/To` em `RUT.4.5.8.3`, dos dois `1886c/Sd` e
da preposição לְ após a palavra com Sh em 4:4. Os hashes de glossários e tabelas verbais devem permanecer iguais.
Cobertura total, traduzida e percentual de Rute permanecem iguais, pois os 35 campos já estavam preenchidos.

No relatório de validação, listar por referência: regra, lema, morfologia, idioma, realização anterior e posterior;
para C1-PAR, incluir referência e morfologia do hospedeiro. Esse relatório fornece rastreabilidade sem nova coluna
persistida. Verificar que o conjunto observado é exatamente o manifesto, não apenas que a contagem é 35.

Comparar versículos montados: os sem marcador elegível devem ser idênticos; toda diferença nos demais precisa
decorrer das omissões e dos efeitos normais da montagem. Conferir as âncoras 1:6, 2:9, 3:14, 4:1, 4:4 e os nove
marcadores da genealogia de 4:18–22, preservando nomes e verbos. Para o site, distinguir texto bíblico de metadados
de versão produzidos por `gitinfo`, que podem mudar com o commit da fase.

## 6. Execução e revisão posteriores

Comandos previstos, a partir da raiz:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
go run ./tools/biblia build
```

Aplicar `gofmt` aos arquivos Go alterados antes dos testes. Registrar comandos, resultados, hashes e diferenças
no relatório da fase. O build é a única forma de atualizar `gen/`; não editar seus arquivos diretamente.

A revisão arquitetural verificará separação fonte/português, predicados exatos, limites de referência, precedência,
metadados, ausência de mutações laterais e correspondência das 35 alterações. A revisão linguística avaliará o
ganho local; a retirada de companhia ou direção indevidas não aprova a regência, léxico ou sintaxe completa dos
versículos. Qualquer necessidade de ampliar ou reduzir condições volta ao linguista antes da implementação.
