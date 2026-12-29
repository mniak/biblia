# Tabelas

Tudo nesta pasta é **para editar**. O programa cria os arquivos e acrescenta linhas, mas nunca apaga o que
você escreveu. O que está em `gen/` é o contrário: gerado, e não deve ser editado.

## O que o programa escreve aqui

| Arquivo | O programa |
|---|---|
| `booknames.tsv`, `constants.tsv`, `words/` | só lê |
| `verbs/` | o comando `verb` cria e atualiza, preservando o que foi preenchido |
| `hebrew/`, `aramaic/`, `greek/glossary.tsv` | `glossary` preserva `translated`, acrescenta lemas e **recalcula** as outras colunas e a ordem; `glossary fill` preenche só os `translated` vazios |

## `glossary.tsv`

Há um glossário para cada língua original, em `hebrew/`, `aramaic/` e `greek/`. `glossary` os gera com **todos os
livros** das fontes. No grego, o texto é o de Nestle de 1904: a coluna `lemma` é a forma de dicionário, e `academic` fica
vazia.

Uma linha por lema e classe e, nos verbos hebraicos, por tronco, da mais frequente para a menos frequente. Preencha só a coluna `translated`, a última. Use `-` para
omitir a palavra. Sem tradução, o texto mostra a transliteração.

### Preenchimento automático

`go run ./tools/biblia glossary fill` escreve em `translated`, **só onde está vazio**, uma palavra do OpenWordnet-PT escolhida
pelas glosas em inglês mais comuns de cada palavra nas fontes. Com `--dry-run`, apenas mostra o que escreveria.

Preenche substantivos, adjetivos e verbos. Ficam em branco as partículas, os troncos passivos e os nomes próprios.
Com `--names`, preenche **somente** os nomes próprios que o dicionário conhece.
As palavras são **rascunho e precisam de revisão**. Depois de gravadas, não se distinguem das suas: use o `git diff`.
Verbos irregulares precisam ter as formas na tabela do verbo, em `verbs/`.

### Verbos

Nas linhas de verbo, escreva o **infinitivo** (*guardar*, *levantar-se*, *dar à luz*). O programa conjuga conforme a
morfologia de cada ocorrência:

| Hebraico | Português |
|---|---|
| perfeito, wayyiqtol | pretérito (*guardou*) |
| imperfeito, weqatal | futuro (*guardará*) |
| coortativo, jussivo | *que* + subjuntivo (*que guarde*) |
| imperativo | imperativo (*guarda*) |
| particípio ativo e passivo | gerúndio (*guardando*) e particípio (*guardado*) |
| infinitivos | infinitivo (*guardar*) |

As regras mantêm a grafia (*fiquei*, *comecei*, *vença*), mas o programa não conhece nenhum verbo em particular: os
irregulares (*ser*, *vir*, *dizer*, *fazer* etc.) precisam de tabela em `verbs/`. O que não for infinitivo aparece exatamente como foi escrito. Depois do artigo, o
particípio ativo vira *que* + presente (*o que julga*).

**C2-NEG:** em uma construção hebraica reconhecida de `408/Tn` + jussivo, a geração regular deixa de acrescentar a
partícula configurada de subjuntivo somente quando a tradução efetiva da negação é exatamente `não`, antes da
capitalização. Vazio, `-`, `Não`, espaços extras ou qualquer outra expressão conservam o comportamento anterior.
Os dois tokens precisam ser explicitamente hebraicos, adjacentes, em palavras consecutivas do mesmo versículo e
ambos no segmento 1; a negação deve ser isolada e sem pausa. O domínio completo do jussivo e as guardas de referência
estão na [especificação do ciclo 2](../docs/specifications/cycle_2.md). Prefixos interpostos impedem a regra;
sufixos posteriores ao verbo e pausa no próprio verbo são preservados. Maqaf não decide o reconhecimento.

A regra impede somente a inserção automática: não corta `que` de texto pronto, não muda a negação, a flexão,
os pronomes reflexivos ou os complementos. Formas preenchidas diretamente, por equivalência ou por modelo permanecem
literais. Na passiva derivada, o contexto alcança o auxiliar, mas só altera material que ele geraria por regra;
particípio e auxiliar preenchidos mantêm sua precedência. Coortativos, jussivos afirmativos e sugestões de tabelas
continuam com o comportamento anterior. Uma partícula configurada diferente de `que` também não é acrescentada
no contexto elegível; uma partícula vazia não produz diferença textual.

Com os preenchimentos atuais de Rute, o alcance previsto é de três formas regulares. As quatro construções de 2:8,
3:3, 3:14 e 3:17 permanecem pendentes: o `que` pertence às formas preenchidas de `ir`, `ser` ou `vir`.
Não há autorização para reescrever essas formas nem promessa de eliminar todo `não que`.

### Montagem do texto

As palavras do glossário aparecem como preenchidas, exceto pela conjugação dos verbos e por duas omissões gramaticais
da realização portuguesa, reconhecidas exclusivamente na fonte hebraica:

- **C1-OBJ:** lema `853`, morfologia exatamente `To` e idioma explícito `H`.
- **C1-PAR:** lema `1886j`, morfologia exatamente `Sh` e idioma explícito `H`, imediatamente após um verbo hebraico
  imperativo na mesma palavra, com referências válidas e índices de segmento consecutivos. O imperativo exige o código
  completo de seis caracteres: `V`, tronco conhecido, `v` e uma das terminações `2ms`, `2fs`, `2mp`, `2fp`, conforme o
  [domínio definido no ciclo 1](../docs/specifications/cycle_1.md#domínio-morfológico-fechado-do-hospedeiro--decisão-para-o-design).

Nesses dois casos, somente o marcador recebe `-` no intermediário, mesmo que tenha sido preenchido com `com`, `para`
ou qualquer outro texto. O preenchimento do glossário não é alterado. `-` é omissão explícita; campo vazio é lacuna e
normalmente produz transliteração. Um marcador reconhecido vazio também recebe `-`, enquanto um já omitido permanece
assim. `854/To`, `854/R`, `1886c/Sd`, idiomas ausentes ou diferentes e contextos incompletos seguem o comportamento
anterior. Hospedeiros, complementos e sufixos pessoais não são substituídos por essas regras.

**C3-NOM** acrescenta uma exceção estreita para sufixos nominais de terceira pessoa. A palavra hebraica inteira deve
formar um bloco único, com referências válidas e índices consecutivos desde 1. O nome construto é o penúltimo
segmento e o sufixo autorizado, o último. Todos os segmentos devem ser explicitamente hebraicos; antes do nome,
admitem-se somente os prefixos `C`, `R`, `C R` ou nenhum. As nove combinações de gênero `m/f/b` e número `s/p/d`
de `Nc…c` são aceitas. Verbos, infinitivos, particípios, numerais, nomes próprios e sufixos diretamente ligados
a preposições ficam excluídos. O [domínio do ciclo 3](../docs/specifications/cycle_3.md) define os seis pares
lema/código e a validação da palavra, inclusive abstenção quando seu bloco reaparece de forma descontínua.

O nome traduzido precisa ser uma palavra de letras Unicode e marcas combinantes, começando por letra, com UTF-8
válido. Sua grafia é preservada literalmente. Vazio, `-`, locuções, posse já incorporada, espaços, hífen, dígitos
ou pontuação impedem a mudança. Com fonte e nome elegíveis, somente os valores exatos abaixo podem mudar:

| Sufixo | Valores aceitos | Realização |
|---|---|---|
| `Sp3ms` | `ele`, `dele` | `dele` |
| `Sp3fs` | `ela`, `dela` | `dela` |
| `Sp3mp` | `eles`, `deles` | `deles` |
| `Sp3fp` | `elas`, `eles`, `delas` | `delas` |

Vazio, `-` e qualquer outro preenchimento do sufixo permanecem iguais, inclusive formas incompatíveis com a linha,
caixa ou espaços diferentes. Não há trim nem normalização. A mudança `eles → delas` está expressamente autorizada
apenas no sufixo nominal feminino plural. As formas já contextualizadas são estáveis. A escolha depende do referente
marcado no sufixo, não do gênero/número do nome: `mulher dele`, `filho dela` e `voz delas` preservam o hospedeiro.
Prefixos, pausas e metadados permanecem intactos; nenhuma lacuna é preenchida e nenhuma omissão é desfeita.
O glossário em disco não muda. Essa dependência nominal pode expressar filiação ou associação, além de propriedade;
não identifica personagens nem resolve antecedentes. As guardas usam o estado anterior à própria C3.

**C4-PREP** autoriza outra exceção contextual, somente em palavra hebraica de exatamente dois segmentos `R + Sp3`.
O bloco deve ser único e integralmente válido, com índices 1 e 2, sem prefixos, registros interpostos ou reaparecimento
descontínuo. Os dois idiomas devem ser `H`. Os pares de sufixo aceitos são `2050c/Sp3ms`, `1886d/Sp3fs`,
`3963a/Sp3mp` e `2004/Sp3fp`; os alomorfes `1930a` e `4993c` continuam exclusivos do domínio nominal C3.
Pausas são preservadas e maqaf não decide a elegibilidade. Exigir também esta combinação exata do hospedeiro:

| Lema com morfologia `R` | Tradução que habilita C4 |
|---|---|
| `3807a`, `413` | `para` |
| `5973`, `854` | `com` |

Com ambas as guardas satisfeitas, somente a tradução do sufixo pode mudar:

| Sufixo | Valores aceitos | Realização |
|---|---|---|
| `Sp3ms` | `ele`, `dele` | `ele` |
| `Sp3fs` | `ela`, `dela` | `ela` |
| `Sp3mp` | `eles`, `deles` | `eles` |
| `Sp3fp` | `elas`, `eles`, `delas` | `elas` |

Essa autorização inclui explicitamente `eles → elas` sob Sp3fp, sem inferir gênero pelo contexto narrativo.
Preenchimentos fora da linha, inclusive `deles` sob Sp3fp, permanecem literais. Vazio/ausente continua lacuna e `-`
continua omissão. Combinações cruzadas de lema/preposição, caixa/espaços divergentes, `em`, `de`, `a`, `sobre`,
`depois`, `junto de`, locuções e expressões já pronominalizadas não habilitam a regra. Não há trim, fusão, contração
ou remoção de `de` de texto pronto. O hospedeiro e os dados em disco permanecem intactos; a exceção altera apenas
valores preenchidos expressamente autorizados na saída, não estabelece preservação literal irrestrita.

C3, C4, primeira pessoa C5/C6, fusão C7 e oblíquos C8 calculam suas decisões sobre as mesmas glosas anteriores às realizações e só então as aplicam.
`R Nc Sp` continua nominal (`para sogra dela`), enquanto `R Sp` pode realizar `para ele`; objetos verbais,
infinitivos, numerais, primeira/segunda pessoa e `854/To` ficam fora de C4. As formas já corretas são estáveis.
O [domínio completo do ciclo 4](../docs/specifications/cycle_4.md) não resolve regência nem identifica referentes.

**C5-FIRST** autoriza uma exceção específica de primeira pessoa singular: somente a palavra inteira formada por
`H/413/R + H/2967a/Sp1cs`, exatamente dois segmentos de índices 1 e 2, com referência válida, bloco único e nenhum
prefixo ou segmento adicional. Registros malformados, omissões ou lacunas não são descartados para criar um par.
Pausas nos dois segmentos são preservadas e maqaf não decide o reconhecimento. A matriz portuguesa é exata:

| Preposição efetiva | Sufixo preenchido | Realização do sufixo |
|---|---|---|
| `para` | `meu` | `mim` |
| `para` | `mim` | `mim` |

Qualquer outra combinação mantém ambos os valores literalmente, inclusive vazio/ausente, `-`, `Para`, `Meu`,
`Mim`, espaços extras, `eu`, `me`, `minha`, `meus`, `nosso`, `nós`, `de mim`, nomes e locuções. `Com`, `entre`,
`a`, `contra`, `até`, `junto de`, `para com` e `para mim` não habilitam a regra; não se fabrica preposição nem se
produz contração. A comparação é sensível a caixa e não faz trim ou normalização.

O `meu` substituído é preenchimento armazenado: C5 autoriza essa mudança restrita na saída, sem alterar o glossário
em disco, preencher lacunas ou desfazer omissões. Só `Translation` do sufixo muda; preposição, verbo, metadados,
ordem e pontuação permanecem. O [ciclo 5](../docs/specifications/cycle_5.md) excluiu 3807a; a autorização C6 abaixo
substitui somente esse adiamento lexical. Continuam excluídas outras preposições, primeira pessoa plural,
segunda pessoa, sufixos nominais/verbais e o alomorfe `5204a`.
413 com terceira pessoa continua sob C4. C5 reconhece complemento pessoal, sem exigir verbo de fala ou identificar
locutor, destinatário ou função semântica universal.

**C6-LAMED** amplia explicitamente o mesmo reconhecedor para `H/3807a/R + H/2967a/Sp1cs`, sob todas as guardas
de palavra inteira e a mesma matriz exata `para/meu → para/mim`; `para/mim` permanece estável. Trata-se de uma
nova exceção contextual sobre o preenchimento, não de autorização herdada de C5 ou material automático.
Não há segundo reconhecedor nem etapa adicional: 413 identifica C5 e 3807a identifica C6 na análise da fonte.
O hospedeiro continua `para`; somente o sufixo muda. Pausas são preservadas e pontuam a palavra inteira, inclusive
quando o atnah está na preposição, sem separar `para` de `mim`.

A política C6 vale também em existência, pertencimento e nomeação, como estágio formal intermediário aceito.
Não distingue funções pelo verbo, relativo, personagem ou versículo. `Que para mim` não restaura uma construção
de pertencimento; `chamar para mim` continua com regência problemática; `para mim filho` não resolve existência,
número ou pergunta. Não inserir `ter`, `mesmo`, cópula ou identidade de locutor. A avaliação deve distinguir ganho
de forma pessoal, leituras concorrentes e dívida de construção, conforme a [especificação C6](../docs/specifications/cycle_6.md).
`Com/entre/de/em` e demais realizações alternativas, lacunas, omissões, caixa/espaços e textos personalizados
permanecem sob abstenção, sem contração nem normalização. Os resultados anteriores 413/C5 ficam preservados.

**C7-WITH** autoriza uma realização conjunta específica: palavra inteira `5973/R` ou `5978/R` seguida de
`2967a/Sp1cs`, com `2050b/C` inicial opcional. Todos os registros devem ser H, com referência válida, índices
consecutivos desde 1 e bloco único. Nenhum outro prefixo, segmento interposto ou posterior é admitido; 854/R
fica excluído. A tradução do prefixo não é guarda e permanece literal, inclusive personalizada, vazia ou `-`.

| Preposição efetiva | Sufixo efetivo | Nova preposição | Novo sufixo |
|---|---|---|---|
| `com` | `meu` | `-` | `comigo` |

Essa é a única entrada positiva: ambos os preenchimentos são validados antes de autorizar qualquer escrita.
Qualquer outra combinação preserva os dois campos. Isso inclui `com/mim`, `com/comigo`, `-/meu`, `com/-`,
`comigo/meu`, vazios, caixa/espaços, nomes e locuções. `-/comigo` fica estável por abstenção; `comigo/-` também
permanece, sem relocalização nem reparação de pares parciais.

É uma nova exceção explícita sobre dois valores preenchidos: a emissão separada de `com` é suprimida e `meu`
passa a `comigo`. Preposição e pessoa continuam semanticamente representadas na forma conjunta; não há remoção
de participante. Ambos os registros e todos os metadados permanecem. A omissão técnica é `-`, nunca campo vazio;
ambos continuam contando como traduzidos, embora o par emita um vocábulo a menos. A conjunção não é absorvida.

Pausas em qualquer componente, inclusive na preposição omitida, permanecem nas posições originais e pontuam a
palavra inteira. Maqaf não decide elegibilidade. As alterações C3–C8 são calculadas sobre a mesma visão; antes de
aplicar o lote, qualquer índice duplicado ou inválido provoca erro de execução, sem atribuição parcial e sem
persistência dessa glosa. Isso não promete rollback de outros livros já processados.

A [especificação C7](../docs/specifications/cycle_7.md) mantém entre/mim, outras fusões e pessoas adiadas.
Não se declara resolução da nomeação de Mará, existência ou pertencimento C6: os resultados desses contextos
permanecem controles, com a aprovação anterior restrita à forma pessoal local.

**C8-OBLIQUE** autoriza uma nova exceção local para palavra inteira de exatamente dois segmentos H: preposição
`871a/R` ou `996/R`, seguida de `2967a/Sp1cs`. Exige bloco único, referências válidas e índices 1/2, sem prefixos,
interpostos ou sufixo posterior. Nenhum registro omitido, vazio ou malformado é descartado para formar candidato.
Pausas são permitidas e preservadas em ambos; maqaf não decide elegibilidade.

| Lema do hospedeiro | Tradução efetiva exata | Sufixo aceito | Realização do sufixo |
|---|---|---|---|
| `871a` | `em` | `meu`, `mim` | `mim` |
| `996` | `entre` | `meu`, `mim` | `mim` |

Lema e tradução são guardas inseparáveis: 871a/entre, 996/em, novos lemas com para/com/de e lemas antigos com
em/entre não habilitam C8. Vazio/ausente, `-`, caixa/espaços, locuções, textos personalizados e formas como
`eu`, `me`, `minha`, `meus`, `nós`, `de mim`, `comigo`, `Meu` ou `Mim` permanecem literais. Não há trim,
normalização ou análise da última palavra. Só `Translation` do sufixo autorizado muda; hospedeiro, demais
segmentos, metadados e pontuação permanecem. Nenhuma lacuna é preenchida, omissão desfeita ou fusão produzida.

O `meu` é preenchimento armazenado, não material automático: esta é uma nova autorização restrita de saída,
com dados em disco intactos. C5/C6 continuam para/mim e C7 mantém -/comigo; C8 não torna com/mim elegível à fusão.
O lema **4480 fica integralmente excluído**, inclusive de/meu em comparação. Não inserir mim, eu, mais ou do que eu
nessa construção. Sufixos nominais/verbais, plural, outras pessoas e a contraparte entre/seu continuam preservados.

O [ciclo 8](../docs/specifications/cycle_8.md) distingue ganho de relação local em `entre mim` de aprovação apenas
formal dos três `em mim`. A forma pessoal não resolve atuação adversa, insistência ou testemunho: `não toques em mim`
pode favorecer leitura física e `respondeu em mim`, leitura interior. Essas leituras devem ser registradas na
validação, sem declarar quatro orações recuperadas ou corrigir preposição/verbo por referência específica.
As dívidas de nomeação e pertencimento dos ciclos anteriores permanecem.

Não há ajuste geral de concordância, resolução dos demais pronomes sufixos ou contrações além da fusão C7 restrita. No texto, o *atnach* vira ponto e vírgula quando há
texto já emitido no versículo; em palavra inteiramente omitida no início do versículo, a pausa permanece no intermediário,
sem sinal isolado nem transferência para texto futuro. O fim do versículo hebraico recebe ponto, substituindo eventual
ponto e vírgula final. Os nomes próprios sem tradução são transliterados sempre da mesma forma em cada livro.

### Troncos

Cada tronco tem a sua linha. Um tronco ativo em branco sai transliterado. Um passivo em branco (nifal, pual ou hofal)
vira *ser* + particípio do verbo do qal (*foi guardado*).

## Construção de deslocamento descendente — C9

As tabelas seguintes são dados reutilizáveis, não frases nem traduções por versículo:

| Arquivo | Conteúdo |
|---|---|
| `hebrew/motion_constructions.tsv` | Chaves de verbo/complemento, sentido e relação: H, 3381/verb/qal, 1637/noun, descend/destination |
| `portuguese/verb_senses.tsv` | Base infinitiva do sentido e base anterior aceita: descend, descer, cair |
| `portuguese/relations.tsv` | Preposição da relação: destination, para |
| `portuguese/nouns.tsv` | Lexema português e traços nominais: eira, feminino singular |
| `portuguese/articles.tsv` | Artigo definido por gênero/número: feminino singular, a |

Arquivos são obrigatórios nesse fluxo, com cabeçalhos/colunas exatos, campos preenchidos e sem espaços nas
extremidades. Chaves repetidas, referências de sentido/relação ausentes, infinitivo não reconhecido e valores
fora do domínio suportado produzem erro. As linhas novas podem ser revisadas com auditoria de seus consumidores.

A seleção exige a árvore MACULA versionada e alinhada: oração V-ADV com verbo direto e grupo adverbial DetNP
de artigo/nome. Adjacência e coocorrência lexical sozinhas não autorizam destino. A interpretação decorre da
construção lexical auditada em BDB `j.dh.aa`, qal 1c; não de toda etiqueta adv ou de todo nome de lugar.

Somente com base verbal exatamente cair/descer, nome eira e artigo o/a/para a a construção é realizada em
conjunto: descer é selecionado antes da conjugação, e o artigo recebe a preposição da relação mais o artigo
feminino, `para a`. Eira e conjunção permanecem independentes. Qualquer lacuna, omissão ou valor personalizado
fora dessas guardas preserva o conjunto. Não se armazena `descer para a eira` nem suas formas flexionadas.

A entrada global 3381/qal=cair e suas passivas derivadas continuam intactas; a seleção de descer é por ocorrência.
Não se inferem gênero português de Ncbsa, sujeito humano, referente ou propósito da visita. Formas verbais
explícitas de descer, quando fornecidas, mantêm sua precedência normal; não foi necessário criar descer.yaml.

Verbo e artigo são alvos conjuntos reservados no lote, inclusive quando estáveis. C1 também reserva suas omissões
no lote final. Conflitos são erro antes das atribuições; dados/fonte/alinhamento inválidos impedem nova glosa e
saídas do livro. Tokens já importados e livros anteriores não sofrem rollback. Artefatos antigos não atestam
nova correção bem-sucedida. A aprovação final exige ganho perceptível em ação e destino, com três revisores.

## `verbs/`

Um arquivo por verbo da tradução (`dizer.yaml`), para as formas que fogem da regra. Sem arquivo, o verbo é conjugado
só pela regra geral. Crie-o com:

```
go run ./tools/biblia verb dizer ir
```

A estrutura segue as formas do verbo hebraico. O comentário ao lado de cada campo é o que a regra produz:

```yaml
imperative:
  2s: "dize" # diz
  2p: "" # dizei
participle_active: "" # dizendo
participle_passive:
  ms: "" # dito
```

- **Campo vazio ou ausente:** vale a forma equivalente, se preenchida; senão, a regra.
- **Equivalentes:** `perfect` e `wayyiqtol`; `imperfect` e `weqatal`; `cohortative` e `jussive`, na mesma pessoa.
- **Pessoas:** `1s` a `3p`; o gênero do hebraico é ignorado. No `participle_passive`, `ms`, `fs`, `mp` e `fp`, e basta
  o `ms`.
- **Texto literal:** o que for preenchido aparece como está, inclusive *que* e pronomes. Só os complementos são
  acrescentados (*dar à luz* usa `dar.yaml`).
- **Verbos pronominais** têm arquivo próprio (`levantar-se.yaml`).

`present` (3ª pessoa) não é uma forma hebraica: serve para o particípio depois do artigo (*o que vê*).

### `template`

O campo `template` indica outro verbo como base para o que estiver em branco:

```yaml
template: fazer # em satisfazer.yaml: fiz vira satisfiz
```

Os dois infinitivos têm um final em comum, e o que vem antes dele no verbo base é trocado pelo que vem antes dele no
verbo: *fazer* → *satisfazer* (*fez* → *satisfez*), *pedir* → *medir* (*peça* → *meça*). O que for preenchido no próprio
arquivo tem prioridade.

Rodar o comando de novo não apaga o preenchido. O `ser.yaml` é usado nos passivos.

## `words/`

Palavras usadas pela conjugação, mantidas fora do código.

| Arquivo | O que lista |
|---|---|
| `words/pronouns.tsv` | os pronomes reflexivos dos verbos pronominais, por pessoa |
| `words/particles.tsv` | *que* do subjuntivo e do relativo, e *ser* da passiva |

Nos `.tsv`, a primeira linha é a dos nomes das colunas.

## `booknames.tsv`

`code` é o código USFM do livro e `translated`, o nome que aparece no texto e no site. **Só os livros listados são
gerados**, na ordem das linhas. Sem nome, aparece o código.

`hebrew` é o nome tradicional em hebraico, e `academic`, `simple` e `phonetic`, as suas transliterações. São só para
consulta: não aparecem no texto gerado.

## `constants.tsv`

Textos da tradução que não vêm do original, como o rótulo "Capítulo" e os textos do site.
