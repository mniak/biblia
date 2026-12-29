# Design — ciclo 8: C8-OBLIQUE

## 1. Decisão e viabilidade

Implementar [C8-OBLIQUE](../specifications/cycle_8.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_8_2026-12-29_08-39.md).
**Design viável e liberado para implementação, sem bloqueadores.**

Escolha mínima: reconhecedor específico para 871a/996 e realização portuguesa própria com lema explícito,
reutilizando helpers de palavra e lote de alterações existentes. Não ampliar a função de para/mim, C4 ou comigo.
4480 permanece integralmente excluído. São quatro alterações previstas, com avaliação separada dos três em
e do único entre; o cumprimento do manifesto não equivale a aprovação das construções inteiras.

## 2. Reconhecimento fonte

Adicionar `tools/biblia/hebrew/oblique.go`:

```go
func ObliqueSuffixes(segments []SourceSegment) []int
```

Percorrer `uniqueWordBlocks(segments)`. Para cada bloco, exigir exatamente dois registros e
`validHebrewWord(word)`. Depois, exigir a conjunção exata:

- hospedeiro: lema `871a` ou `996`, morfologia `R`;
- sufixo: lema `2967a`, morfologia `Sp1cs`.

Retornar o índice original do sufixo, em ordem e sem duplicação. O hospedeiro é `i-1`. Comparações literais
asseguram domínio completo, caixa e código de cinco bytes ASCII; não normalizar identificadores.

Reutilizar helpers sem alteração: todos H, índices numéricos 1/2, referência de cinco partes, livro sem espaços,
números ASCII positivos convertíveis e chave textual comum. Chaves descontínuas invalidam todos os blocos;
malformados com chave extraível integram o bloco; sem chave são barreiras. Não filtrar registros, omissões
ou lacunas para formar um par. Não usar `WordID` ou fallback de idioma.

Nenhum prefixo ou terceiro segmento é permitido, inclusive C. Rejeitar R Nc Sp, R V Sp, sufixo não final,
5204a, plural, Sp1ms/Sp1fs e demais pessoas, Rd/To, 4480 e demais lemas. Não consultar verbo, personagem,
glosa inglesa, referência específica, pausa ou maqaf. Não classificar comparação ou valor adverso da preposição.

Manter APIs e comportamento de C1–C7, inclusive `Referent` e `FirstPersonPrepositionalSuffixes`, intactos.

## 3. Realização portuguesa e guardas cruzadas

Adicionar `tools/biblia/portuguese/oblique.go`:

```go
func ObliquePronoun(lemma, preposition, suffix string) string
```

Somente as seguintes combinações de hospedeiro habilitam a matriz pronominal:

| Lema | Tradução efetiva |
|---|---|
| `871a` | `em` |
| `996` | `entre` |

Usar uma condição explicitamente agrupada ou switch por lema. `871a/entre`, `996/em`, novos lemas com para/com/de
e lemas antigos com em/entre não habilitam a regra. Levar o lema à função é necessário para impedir combinações
cruzadas; a saída comum mim não autoriza uma lista indiferenciada de preposições.

Sob a guarda completa, `meu` e `mim` retornam `mim`. Qualquer outro valor retorna `suffix` literalmente.
Sem guarda completa, retornar também `suffix` original. Não modificar o hospedeiro nem gerar preposição.

Vazios/ausentes e `-` ficam preservados. Não normalizar `Mim/Meu`, caixa/espaços, locuções, nomes, `eu/me/minha/
meus/nós/de mim/comigo`, texto personalizado ou forma já composta. Não buscar a última palavra da preposição,
cortar prefixos ou processar texto montado. Não inserir contra, mais, mesmo, eu ou clítico, nem fundir componentes.

Forma mim e matriz ficam nesta função portuguesa conforme autorização. Nenhuma tabela nova ou alteração do
arquivo reflexivo. `FirstPersonPrepositionalPronoun` continua somente para e `Comitative` continua somente
com/meu; C8 não habilita com/mim para fusão nem desfaz -/comigo.

## 4. Integração e atomicidade preservada

Em `translate.glossTokens`, acrescentar o cálculo C8 após os cálculos existentes e antes da chamada única
a `applyTranslationChanges`:

1. Obter índices de `hebrew.ObliqueSuffixes(source)`, sobre todos os tokens originais.
2. Para cada `i`, consultar `source[i-1].Lemma`, `glossed[i-1].Translation` e `glossed[i].Translation` da mesma
   visão ainda não modificada pelas realizações contextuais.
3. Calcular `portuguese.ObliquePronoun` e acumular `translationChange{i, result}` somente se houver diferença.

Não aplicar C8 imediatamente nem consumir resultado de outra regra. C3–C8 continuam calculados após C1/C2,
com atribuições somente ao final. O candidato C8 escreve um único índice, em domínio lexical/pessoal disjunto
dos anteriores. O teste de disjunção precisa incluir também os dois índices escritos por C7.

Manter `applyTranslationChanges`, retorno de erro de `glossTokens` e verificação antes de `WriteGlossed`
intactos. Duplicata, inclusive com texto igual, e índice inválido continuam erro antes de qualquer atribuição
do lote. Não introduzir prioridade, última regra vence ou retorno parcial. Não alterar parser, pipeline genérico,
conjugação, persistência, montador ou política de pontuação.

## 5. Testes exigidos

### Fonte — `hebrew/oblique_test.go`

- Positivos para ambos os lemas sob outros livros e sem verbo antecedente, com ordem, índices e entrada intactos.
- Para cada lema, variar idioma dos dois registros, R/Rd/To e outras classes; lema/código do sufixo, 5204a,
  plural, outras pessoas, gênero não admitido, códigos incompletos/estendidos, caixa e espaços.
- Excluir 4480, 413/3807a, 5973/5978, 854 e desconhecidos, independentemente de texto português possível.
- Palavra inteira: prefixo C, preposições encadeadas, nome/verbo/artigo interposto, sufixo não final, índices
  repetidos/invertidos/com lacunas e quantidade diferente de dois registros.
- Referências inválidas em cada posição, livro com espaços Unicode, números não ASCII, sinais/zero/estouro,
  chaves/fronteiras diferentes. Preservar aceitação existente de zeros à esquerda coerentes, sem unir chaves
  textualmente distintas.
- Chave reaparecida após palavra ou barreira invalida primeiro e demais blocos. Malformado com chave antes/depois
  do par invalida o bloco; outra palavra válida permanece elegível. Nenhum registro é descartado.
- Vetor conjunto de candidatos C3/C4/C5-C6/C7/C8: interseção vazia de todos os índices de escrita, incluindo
  hospedeiro e sufixo C7, sem incluir sua conjunção.

### Português — `portuguese/oblique_test.go`

Cruzar lemas autorizados e excluídos com em/entre e suas combinações incorretas, para/com/de/sobre/contra,
vazio, -, caixa/espaços, `em mim`, `entre nós`, `a respeito de` e texto personalizado. Para cada linha, testar
meu/mim e todas as abstenções de sufixo previstas na especificação. Não aceitar texto válido sob lema errado.
Exigir igualdade literal em abstenção e idempotência da saída mim; preservar Mim sem conversão de caixa.

### Composição — `translate/oblique_test.go`

- Matriz de realizações efetivas com ambos os lemas; entrada ausente do glossário, vazia, omitida, arbitrária,
  locução, valor já mim e caixa/espaços. Preposição nunca muda, só Translation do sufixo autorizado.
- Guardas cruzadas na integração: 871a/entre, 996/em, 4480 com em/entre e 413/3807a com em/entre ficam iguais;
  preservar para/mim dos lemas antigos e a fusão C7 sob suas guardas.
- Contextos com regentes diferentes dos exemplos, ou sem verbo, sem filtro semântico. Nome/infinitivo/verbo,
  terceira/segunda pessoa, plural e pronome livre permanecem fora. R Nc Sp não se torna R Sp.
- Interposto omitido por C1, pelo glossário ou vazio não fabrica par. Testar bloco descontínuo na composição
  real e preservar os demais candidatos válidos.
- Comparar vetor completo contra baseline sintética que incorpora C1–C7 explicitamente, antes de incluir C8.
  Confirmar tokens/glossários, quantidade, ordem, todos os metadados e formas verbais intactos. Intercalar
  ambas as realizações C8 com nomes C3, terceira pessoa C4, para/mim C5-C6 e ambos os componentes C7.
- Pausa em preposição/sufixo, maqaf, início/fim de verso e palavra seguida por outra: round-trip TSV,
  texto/debug/USFM, cobertura e pontuação vigente. Os exemplos reais não substituem esses controles.
- Repetir geração e testar entrada mim pronta. Manter testes de erro/atomicidade do lote; incluir em teste
  sintético uma mudança de sufixo C8 junto de fusão C7 e duplicata posterior, exigindo lote inteiro intacto
  em falha. Não precisa criar conflito natural entre reconhecedores para testar o aplicador.

### Atualização restrita de controles antigos

O controle de outros lemas em `translate/first_person_test.go` ainda contém 871a/996 como exclusões amplas.
Atualizar apenas expectativas agora autorizadas: 871a/em/meu e 996/entre/meu passam a mim. Manter todas as
combinações cruzadas, 4480/de e demais preposições intactas; preservar a expectativa C7 de 5973/com/meu.
Renomear o teste, se necessário, para descrever as famílias atuais sem apagar seus controles.

Não alterar domínios de reconhecedores antigos nem documentos históricos para fingir autorização anterior.
Os testes novos são sintéticos, sem corpus em gen, downloads ou versículos completos copiados.

## 6. Manifesto e validação posterior

Baseline: C7 publicada, base `a38c518`, com hashes do parecer BILINGUE C8 e cópia preservada antes de regenerar.
Exigir somente estas mudanças, todas `translation: meu → mim`:

| Referência | Hospedeiro | Avaliação separada |
|---|---|---|
| `RUT.1.13.20.2` | 871a/em | Forma pessoal; atuação adversa e relação nominal da mão continuam pendentes |
| `RUT.1.16.5.2` | 871a/em | Forma pessoal sob proibição C2; não certificar leitura de contato físico |
| `RUT.1.17.15.2` | 996/entre | Primeiro participante da separação; contraparte e juramento intactos |
| `RUT.1.21.13.2` | 871a/em | Forma pessoal; sentido testemunhal/adverso e regência continuam pendentes |

Referências são critérios de aceitação, nunca condições do código. Confirmar quatro candidatos e quatro campos
em quatro versículos, 2.041 registros no total, 2.037 integralmente iguais e demais campos dos quatro intactos.
Tokens/dados em disco iguais; cobertura 1.883/2.041. Não há novo controle real já mim; estabilidade é sintética.

No debug, somente 1:13, 1:16, 1:17 e 1:21 mudam, uma substituição cada; 81 versículos idênticos. Manter
preposições, verbos, demais palavras, espaços e pontuação. Conferir formatos compartilhados, separando
metadados de versão do site do conteúdo bíblico. Registrar referências dos pares, lemas/códigos e antes/depois,
sem mudar o TSV.

### Controles reais

- `RUT.3.12.12.1–2`, 4480/de + 2967a/Sp1cs, permanece de/meu. Não inserir mim/eu/mais nem declarar comparação
  resolvida. Dos cinco controles preposicionais antes excluídos, quatro são agora autorizados e um permanece.
- Vinte Sp1cs nominais, inclusive R Nc Sp de em corpo meu em 1:11; três verbais/5204a, eu livre, para nós,
  demais pessoas e sujeitos/objetos de infinitivos/particípios.
- Contraparte C + 996/R + Sp2fs em 1:17, em ela de terceira pessoa e coordenação/repetição de entre intactas.
- C1: 35 omissões e controles; C2: três ganhos, quatro explícitos e cinco afirmativos; C3: 56 nominais;
  C4: 30 preposicionais; C5/C6: três 413 e 16 3807a; C7: dois pares -/comigo, prefixo e e pausa original.
- 3:12, 2:18, 2:21, 1:20, 3:11 e genealogia integralmente iguais. Em 1:21, para mim da nomeação/afetação
  não muda: somente o complemento 871a está no manifesto.

## 7. Aceitação linguística e limites

Reler cada resultado e separar ganho de forma, relação local de separação e dívida lexical/regencial dos três
em. Não contar quatro orações recuperadas. Em 1:13, preservar participante e relação da mão; em 1:16, registrar
eventual saliência da leitura física sem declará-la recuperação da insistência; em 1:17, preservar contraparte
e coordenação; em 1:21, distinguir sujeito, objeto e alvo sem aprovar leitura interior/instrumental.

Leitura concorrente não prova automaticamente regressão; nova troca de participante ou relação além do limite
aceito exige retorno ao linguista antes da aprovação. Não corrigir por referência, nome ou verbo próximo.
As dívidas de nomeação C6 e pertencimento permanecem, sem modificação escondida neste pacote.

## 8. Arquivos e execução futura

Produção: `hebrew/oblique.go`, `portuguese/oblique.go` e um cálculo adicional em `translate/gloss.go`.
Testes dos três pacotes e ajuste restrito de expectativas agora autorizadas. Documentar a nova exceção,
guardas inseparáveis, exclusão 4480 e níveis diferentes de aceitação em `tables/README.md` e
`docs/implementation.md`. Nenhuma tabela, helper, interface pública de pipeline ou regra antiga precisa mudar.

Após implementação, aplicar gofmt e executar:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na validação coordenada, regenerar via `go run ./tools/biblia build` e comparar com a baseline preservada.
Não editar gen diretamente. Nesta fase houve somente documentação, sem código, dados, testes, build,
commit ou push.
