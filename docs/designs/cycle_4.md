# Design — ciclo 4: C4-PREP

## 1. Decisão e viabilidade

Implementar somente [C4-PREP](../specifications/cycle_4.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_4_2026-12-29_07-47.md).
**Design liberado para implementação, sem bloqueadores ou pendências linguísticas.**

O recorte permite alterar somente o sufixo, sem contração: palavra fonte de dois segmentos `R + Sp3`, domínio
lexical fechado e preposição portuguesa exatamente `para/com` segundo seu lema. A implementação reutiliza
validação privada de palavra inteira C3 e calcula C3/C4 sobre a mesma glosa antes de aplicar qualquer uma.
Não mudar pipeline, conjugador, persistência, tabelas ou montador; não restaurar `Agree`.

## 2. Reuso privado de palavra inteira sem regressão C3

Extrair de `hebrew/nominal.go` para `hebrew/word.go` somente infraestrutura privada:

```go
type wordBlock struct {
    start, end int
}

func uniqueWordBlocks(segments []SourceSegment) []wordBlock
func validHebrewWord(word []SourceSegment) bool
```

`uniqueWordBlocks` mantém o algoritmo de duas passagens existente: agrupa blocos contíguos pelas quatro primeiras
partes textuais, conta todos os reaparecimentos e retorna somente blocos de chave única, em ordem original.
Não filtrar referências inválidas antes de agrupar. Registro com chave extraível e índice ausente/inválido ou
partes extras integra o bloco; registro sem quatro partes é barreira. Chave reaparecida invalida todos os blocos,
inclusive o primeiro. Não ordenar tokens nem normalizar chaves.

`validHebrewWord` retorna falso para vazio e valida todos os registros: referência de cinco partes pelo parser
existente, livro não vazio e sem `unicode.IsSpace`, números ASCII positivos convertíveis, idioma `H`, índices
numéricos `1..len(word)` e mesma chave textual. A comparação explícita de chave torna o contrato do helper
independente da origem do slice. Isso não muda os candidatos C3, cujos blocos já têm a mesma chave.

Manter intacto `segmentReference`: não endurecer contratos C1/C2. Manter domínio, prefixos, limite de tamanho,
API e resultado de `NominalSuffixes`. Seu corpo passa a percorrer `uniqueWordBlocks`; `nominalWord` mantém as
condições nominais e delega apenas a validação estrutural comum. Não generalizar prefixos ou reconhecimento
de hospedeiro em interfaces, callbacks ou motor de regras.

O reconhecimento de pares de lema/código do sufixo C3 permanece próprio: C4 exclui dois alomorfes que C3 aceita.
Compartilhar `Referent` é suficiente; não reutilizar indiscriminadamente a lista nominal como autorização C4.
Duas chamadas lineares ao agrupador, uma por reconhecedor, são aceitáveis neste incremento; não criar cache
ou contexto global para evitar essa passagem.

## 3. Reconhecimento preposicional em `hebrew`

Adicionar `hebrew/prepositional.go`:

```go
type PrepositionalSuffix struct {
    Index int
    Referent Referent
}

func PrepositionalSuffixes(segments []SourceSegment) []PrepositionalSuffix
```

`Index` aponta para o sufixo original; o hospedeiro é `Index-1`. Retornar somente candidatos completos em ordem
original. Nenhum texto português pertence ao reconhecedor.

Para cada bloco único, exigir `len(word) == 2` e `validHebrewWord(word)`. O primeiro segmento tem `Morph == "R"`
e lema exatamente `3807a`, `413`, `5973` ou `854`. O segundo é o sufixo final, com correspondência exata:

| Lema | Código | Referente |
|---|---|---|
| `2050c` | `Sp3ms` | `MasculineSingular` |
| `1886d` | `Sp3fs` | `FeminineSingular` |
| `3963a` | `Sp3mp` | `MasculinePlural` |
| `2004` | `Sp3fp` | `FemininePlural` |

Rejeitar explicitamente `1930a/Sp3ms` e `4993c/Sp3fp` neste reconhecedor. Não alterar sua autorização nominal.
Comparações exatas asseguram códigos de cinco bytes ASCII, caixa e ausência de extensões. Nenhum prefixo é
admitido, nem `C`. `C R Sp`, `R Nc Sp`, `R V Sp`, `Rd`, `To`, verbos/infinitivos/particípios/numerais e pessoas
fora do domínio causam abstenção. Não pesquisar outro hospedeiro nem saltar segmentos vazios ou omitidos.

Pausas e maqaf não entram no predicado; metadados continuam nos segmentos. `WordID` não participa. A função
reconhece a ligação fonte; não determina destinatário, companhia, conjugalidade ou identidade do referente.

## 4. Realização restrita em `portuguese`

Adicionar `portuguese/prepositional.go`:

```go
func PrepositionalPronoun(referent hebrew.Referent, lemma, preposition, suffix string) string
```

O lema do hospedeiro participa da guarda portuguesa, por decisão expressa da especificação. A função não
analisa referências nem repete o reconhecimento estrutural. Primeiro exigir combinação exata:

| Lema | Tradução efetiva |
|---|---|
| `3807a`, `413` | `para` |
| `5973`, `854` | `com` |

Qualquer outra combinação retorna `suffix` intacto, incluindo linhas cruzadas, caixa/espaços, vazio, `-`,
`de/em/a/sobre/depois`, locuções e texto já pronominalizado. Não usar a guarda Unicode nominal: ser uma palavra
não comprova que a preposição pertença ao domínio escolhido.

Se a guarda passar, aplicar somente:

| Referente | Entradas exatas | Saída |
|---|---|---|
| Masculino singular | `ele`, `dele` | `ele` |
| Feminino singular | `ela`, `dela` | `ela` |
| Masculino plural | `eles`, `deles` | `eles` |
| Feminino plural | `elas`, `eles`, `delas` | `elas` |

Referente desconhecido ou entrada fora da linha retorna `suffix` sem alteração. Em particular, `deles` não é
aceito na linha feminina plural. Não remover prefixos `de`, não montar a saída por manipulação da string e não
chamar `NominalPossessive` ao contrário. As formas prontas são pontos fixos; vazios e omissões permanecem.
As quatro formas e ambas as matrizes ficam nessa função, como autorizado; não criar ou preencher tabelas.

## 5. Composição C3/C4 sobre a mesma visão

Em `translate.glossTokens`, manter C2 e C1 como estão e projetar todos os tokens para `source`, como já feito
por C3. A glosa nesse ponto é a visão anterior às duas realizações de sufixo.

Renomear o tipo/lista privados `nominalTranslation/nominalTranslations` para nomes que descrevam mudanças de
sufixo, por exemplo `suffixTranslation/suffixTranslations`. Não exportar essa lista nem transformá-la em API.

1. Calcular todos os candidatos e resultados C3 a partir de `glossed`, acumulando apenas diferenças.
2. Antes de aplicar qualquer diferença, calcular os candidatos C4 sobre o mesmo `source` e os resultados usando
   `candidate.Referent`, `source[i-1].Lemma`, `glossed[i-1].Translation` e `glossed[i].Translation`.
3. Acrescentar apenas diferenças à mesma lista e aplicar as atribuições somente depois dos dois cálculos.

Os reconhecedores são estruturalmente disjuntos: hospedeiro C3 é `Nc…c`, hospedeiro C4 é `R`; C4 ainda exige
palavra de dois segmentos. Um índice não pode receber os dois candidatos. Demonstrar essa propriedade nos testes,
sem política silenciosa de “última regra vence” ou mecanismo de resolução de conflitos. Não inferir função pela
tradução pronta `dela/dele`, nem consumir tokens para fabricar adjacência.

Só `Translation` do sufixo autorizado muda; hospedeiros, nomes, prefixos, verbos e todos os metadados permanecem.
Não adicionar flags de produção para desabilitar C3/C4; usar controles sintéticos nas verificações.

## 6. Testes exigidos

### Reuso estrutural e fonte

- Executar toda a suíte C3 sem alterar expectativas. Manter nove códigos nominais, seis pares de sufixo,
  quatro sequências de prefixos e testes de referências/blocos exatamente protegidos após extração dos helpers.
- Em `hebrew/prepositional_test.go`, cobrir produto dos quatro lemas preposicionais com quatro pares de sufixo,
  sob outros livros/contextos. Verificar índice, ordem, ausência de duplicação e preservação da entrada.
- Negativos independentes: idioma em ambas as posições; `R/Rd/To`, lemas desconhecidos/vazios/caixa diferente;
  código ou lema do sufixo divergente, primeiro/segundo pessoa, gênero comum, dual, truncamento e extensão.
  Testar `1930a/4993c` rejeitados por C4 e aceitos nos respectivos casos C3.
- Palavra inteira: índices 1/2, repetidos, invertidos, com lacunas; referências inválidas em cada posição,
  livro com espaços Unicode, números não ASCII/sinais/zero/estouro, chaves diferentes ou textualmente distintas.
  Palavra com índice malformado ou parte extra deve invalidar bloco, não deixar um par restante elegível.
- Repetição de chave após outra palavra ou barreira sem chave invalida todos os seus blocos. Outras palavras
  válidas continuam aceitas. Cobrir malformado com mesma chave antes e depois do par e retorno em ordem original.
- Rejeitar todos os prefixos, `C R Sp`, `R Nc Sp`, `R V Sp`, segmento interposto, sufixo não final e palavra
  maior que dois segmentos. Não usar traduções/omissões para ignorar registros.
- Teste conjunto de reconhecedores: intercalar pares e nomes, incluindo nome prefixado, e exigir interseção
  vazia entre os índices C3 e C4. `R Nc Sp` continua nominal; `R Sp` não é nominal.

### Português

Em `portuguese/prepositional_test.go`, testar ambas as matrizes integralmente e seus cruzamentos: lemas das duas
linhas com `para/com` e com valores inelegíveis, inclusive vazio, omissão, caixa/espaços, locuções, `em/de/junto de/
depois`, forma já fundida, texto arbitrário. Para cada referente, verificar formas aceitas/prontas/incompatíveis,
nome próprio, valores com caixa/espaços, `com ele`, `de ele`, `seu/sua`, lacuna e omissão. Referentes zero e
desconhecidos não mudam nada. Reaplicar à saída e exigir idempotência; não testar contração como sucesso.

### Composição e regressões

Em `translate/prepositional_test.go`:

- Confirmar guarda de tradução efetiva, inclusive entrada ausente, e que nenhuma preposição é alterada, inserida
  ou contraída. Preservar tokens e glossários e comparar vetores integrais, mudando apenas os sufixos previstos.
- Contrastar no mesmo vetor nome prefixado + sufixo, preposição + sufixo, objeto verbal, infinitivo/particípio,
  numeral e primeira/segunda pessoa. Incluir nome feminino com referente masculino e nome masculino com feminino.
- Intercalar C1, C2, C3 e C4: omissão interposta não cria candidato; jussivo regular mantém ganho C2; forma
  explícita continua literal; formas nominais não viram pessoais e formas pessoais não viram possessivas.
- Comparar a baseline incluindo C1/C2/C3 explicitamente nos testes que contêm esses casos. Não usar a glosa
  genérica pura como se já aplicasse todas as regras. Preservar testes anteriores e expectativas.
- Repetir geração e usar formas já adequadas; testar dados com blocos descontínuos na composição real.
- Pausa em preposição e em sufixo, maqaf presente/ausente, round-trip TSV, texto/debug/USFM, cobertura e pontuação
  vigentes. Comparar `Ref/Lemma/Morph/Text/Pause`, ordem e contagem, preservando normalização de nomes existente.
- A inspeção da implementação deve confirmar que o único laço de atribuição sucede os cálculos C3 e C4.

Os testes novos usam dados sintéticos, sem corpus em `gen/`, downloads ou versículos completos copiados.

## 7. Manifesto fechado e validação posterior

Baseline: C3 publicada, base `b314e98`, com hashes do parecer BILINGUE C4 e cópia preservada antes de regenerar.
Não voltar à baseline C2. Comparar fontes, tokens, glosas, saídas e arquivos de dados.

### Nove mudanças autorizadas

| Referência | Antes | Depois |
|---|---|---|
| `RUT.1.9.10.2` | `eles` | `elas` |
| `RUT.1.20.2.2` | `eles` | `elas` |
| `RUT.2.4.11.2` | `dele` | `ele` |
| `RUT.2.10.7.2` | `dele` | `ele` |
| `RUT.2.19.17.2` | `dele` | `ele` |
| `RUT.2.19.23.2` | `dele` | `ele` |
| `RUT.4.13.6.2` | `dele` | `ele` |
| `RUT.4.16.8.2` | `dele` | `ele` |
| `RUT.4.17.2.2` | `dele` | `ele` |

### 21 pares já adequados, intactos

```text
RUT.1.4.2.2   RUT.1.6.17.2
RUT.1.7.9.2   RUT.1.10.2.2  RUT.1.18.6.2  RUT.1.18.9.2
RUT.1.22.6.2  RUT.2.2.17.2  RUT.2.11.4.2  RUT.2.14.2.2
RUT.2.14.18.2 RUT.2.16.4.2  RUT.2.18.11.2 RUT.2.19.2.2
RUT.2.20.16.2 RUT.3.1.2.2   RUT.3.5.2.2   RUT.3.16.9.2
RUT.3.16.14.2 RUT.4.13.9.2  RUT.4.13.12.2
```

Os dois primeiros preservam `eles`, os outros 19 preservam `ela`. As referências são critérios de avaliação,
nunca chaves do código. Confirmar o conjunto exato de 30 pares sob as guardas completas: nove mudanças e 21
controles estáveis, distinguindo-os do inventário de 37 pares R + Sp3.

Dos 2.041 registros, exigir exatamente nove campos `translation` diferentes; 2.032 registros integralmente iguais
e todos os outros campos dos nove afetados intactos. Tokens e tabelas não mudam; cobertura 1.883/2.041.
Debug: somente oito versículos `1:9,20; 2:4,10,19; 4:13,16,17` alterados, 77 idênticos. Preposições, nomes,
verbos, espaços e pontuação devem permanecer. Conferir formatos compartilhados, separando metadados de versão
do site do conteúdo bíblico.

Registrar por candidato referência, código/lema dos dois componentes, traduções antes/depois e resultado estável
ou modificado. Não acrescentar coluna de proveniência ao TSV. Confirmar separadamente as exclusões:

- Sete pares em/sobre/depois: `RUT.1.14.10.2`, `RUT.2.16.11.2`, `RUT.3.15.7.2`, `RUT.3.15.9.2`,
  `RUT.1.19.14.2`, `RUT.3.15.14.2`, `RUT.2.9.6.2`.
- Todos os 56 nominais C3: 28 `dele`, 26 `dela`, dois `delas`; em especial preposição + nome + sufixo.
- Cinco Sp3 de infinitivos, quatro de verbos finitos, três de numerais; particípios e pronomes independentes.
- Primeira/segunda pessoa, inclusive os 27 pares R + Sp1 que já incluem os três 413/Sp1cs.
- 2:18 integralmente igual; C1 com 35 omissões, controles 854/Sd/preposição 4:4; C2 com três ganhos, quatro
  explícitos e cinco afirmativos preservados. A realização `com` de 854/R nunca muda.

Dos antigos 49 controles Sp3 não nominais de C3, nove são agora mudanças autorizadas e 40 permanecem iguais.
Não impor simultaneamente preservação de todos os 49. A releitura linguística dos oito versículos verifica forma
pessoal sem introduzir posse ou trocar função do hospedeiro; não aprova regência, sujeito, referente ou predicação
inteira de 4:13/16, nem as relativas de 2:19.

## 8. Arquivos e execução futura

Produção: extração privada `hebrew/word.go`, adaptação mecânica de `hebrew/nominal.go`, novo
`hebrew/prepositional.go`, `portuguese/prepositional.go` e composição em `translate/gloss.go`.
Testes dos três pacotes e preservação integral das suítes C1/C2/C3. Atualizar `tables/README.md` e
`docs/implementation.md` com a exceção C4, suas duas matrizes e a composição sem cascata.

Após implementação, aplicar `gofmt` e executar a partir da raiz:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na fase coordenada de validação, regenerar via `go run ./tools/biblia build` e comparar com a baseline preservada.
Não editar `gen/` diretamente. Este design não executou código, testes, build, commit ou push; a aprovação de
resultado depende das fases posteriores.
