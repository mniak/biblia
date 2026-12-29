# Design — ciclo 3: C3-NOM

## 1. Decisão e viabilidade

Implementar somente a [especificação C3-NOM](../specifications/cycle_3.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_3_2026-12-29_07-35.md).
O domínio e a precedência estão fechados. **Design liberado para implementação, sem bloqueadores.**
As contagens de 56 pares elegíveis, 28 mudanças e 21 versículos são critérios a verificar, não resultado já obtido.

Escolha mínima: analisar as palavras originais em `hebrew`, realizar apenas o sufixo em `portuguese` e compor em
`translate` antes da persistência. Não alterar `pipeline`, `Conjugator`, tabelas, formatos ou montador.
Não criar motor genérico de regras nem restaurar `Agree`.

## 2. Análise da fonte: palavra inteira

Adicionar `tools/biblia/hebrew/nominal.go`, reutilizando `SourceSegment` e o parser privado de referências.
Contrato proposto:

```go
type Referent uint8

const (
    UnknownReferent Referent = iota
    MasculineSingular
    FeminineSingular
    MasculinePlural
    FemininePlural
)

type NominalSuffix struct {
    Index int
    Referent Referent
}

func NominalSuffixes(segments []SourceSegment) []NominalSuffix
```

`Index` identifica o sufixo no vetor original; o hospedeiro é sempre `Index-1`. A enumeração expressa traços do
referente na análise fonte, não gênero do nome português nem identidade de personagem. Somente casos completamente
reconhecidos entram no resultado, em ordem crescente de índice. Não produzir textos portugueses nessa etapa.

### Agrupamento e detecção de reaparecimento

Uma verificação somente do par ou uma emissão imediata no primeiro bloco não atende à especificação: um bloco
posterior da mesma palavra deve invalidar também o candidato anterior. Fazer duas passagens locais:

1. Percorrer a sequência original e identificar os blocos contíguos pela chave textual das primeiras quatro
   partes da referência. Contar quantos blocos pertencem a cada chave; guardar os limites dos blocos ou percorrer
   novamente com o mesmo agrupamento. Uma palavra com mais de um bloco fica inelegível em todos eles.
2. Validar e reconhecer apenas blocos cuja chave ocorre uma vez, aplicando as condições abaixo.

Separar extração de chave e validade da referência: um registro com as mesmas quatro primeiras partes e quinto
componente inválido ou partes extras deve integrar o bloco e invalidá-lo, não ser descartado para fabricar uma
palavra válida. Referência com menos de quatro partes não fornece chave de palavra, funciona como barreira e
jamais participa de candidato; se interromper uma chave que reaparece, a contagem detecta os dois blocos.
Não normalizar componentes ou unir chaves numericamente equivalentes: a comparação de palavra é textual.

Esse agrupamento é privado desta análise; não precisa introduzir representação pública de palavras nem mudar
os tokens. Custo linear no número de segmentos, com mapa de contagem de blocos por chave. Não ordenar a entrada
ou pesquisar substantivos fora do bloco.

### Validade da palavra

Para cada bloco candidato:

- Todos os registros têm referência de exatamente cinco partes, livro não vazio e sem qualquer caractere
  `unicode.IsSpace`, e quatro componentes numéricos positivos de dígitos ASCII com conversão sem erro.
- Reutilizar `segmentReference` para a validação numérica; acrescentar a restrição de espaços no livro somente
  na análise C3. Não endurecer o parser compartilhado e mudar implicitamente contratos C1/C2.
- As quatro primeiras partes coincidem exatamente; índices numéricos são `1, 2, …, tamanho`, na ordem do vetor.
  Zeros à esquerda nos índices não exigem normalização da string e são admitidos se os valores obedecem à sequência.
- Todos os registros têm `Lang == "H"`, sem fallback de idioma. Não usar `WordID`.
- Tamanho de dois a quatro registros: nome penúltimo, sufixo último, com zero a dois prefixos.
- Prefixos admitidos exatamente: nenhum; somente `C`; somente `R`; ou `C` seguido de `R`. `Rd`, `Td`, outro
  prefixo, ordem invertida, repetição ou segmento adicional invalidam o bloco. Não consultar traduções ou omissões
  para decidir isso. Não exigir identidade lexical adicional dos prefixos.

Nome: cinco bytes ASCII, `Nc` + um de `m/f/b` + um de `s/p/d` + `c`. As nove combinações são admitidas,
sem lista de lemas de nomes. Rejeitar todo outro código, incluindo nome próprio, gentílico, numeral, adjetivo,
verbo, infinitivo, particípio ou estado não construto.

Sufixo: correspondência exata entre código e lema:

| Código | Lemas | Referente |
|---|---|---|
| `Sp3ms` | `2050c`, `1930a` | `MasculineSingular` |
| `Sp3fs` | `1886d` | `FeminineSingular` |
| `Sp3mp` | `3963a` | `MasculinePlural` |
| `Sp3fp` | `4993c`, `2004` | `FemininePlural` |

Esses testes exatos também asseguram comprimento e ASCII. Sem tolerância de caixa, espaços, lema vazio ou
combinação divergente. Os traços do hospedeiro não determinam o retorno pronominal.

Pausas e maqaf não são condições: a projeção `SourceSegment` nem precisa receber esses campos. Eles permanecem
nos tokens e segmentos, intactos. Não copiar o bloqueio de pausa da negação C2 para esta relação intrapalavra.

## 3. Realização portuguesa

Adicionar `tools/biblia/portuguese/nominal.go`:

```go
func NominalPossessive(referent hebrew.Referent, host, suffix string) string
```

A função retorna o valor original de `suffix` quando houver qualquer abstenção. Não precisa de erro, tabela nova
ou objeto de transformação. Não interpreta referência ou morfologia hebraica; recebe traços já reconhecidos.

Guarda do hospedeiro: string não vazia e UTF-8 válida; primeiro rune deve satisfazer `unicode.IsLetter`; os demais
devem satisfazer `unicode.IsLetter` ou `unicode.IsMark`. Validar sem trim, normalização Unicode, conversão de caixa,
singularização ou análise de terminação. Isso aceita palavra arbitrária, maiúsculas, Unicode composto e decomposto
segundo a regra; rejeita marca inicial, espaços Unicode, hífen, dígitos, pontuação, controles, vazio e `-`.
O hospedeiro nunca é retornado modificado ou substituído.

Após a guarda, aplicar somente a matriz exata:

| Referente | Entradas | Saída |
|---|---|---|
| Masculino singular | `ele`, `dele` | `dele` |
| Feminino singular | `ela`, `dela` | `dela` |
| Masculino plural | `eles`, `deles` | `deles` |
| Feminino plural | `elas`, `eles`, `delas` | `delas` |

Referente desconhecido ou qualquer outra entrada retorna `suffix` intacto. Vazio e `-` nunca são preenchidos;
formas incompatíveis, como `dele` sob feminino singular, não são corrigidas. As quatro saídas são pontos fixos
nas respectivas linhas, garantindo idempotência. Não detectar posse procurando `de` nem alterar locuções.

A matriz fica em função portuguesa, como autorizado expressamente pela especificação. Não modificar
`words/pronouns.tsv`, `Tables`, reflexivos ou conjugação. A autorização feminina plural não se estende a `eles`
fora da função nominal reconhecida.

## 4. Composição e independência de C1/C2

Em `translate.glossTokens`, conservar seleção contextual C2 e laço de omissões C1 existentes. Depois dessas
etapas e antes do retorno, projetar os tokens originais para `[]hebrew.SourceSegment` usando o helper atual.
Chamar `hebrew.NominalSuffixes` com o vetor inteiro, sem filtragem de omitidos ou lacunas.

Para assegurar que todas as guardas portuguesas consultem o estado anterior à C3, separar cálculo e aplicação:

1. Para cada candidato, calcular `NominalPossessive(candidate.Referent, glossed[index-1].Translation,
   glossed[index].Translation)` e guardar o resultado numa pequena lista privada de índice/tradução.
2. Somente após calcular todos os resultados, atribuir as traduções aos respectivos índices.

Pode-se não armazenar entradas cujo resultado já é igual. Não expor esse armazenamento como framework/API.
Essa etapa só escreve `Translation` dos sufixos. Não mexe nos nomes, prefixos, metadados ou cardinalidade;
não permite que uma transformação C3 alimente outra guarda. A fonte usada é sempre a sequência original.

C1 não torna elegível uma palavra com segmento interposto omitido, pois a análise vê todos os registros. C2 já
conjugou os verbos independentemente; o domínio C3 exclui todo verbo. Não chamar conjugador para realizar sufixos.
Nem `pipeline.GlossWithConjugator` nem `Assemble` precisam de mudança.

## 5. Testes exigidos

### Hebraico: `hebrew/nominal_test.go`

- Produto dos nove códigos nominais, seis pares lema/código e quatro sequências de prefixos. Usar outros livros,
  lemas de nomes e `WordID` irrelevante na integração; cobrir nominal `3963a/Sp3mp` e `2004/Sp3fp` sintéticos.
- Alterar isoladamente idioma de cada registro, classe, estado, gênero/número, código curto/longo/não ASCII,
  lema vazio/desconhecido/incompatível e caixa. Excluir primeira/segunda pessoa, gênero comum/dual do sufixo,
  próprios/gentílicos, numerais, verbos finitos, infinitivos e particípios.
- Índice inicial diferente de 1, duplicação, inversão, lacuna, sufixo não final, registro extra e prefixos
  `Td/Rd/R C/C C` ou outros. Contrastar `R Nc Sp` permitido com `R Sp` excluído.
- Referências inválidas em cada posição, espaços ASCII/Unicode no livro, zero/sinal/espaço em números, caracteres
  não ASCII, conversão excedida, fronteiras diferentes e diferença textual nas chaves. Testar mesmo prefixo
  de chave com índice inválido/parte extra, evitando que registro malformado seja ignorado.
- Palavra elegível repetida em blocos separados deve invalidar ambos, inclusive o primeiro bloco que parecia
  válido. Testar repetição após outra palavra e após referência sem chave; outras palavras válidas continuam
  elegíveis. Candidato só aparece uma vez e em ordem original.

### Português: `portuguese/nominal_test.go`

- Matriz inteira, saídas já prontas e referente zero/desconhecido; comparar entradas arbitrárias, vazias,
  omitidas, possessivos incompatíveis, caixa e espaços sem alteração.
- Hospedeiro arbitrário de palavra única aceito; `Deus`, formas acentuadas compostas/decompostas e marcas depois
  da primeira letra. Rejeitar marca inicial, UTF-8 inválido, locução, posse incorporada, dígito, hífen, pontuação,
  controles e espaços Unicode. Não normalizar a grafia do nome.
- `mulher dele`, `filho dela`, `voz delas`, hospedeiro dual e gênero `b`: a realização depende do referente,
  não do gênero/número ou terminação do nome. Repetir a função sobre a saída e verificar idempotência.

### Composição: `translate/nominal_test.go`

- Exercitar o fluxo real com palavras simples e prefixadas, `R Nc Sp` versus preposição isolada, numeral, verbo,
  infinitivo e particípio. Sufixo não final ou segmento omitido interposto pelo glossário/C1 impede C3.
- Matriz de tradução efetiva dos dois componentes: hospedeiro ausente/vazio/`-`/locução/palavra arbitrária;
  sufixo ausente/vazio/`-`/personalizado/pronto/incompatível. Prefixos nunca têm tradução reescrita ou usada
  como guarda; testar prefixo vazio e omitido sem descartá-lo da sequência.
- Comparar vetores com uma baseline da composição C1/C2, não com `pipeline.Gloss` puro quando houver C1/C2.
  O controle pode ser composto explicitamente nos testes ou uma expectativa sintética integral; não adicionar
  flag de produção para desativar C3. Só traduções dos sufixos esperados diferem.
- Comparar integralmente tokens e glossários de entrada, contagem, ordem, `Ref/Lemma/Morph/Text/Pause` e formas
  verbais. Testar interação no mesmo vetor com C1 e C2, reflexivo e casos explícitos protegidos.
- Pausa em prefixo/nome/sufixo, maqaf presente/ausente, round-trip TSV e formatos compartilhados. Política de
  pontuação e cobertura permanecem; não duplicar pontuação ao mudar o sufixo.
- Repetir geração com as mesmas entradas; formas já contextualizadas continuam estáveis. Validar que decisões
  portuguesas são calculadas antes de qualquer atribuição C3. Manter integralmente as suítes C1/C2.

Testes novos usam dados sintéticos curtos, sem depender de `gen/`, downloads ou copiar versículos completos.

## 6. Manifesto e validação posterior

Preservar a baseline C2 publicada, base `b00a084`, e os hashes identificados no parecer bilíngue C3 antes de
regenerar. Não voltar às baselines anteriores a C1/C2. Comparar fontes, tokens, glosas, saídas e dados de tabelas.

### 26 mudanças `ela → dela`

```text
RUT.1.3.8.2   RUT.1.5.9.2   RUT.1.5.10.4  RUT.1.6.3.3
RUT.1.7.8.2   RUT.1.8.4.2   RUT.1.8.9.2   RUT.1.9.8.2
RUT.1.14.7.3  RUT.1.15.6.2  RUT.1.15.8.2  RUT.1.22.5.2
RUT.2.1.4.3   RUT.2.3.8.2   RUT.2.10.3.2  RUT.2.18.5.2
RUT.2.18.15.3 RUT.2.19.3.2  RUT.2.19.13.3 RUT.2.20.3.3
RUT.2.22.5.2  RUT.2.23.13.2 RUT.3.1.4.2   RUT.3.6.7.2
RUT.3.16.3.2  RUT.4.16.6.3
```

### Duas mudanças `eles → delas`

```text
RUT.1.9.12.2  RUT.1.14.2.2
```

Essas referências são exclusivamente critérios de validação. Exigir o conjunto exato de 56 palavras reconhecidas,
com 28 `dele` nominais intactos e exatamente 28 campos `translation` modificados conforme o manifesto acima.
Nos 2.041 registros, os 2.013 demais são integralmente iguais, e os outros campos dos 28 afetados também.
Tokens e dados linguísticos em disco permanecem iguais; cobertura 1.883/2.041, inalterada.

Debug: exatamente 21 versículos modificados e 64 idênticos. Conjunto esperado:
`1:3,5,6,7,8,9,14,15,22; 2:1,3,10,18,19,20,22,23; 3:1,6,16; 4:16`.
Cada diferença precisa corresponder ao sufixo autorizado, preservando pontuação, nomes e demais palavras.
Conferir texto simples, USFM e site compartilhado, separando metadados de versão do conteúdo bíblico.

Registrar por candidato: referência do sufixo/hospedeiro, bloco e prefixos, código/lema, traduções anteriores e
posteriores, aplicação ou estabilidade da política. Não persistir essas informações como novas colunas do TSV.
Conferir os 49 Sp3 não nominais (37 preposicionais, cinco infinitivos, quatro verbos finitos e três numerais),
todos protegidos; as 35 omissões C1 e respectivos controles; três ganhos C2, quatro explícitos e cinco afirmativos.

A releitura linguística deve verificar a dependência nominal sem converter preposição, objeto verbal ou sujeito
de infinitivo em posse. `com ela`, `para ela`, `rapariga dele` e a genealogia permanecem. Não declarar resolvidos
concordância, identificação de antecedentes, léxico, relativas ou construções inteiras.

## 7. Arquivos e execução futura

Arquivos de produção previstos: `hebrew/nominal.go`, `portuguese/nominal.go` e integração em
`translate/gloss.go`; arquivos de teste dos respectivos pacotes. Atualizar `tables/README.md` e
`docs/implementation.md` para declarar a nova exceção estreita, preservação de lacunas/omissões e ausência de
concordância geral. Não modificar colunas ou valores de tabelas, YAMLs ou glossários.

Após implementação, aplicar `gofmt`, executar testes pertinentes e a suíte completa:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na validação coordenada, regenerar por `go run ./tools/biblia build` e comparar com baseline preservada; nunca
editar `gen/` diretamente. Nesta fase de design não foram executados código, testes, build, commit ou push.
