# Especificação linguística — ciclo 4

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_07-47.
- **Estado:** aprovação linguística local após implementação `c8f1545` e comparação independente com a baseline do ciclo 4. Confirmadas nove mudanças em oito versículos, 21 pares estáveis e controles C1/C2/C3 preservados; evidência no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_4_2026-12-29_07-47.md#validação-linguística-independente-após-c8f1545).
- **Pacote:** uma regra, **C4-PREP**, para complemento pessoal de terceira pessoa após preposição realizada como `para/com`.

## 1. Seleção e fundamento

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_4_2026-12-29_07-47.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_4_2026-12-29_07-47.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_4_2026-12-29_07-47.md), [GRAFOS](../GRAPHS/cycle_4_2026-12-29_07-47.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_4_2026-12-29_07-47.md) e as instruções vigentes do projeto/papel.

Escolho somente a terceira pessoa no núcleo `para/com`: permite corrigir a forma pessoal sem contração, mudança de tratamento ou alteração de dois segmentos. A primeira pessoa, inclusive os três casos de אֶל candidatos a `para mim`, fica adiada como incremento separado. O inventário completo de primeira pessoa é de **27 pares, incluindo esses três**, não 27 adicionais.

Conferência independente somente de leitura dos tokens e glosas confirmou **30 pares elegíveis**, **nove mudanças previstas em oito versículos** e **21 controles já adequados**. São previsões sobre a baseline C3 publicada, não resultados de implementação. A função local é complemento de preposição; ela não determina sozinha destinatário, companhia, benefício ou relação conjugal em toda oração.

## 2. Predicado hebraico e integridade da palavra

Reconhecer somente palavras inteiras com **exatamente dois segmentos**, na ordem **R + Sp3**, com todos os requisitos seguintes:

1. Idioma dos dois tokens exatamente `H`; não usar fallback para vazio/desconhecido, nem aceitar `A`, `G` ou `h`.
2. Hospedeiro com morfologia exatamente `R` e lema em **`3807a`, `413`, `5973`, `854`**. Excluir `Rd`, `To`, outros lemas e códigos com extensão. `854/To` não se torna preposição por ter tradução `com`.
3. Sufixo final com código inteiro e combinação exata de lema/código:

| Código | Lema autorizado |
|---|---|
| `Sp3ms` | `2050c` |
| `Sp3fs` | `1886d` |
| `Sp3mp` | `3963a` |
| `Sp3fp` | `2004` |

Somente terceira pessoa, gênero m/f e número s/p; código de cinco bytes ASCII, sensível a maiúsculas. Primeira/segunda pessoa, gênero comum, dual, lema divergente/vazio, código incompleto ou extra causam abstenção. **1930a/Sp3ms e 4993c/Sp3fp ficam excluídos de C4**: conhecidos em outras funções, não demonstrados neste núcleo. Isso não altera sua autorização nominal C3.

4. Tokens adjacentes no vetor original, com referências de exatamente cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; componentes numéricos somente dígitos ASCII, positivos e convertíveis sem erro. Mesma chave textual das quatro primeiras partes, com índices numéricos exatamente 1 e 2. Não normalizar caixa, espaços ou zeros da chave para unir palavras.
5. Validar o bloco de palavra no vetor inteiro: não admitir outro segmento antes/depois na mesma palavra, índices repetidos/invertidos, lacunas ou chave que reapareça de forma descontínua. Registro malformado com chave extraível integra e invalida o bloco; registro sem chave é barreira. Chave reaparecida invalida todos os seus blocos, inclusive o primeiro. Não descartar registros inválidos para fabricar um par.
6. **Nenhum prefixo é permitido neste ciclo**, inclusive conjunção `C`. `C R Sp`, preposições encadeadas e toda palavra de três ou mais segmentos ficam fora. A generalização a prefixos é adiada, sem exceção por livro ou versículo.
7. **Pausas são permitidas e preservadas em ambos os segmentos.** Não alteram o vínculo intrapalavra. Maqaf não é critério de reconhecimento; a pontuação continua sob a política vigente do montador.

Não pular nomes, verbos, lacunas ou segmentos omitidos. `R Nc Sp` pertence a C3; `R V Sp`, infinitivos, particípios, numerais e pronomes livres ficam excluídos. `WordID` não identifica a palavra. A relação conjugal de 4:13 não converte o hospedeiro ל em nome: o sufixo está em R + Sp, e `mulher` pertence a outra palavra.

## 3. Guardas portuguesas e precedência explícita

Separar elegibilidade da fonte e da realização. Além da seção 2, exigir **combinação exata entre lema e tradução efetiva da preposição**, antes de capitalização/montagem:

| Lema/R | Única tradução que habilita C4 |
|---|---|
| `3807a`, `413` | `para` |
| `5973`, `854` | `com` |

Não intercambiar as linhas: `3807a/com` ou `5973/para` provocam abstenção, mesmo sendo preposições portuguesas. Vazio, ausência, `-`, `a`, `de`, `em`, `sobre`, `depois`, `junto de`, `para com`, expressão já pronominalizada, texto arbitrário, caixa ou espaços diferentes também provocam abstenção. Não inserir preposição, contrair, decompor locução ou alterar esse segmento.

Com fonte e preposição elegíveis, somente a matriz exata abaixo autoriza mudança no sufixo:

| Código | Valores autorizados | Saída |
|---|---|---|
| `Sp3ms` | `ele`, `dele` | `ele` |
| `Sp3fs` | `ela`, `dela` | `ela` |
| `Sp3mp` | `eles`, `deles` | `eles` |
| `Sp3fp` | `elas`, `eles`, `delas` | `elas` |

- Forma já igual à saída permanece igual. **Sp3fp `eles → elas` é autorização nova e explícita de ajuste de gênero**, apoiada pelos sufixos femininos plurais; não é herdada de C3. Não corrigir gênero por identidade narrativa ou nome próximo.
- Vazio/ausente continua lacuna; `-` continua omissão. Qualquer outro preenchimento permanece literal, inclusive `seu/sua`, nome próprio, locução, `com ele`, `de ele`, espaços/caixa divergentes e formas incompatíveis com a linha, como `dela` em Sp3ms ou `deles` em Sp3fp.
- Não interpretar autoria ou intenção editorial. Os valores `dele` e `eles` atuais vêm do glossário, não de partícula automática. **C4 autoriza uma nova exceção contextual à reprodução literal desses valores, limitada às duas matrizes e ao domínio fonte.** Arquivos de dados intactos não significam preservação literal irrestrita da saída.
- Não mudar o hospedeiro, complemento verbal, nome, prefixo, outro sufixo ou metadado. A saída deve conservar dois segmentos emitidos, alterando somente `Translation` do sufixo autorizado. Nenhuma lacuna é preenchida e nenhuma omissão é desfeita.
- Contrações e fusões ficam integralmente adiadas. Não produzir `de ele`, `com mim` ou tratar `em ela` por esta política; essas preposições/pessoas não a habilitam.

Sem todas as guardas, manter o resultado anterior. Não realizar `TrimPrefix`, busca textual por `dele`, normalização ou reescrita de frases. Idempotência: `para ele/elas` e `com ele` não recebem nova alteração numa segunda aplicação.

## 4. Integração e formas portuguesas

Autorizar as quatro formas **ele/ela/eles/elas** e as matrizes de guardas em função restrita de `tools/biblia/portuguese`, sem criar/preencher tabelas ou restaurar `Agree`. O reconhecimento de fonte fica no hebraico; a composição conserva o alinhamento entre tokens e glosas antes da persistência.

Para evitar cascata, calcular decisões **C3 e C4 sobre a mesma visão de glosas anterior às duas realizações**, após C1 e com C2 já realizado; aplicar somente depois de obter as decisões. A análise sempre usa todos os tokens originais, inclusive omitidos. Os domínios de hospedeiro são disjuntos; nenhum índice de sufixo pode receber decisão nominal e preposicional simultaneamente. Não inferir função do resultado escrito por C3.

Reuso privado da validação de palavra inteira é permitido, preservando integralmente API/comportamento C3 e os domínios C1/C2. Não ampliar interfaces de conjugação, persistência ou montador para este pacote. Documentar a exceção C4 na documentação de montagem, distinguindo-a das exceções anteriores.

## 5. Manifesto e controles da baseline

Baseline: artefatos aprovados ao final de C3, identificados pelos hashes do parecer BILINGUE C4. Preservar cópia antes da implementação. Referências abaixo são somente dados de avaliação, nunca condições de execução.

| Sufixo | Antes | Depois | Efeito local e limite |
|---|---|---|---|
| `RUT.1.9.10.2` | `eles` | `elas` | `beijou para elas`: feminino plural recuperado; regência de beijar continua pendente. |
| `RUT.1.20.2.2` | `eles` | `elas` | `disse para elas`: destinatárias femininas; não identificar cada pessoa automaticamente. |
| `RUT.2.4.11.2` | `dele` | `ele` | `disseram para ele`: destinatário pessoal, preservado `abençoará seu` como outra pendência. |
| `RUT.2.10.7.2` | `dele` | `ele` | `disse para ele`: preservar verbo, pergunta e demais complementos. |
| `RUT.2.19.17.2` | `dele` | `ele` | `fez com ele`: relação pessoal, sem resolver a relativa ou pressupor colheita conjunta. |
| `RUT.2.19.23.2` | `dele` | `ele` | `fiz com ele`: preservar primeira pessoa do verbo e a referência pronominal. |
| `RUT.4.13.6.2` | `dele` | `ele` | `foi para ele para mulher`: forma pessoal corrigida, construção conjugal ainda truncada. |
| `RUT.4.16.8.2` | `dele` | `ele` | `foi para ele para mantendo`: preservar objeto verbal anterior e nome C3; predicado final continua pendente. |
| `RUT.4.17.2.2` | `dele` | `ele` | `chamaram para ele`: não certifica regência de nomear nem traduz o sujeito ausente em português. |

São **sete `dele → ele` e dois `eles → elas`**, nos oito versículos **1:9,20; 2:4,10,19; 4:13,16,17**.

**21 pares já adequados, integralmente preservados:**

```text
RUT.1.4.2.2   RUT.1.6.17.2
RUT.1.7.9.2   RUT.1.10.2.2  RUT.1.18.6.2  RUT.1.18.9.2
RUT.1.22.6.2  RUT.2.2.17.2  RUT.2.11.4.2  RUT.2.14.2.2
RUT.2.14.18.2 RUT.2.16.4.2  RUT.2.18.11.2 RUT.2.19.2.2
RUT.2.20.16.2 RUT.3.1.2.2   RUT.3.5.2.2   RUT.3.16.9.2
RUT.3.16.14.2 RUT.4.13.9.2  RUT.4.13.12.2
```

Os dois primeiros são Sp3mp, `eles`; os outros 19 são Sp3fs, `ela`.

### Exclusões reais obrigatórias

- Sete R + Sp3 fora de para/com: `RUT.1.14.10.2`, `RUT.2.16.11.2`, `RUT.3.15.7.2`, `RUT.3.15.9.2` (em); `RUT.1.19.14.2`, `RUT.3.15.14.2` (sobre); `RUT.2.9.6.2` (depois). Preservar inclusive erros remanescentes.
- Os 56 pares nominais C3: 28 `dele`, 26 `dela`, dois `delas`, inclusive `para sogra dela` em 2:19 e `em braço dela` em 4:16. R + Nc + Sp não é R + Sp.
- Cinco infinitivos com Sp3, quatro verbos finitos com Sp3 e três numerais com Sp3 permanecem iguais. Exemplos: `vir eles` em 1:19, `acabar dele` em 3:3, `em deitar dele` em 3:4, `portou dele` em 4:15 e `colocou dele` em 4:16. Preservar também particípios e pronomes livres.
- Primeira e segunda pessoas permanecem fora: os 27 pares R + Sp1, incluindo três 413/Sp1cs, não mudam. Não corrigir `para meu/com meu/entre seu` neste pacote.
- **2:18 fica integralmente igual:** `sogra dela`, `para ela`, `fartura dela` preservados; a relativa continua ambígua. Não inserir `o que` nem restaurar `com` do objeto.

Dos **49 Sp3 não nominais que eram controles C3**, nove agora recebem autorização C4; **40 permanecem iguais**: 21 preposicionais já corretos, sete preposicionais fora do domínio e 12 verbais/numéricos. Não exigir preservação dos 49 simultaneamente à mudança autorizada de nove.

## 6. Aceitação executável

### Casos controlados

1. Cobrir os quatro lemas de preposição e quatro pares de sufixo, com outros livros e lemas verbais no contexto. As combinações não presentes no livro são generalidade sintética, não ganhos observados.
2. Alterar isoladamente idioma, código R/Rd/To, lema da preposição, lema/código do sufixo, pessoa/gênero/número, palavra, índice e ordem. Rejeitar 1930a/Sp3ms e 4993c/Sp3fp em C4 sem alterar sua aceitação C3.
3. Rejeitar C R Sp, R Nc Sp, R V Sp, palavra descontínua, referência malformada, segmento interposto omitido ou vazio e sufixo não final. Confirmar que todos os registros contam na validação, sem saltos. Preservar pausas em preposição e sufixo e pontuação vigente.
4. Cobrir integralmente as duas matrizes portuguesas, incluindo combinações cruzadas de lema/preposição, lacuna, omissão, locução, texto arbitrário, forma já fundida, espaços/caixa e formas incompatíveis. Verificar `em/de/junto de/depois` como abstenções, não oportunidades de contração.
5. Intercalar C3 e C4 no mesmo vetor: `para sogra dela` ao lado de `para ele`, `nora dela com ela`, objeto `colocou dele` ao lado de `para ele`. Preservar função por hospedeiro original, dados de entrada, metadados, ordem e idempotência; manter suítes C1/C2/C3.

### Corpus após implementação e build pelo responsável

Exigir exatamente **nove campos `translation` alterados conforme manifesto**, em 2.041 registros, mantendo **2.032 segmentos integralmente iguais** e todos os outros campos dos nove afetados intactos. Tokens e tabelas linguísticas não mudam; cobertura prevista **1.883/2.041**, inalterada. Conferir os 30 pares elegíveis, nove diferenças e 21 controles estáveis, separadamente dos 37 pares R + Sp3 totais.

No debug, somente os oito versículos previstos mudam; **77 ficam idênticos**. Toda diferença é uma substituição de sufixo autorizada; preposições, verbos, nomes, espaços e pontuação permanecem. Verificar consistência nos formatos compartilhados.

Preservar as 35 omissões C1, sete 854/R, um 854/To, dois Sd e לְ independente de 4:4; os três ganhos C2, quatro proibições explícitas e cinco jussivos afirmativos; todos os 56 resultados nominais C3. A preposição 854/R permanece `com` mesmo quando uma nova realização de seu sufixo é sinteticamente permitida.

A validação linguística deve reler os oito versículos e contrastes: pessoa após preposição ficou reconhecível, sem introduzir posse, alterar sujeito verbal ou identificar referente por proximidade. Não declarar resolvidas a regência de beijar/nomear, as predicações de 4:13/16, as relativas de 2:19 ou os objetos verbais de 4:16.

## 7. Limites e encaminhamento

Adiadas primeira/segunda pessoa, outros alomorfes, outros lemas/prefixos, contrações/fusões, preposições compostas, relações de posse com לִי, comparativos, objetos verbais, infinitivos e relativas. As quatro proibições explícitas continuam protegidas por C2, sem preenchimento de verbos. Pontuação de 3:11 e ambiguidade de 2:18 permanecem pendências independentes.

Domínio, matrizes, precedência e composição estão decididos. O ARQUITETO pode definir a integração mínima e o reuso privado de validação sem ampliar contratos; eventual inviabilidade concreta deve voltar ao especificador. Não há decisão linguística em aberto para iniciar o design deste recorte.

## 8. Resultado da validação

C4-PREP aprovada localmente, sem correção adicional solicitada. A comparação independente confirmou os 30 pares elegíveis, nove mudanças do manifesto e 21 pares já corretos preservados. Permanecem iguais os 56 resultados nominais C3, os controles C1/C2, os 2.032 demais segmentos, 77 versículos e todos os campos não autorizados; cobertura 1.883/2.041 inalterada.

A aprovação cobre a realização pessoal após preposição, não a regência completa, a identificação dos referentes ou as predicações e relativas restantes. Os casos sintéticos de abstenção e generalidade não são demonstrados integralmente pelo corpus de Rute.
