# Especificação linguística — ciclo 2

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_07-21.
- **Estado:** aprovação linguística local após implementação `ad14a61` e comparação independente do resultado regenerado com a baseline do ciclo 2. Três ganhos confirmados, quatro formas explícitas preservadas; evidência e limites no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_2_2026-12-29_07-21.md#validação-linguística-independente-após-ad14a61).
- **Pacote:** uma regra, **C2-NEG**, restrita à partícula volitiva acrescentada automaticamente.

## 1. Fundamento e escolha

Foram lidos os pareceres [LEIGO](../reviews/REVISOR_LEIGO/cycle_2_2026-12-29_07-21.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_2_2026-12-29_07-21.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_2_2026-12-29_07-21.md), os [GRAFOS](../GRAPHS/cycle_2_2026-12-29_07-21.txt) e o [levantamento ARQUITETO](../reviews/ARQUITETO/cycle_2_2026-12-29_07-21.md), além das instruções do projeto e do papel.

Escolho o incremento de **três ganhos**, preservando quatro formas explícitas. Há sete pares negativos na fonte, mas somente três recebem uma partícula inserida pela regra regular. Impedir essa inserção corrige a composição negativa sem reescrever formas preenchidas, escolher novo tratamento pessoal ou resolver dependências sintáticas amplas. Pronomes e relativas ficam adiados.

O objetivo é realizar localmente `não toques`, `não chameis` e `não temas`, conservando a pessoa, o número e o predicado atual. Pedido, proibição e encorajamento não equivalem necessariamente a coerção. A regra não transforma a orientação em afirmação de que um evento não aconteceu.

## 2. Reconhecimento da fonte: predicado fechado

Considerar exclusivamente o token verbal atual e seu antecessor imediato no vetor original, sem pular segmentos. Todos os requisitos abaixo são necessários:

1. Ambos têm idioma explicitamente `H`, sensível a maiúsculas. Idioma vazio, desconhecido, `A`, `G` ou `h` não é elegível; não usar fallback de idioma.
2. O antecessor tem lema exatamente `408` e morfologia exatamente `Tn`.
3. O verbo tem código inteiro de **seis bytes ASCII**, sensível a maiúsculas: `V` + tronco + `j` + pessoa + gênero + número.
4. Troncos admitidos: **`q N p P h H t Q o O r m M k K i l L f D j u c v z`**, o inventário hebraico atual. A validação é estrutural, sem matriz adicional tronco/modo e sem lista de lemas verbais.
5. Pessoa somente **`2` ou `3`**, gênero somente **`m` ou `f`**, número somente **`s` ou `p`**: terminações `2ms/2fs/2mp/2fp/3ms/3fs/3mp/3fp`. Primeira pessoa, gênero comum `c`, dual, campos extras ou truncados causam abstenção. Não converter coortativo ou imperfeito em jussivo.
6. Referências válidas com exatamente cinco partes `book.chapter.verse.word.segment`: livro não vazio; quatro componentes numéricos com apenas dígitos ASCII, valor positivo e conversão inteira sem erro. Sem sinais, espaços ou normalização corretiva. As três primeiras partes devem coincidir exatamente; o número da palavra verbal menos o da palavra negativa deve ser **1**. Ambos os segmentos devem ter índice numérico **1**.
7. A negação constitui palavra de um só segmento no vetor. O antecessor dela, se houver, não pode pertencer à mesma palavra; o sucessor já é o verbo na palavra seguinte. O verbo é o primeiro segmento da sua palavra: prefixos ou partículas entre negação e verbo impedem a regra. Sufixos posteriores ao verbo são permitidos e não são consumidos.
8. A negação não pode portar a pausa que o pipeline representa como `Pause=true`. Verificar pelo mesmo critério vigente de atnah da fonte; não criar novo analisador de acentos. Uma pausa no verbo não impede o reconhecimento e permanece intacta.

As palavras precisam ser distintas e consecutivas, diferentemente de C1-PAR. Não exigir nem proibir maqaf: ele não é o critério de vínculo. Não atravessar versículo, capítulo ou livro; não procurar um verbo mais adiante. Referência ou estrutura inconsistente implica comportamento anterior, sem reparação.

Este recorte cobre os sete pares atuais, todos com negação isolada e verbo no segmento 1 da palavra seguinte. É deliberadamente mais estreito que toda a sintaxe possível de אַל. Conferência integral somente de leitura no MACULA local encontrou jussivos hebraicos apenas com as oito terminações admitidas; isso apoia o recorte, sem provar impossibilidade universal de outros códigos ou validar todo paradigma de tronco.

## 3. Elegibilidade da realização portuguesa

Separar reconhecimento da fonte da decisão portuguesa. **Aplicar C2-NEG somente se a tradução efetiva do segmento negativo, obtida pelo lookup vigente, for exatamente `não`.** A comparação ocorre antes de capitalização e montagem, sem trim, conversão de caixa ou substituição textual.

| Tradução da negação | Decisão |
|---|---|
| Exatamente `não` | Pode ativar a política contextual, satisfeita a seção 2. |
| Ausente ou `""` | Abster-se; conservar lacuna e realização verbal anterior. |
| `-` | Abster-se; conservar omissão e realização verbal anterior. |
| Qualquer outro texto, inclusive `Não`, `nunca`, `de modo algum`, espaços extras ou locução | Abster-se; conservar integralmente o preenchimento e a realização verbal anterior. |

Não inserir uma negação substituta nem apagar, duplicar ou reescrever o segmento negativo. A exigência de `não` é uma guarda conservadora portuguesa para a composição efetivamente conhecida, não uma definição universal de negação. Expressões alternativas podem ser legítimas, mas exigem validação própria.

## 4. Precedência e efeito permitido

Com fonte e negação elegíveis, transmitir o contexto **antes** da realização do verbo. A única mudança autorizada é **não acrescentar a partícula configurada de subjuntivo no caminho de geração por regra**. Não cortar prefixos de texto pronto, mesmo que sejam `que `.

Precedência obrigatória:

1. Preservar lookup, omissões e lacunas do glossário. Texto verbal literal não reconhecido como infinitivo continua literal; `-` continua omitido. Não inventar um verbo para aplicar C2-NEG. Base infinitiva preenchida continua autorizando a conjugação prevista no contrato atual.
2. Formas verbais preenchidas têm prioridade absoluta: slot direto, fallback equivalente e forma derivada/herdada de `template`. Preservar suas partículas, pronomes e complemento conforme o comportamento vigente. Não forçar flexão regular ignorando irregulares; nenhum texto tabelado é reclassificado como partícula automática.
3. Somente quando o caminho vigente chega à geração regular, manter a flexão, pessoa/número, composição reflexiva e complemento, deixando de acrescentar a partícula de subjuntivo. Para um reflexivo regular, o resultado local deve poder ser `não te levantes`, sem perder o pronome ou introduzir ênclise imperativa.
4. Se a partícula configurada estiver vazia, não há mudança textual. Se for diferente de `que`, igualmente não a acrescentar no caminho automático elegível. Texto igual à partícula dentro de uma forma preenchida ou complemento permanece literal.

Sem contexto elegível, manter o comportamento anterior inteiro. A decisão é por ocorrência, sem mutar mapas, tabelas ou estado compartilhado. Jussivos afirmativos do mesmo verbo, chamadas posteriores, `Relative` e sugestões de `VerbTable` não herdam o contexto negativo.

**Não há nova exceção de reescrita de texto preenchido.** C1-OBJ/C1-PAR continuam com suas exceções próprias; elas não autorizam modificar formas verbais. Não preencher nem criar tabelas linguísticas, não alterar glossários ou YAMLs de verbos. Documentar o limite automático na ajuda documental de montagem/conjugação, sem prometer resolver todos os casos de `não que`.

## 5. Passiva e domínio de aplicação

**Incluir propagação do contexto ao auxiliar da passiva derivada.** A precedência é por componente:

- Tronco passivo vazio com qal utilizável: seguir a derivação já existente e transmitir o contexto ao auxiliar; impedir somente uma partícula que o auxiliar realmente geraria por regra.
- Auxiliar preenchido, inclusive por equivalência ou modelo: preservar integralmente. Portanto, os casos reais **3:3 e 3:14 permanecem iguais**.
- Particípio preenchido com auxiliar regular: a proteção do particípio não impede a mudança do acréscimo automático no auxiliar. Preservar particípio, concordância, complemento e ordem vigentes.
- Tronco passivo preenchido com infinitivo: aplicar o mesmo contrato de `Conjugate`, sem trocar de caminho para passiva derivada. Tronco preenchido com texto não infinitivo: preservar literal. Falta de base utilizável mantém o fallback anterior.

Isso é propagação composicional, não nova interpretação do nifal. Em 3:14, o alvo da orientação negativa é tornar conhecida a chegada, não a chegada. A terceira pessoa não se transforma em segunda; não se inventa conhecedor ou destinatário. Em configurações sintéticas com auxiliar regular, `não` + forma jussiva passiva é a realização escolhida neste ciclo; não reordenar para `que não`, nem alterar o conector de conteúdo hoje realizado como `porque`.

## 6. Manifesto esperado e controles reais

Baseline: artefatos aprovados ao final do ciclo 1, descritos e identificados por hashes no parecer BILINGUE do ciclo 2. Não usar a baseline anterior às 35 omissões C1.

| Únicos campos `translation` que devem mudar | Antes | Depois |
|---|---|---|
| `RUT.1.16.4.1` | `que toques` | `toques` |
| `RUT.1.20.4.1` | `que chameis` | `chameis` |
| `RUT.3.11.4.1` | `que temas` | `temas` |

Controles obrigatórios:

- **Quatro explícitos:** `RUT.2.8.9.1` (`que vás`), `RUT.3.3.11.1` (`que sejas sabida`), `RUT.3.14.15.1` (`que seja sabido`), `RUT.3.17.11.1` (`que venhas`) inteiramente preservados. Permanência do defeito é limite autorizado, não resultado aprovado de português.
- **Cinco jussivos afirmativos:** `RUT.1.8.11.1`, `RUT.2.12.4.2`, `RUT.2.19.9.1`, `RUT.3.4.1.2`, `RUT.4.12.1.2`, preservando suas realizações atuais, especialmente `que faça` em 1:8.
- **Outros padrões:** 408/Tn seguido de nome em 1:13; imperativo afirmativo `chamai` em 1:20; coortativos em 2:2; 3808/Tn + imperfeito em 2:8 e 2:15; infinitivo negativo em 2:9. Nenhum é remodelado por C2-NEG.
- **Ciclo 1:** preservar as 35 omissões, os sete `854/R`, o único `854/To`, os dois `Sd`, a preposição independente de 4:4 e os ganhos de 4:18–22, 4:13 e 4:16.
- **Relativas pendentes:** 2:17–19 e 3:4 permanecem idênticos; não inserir `o`, substituir כי ou recolocar `com`.

## 7. Verificação exigida

### Casos controlados

1. Positivos com outro livro e outros lemas, todas as oito terminações e troncos conhecidos; aceitar estruturalmente `Vqj2fs`, `VNj3ms`, `Vhj3fp`; rejeitar `Vqj1cs`, `Vqj2cs`, `Vqj3md`, `Vxj2ms`, `Vqv2ms`, `Vqi2fs`, códigos truncados/estendidos e prefixo de idioma em `Morph`.
2. Negativos alterando isoladamente idioma, lema 408, `Tn`, fronteiras, índices, adjacência, referência inválida, prefixo no verbo, segmento anterior na palavra negativa, palavra não consecutiva e pausa na negação. Mesmo código em palavras iguais não basta; maqaf não decide. Verificar sufixo verbal posterior preservado.
3. Cobrir todas as decisões de tradução negativa da seção 3. Comparar com o comportamento anterior, sem apagar escolhas explícitas.
4. Cobrir forma regular, literal não infinitiva, forma direta preenchida, equivalente, modelo, omissão e lacuna; pronome reflexivo e complemento contendo `que` permanecem. Testar partícula automática vazia e diversa.
5. Passiva com auxiliar regular e explícito, particípio regular e explícito, tronco preenchido e derivado: somente o componente automático pode mudar. Os testes sintéticos de auxiliar regular não autorizam remover tabelas reais de `ser`.
6. Intercalar contextos afirmativos e negativos do mesmo verbo e repetir chamadas: não alterar tabelas, sugestões gerais ou outras ocorrências. Preservar tokens, ordem, referências e pausas, inclusive pausa no verbo afetado. Nenhuma mudança no montador ou na política de pontuação é necessária.

### Corpus e aceitação linguística

Após testes pertinentes e build pelo responsável, comparar os 2.041 registros com baseline preservada: **exatamente três campos `translation` alterados**, conforme manifesto; **2.038 segmentos integralmente iguais**, todos os outros campos dos três afetados iguais, tokens e arquivos de tabelas intactos. Cobertura esperada **1.883/2.041**, inalterada. No debug: apenas **1:16, 1:20 e 3:11** mudam, por retirada do `que` automático; os outros **82 versículos** permanecem idênticos. Verificar consistência dos formatos compartilhados.

Reler os trechos, confirmando pedido/proibição/encorajamento, negação, pessoa e número; em 1:20, preservar o contraste com `chamai`. Não declarar resolvidos a acepção de `toques`, os complementos `em meu/para meu`, a predicação seguinte de 3:11 ou quaisquer dos quatro casos explícitos. Aprovação será local e dependerá do texto efetivamente regenerado, não apenas da contagem ou ausência da cadeia `não que`.

## 8. Adiamentos e encaminhamento

Adiar formas contextuais para os quatro casos explícitos, decisões de tratamento, pronomes, relativas nominais, conteúdo versus causa, concordância, léxico e pontuação. A ambiguidade de 2:18 entre produto colhido e conteúdo proposicional fica registrada como problema a investigar, sem regressão de fidelidade comprovada e sem ampliação deste pacote.

Os predicados e precedências acima estão decididos. Cabe ao ARQUITETO escolher o transporte de contexto antes da conjugação, separando análise hebraica, política portuguesa e composição; não é exigida proveniência persistida nem novo parser geral. Uma eventual impossibilidade técnica deve voltar ao especificador, sem flexibilização silenciosa das guardas. Publicação em outro repositório e hook de encerramento pertencem à coordenação, sem participação nesta regra linguística.

## 9. Resultado da validação

A comparação posterior confirmou o manifesto: somente os três campos e versículos previstos mudaram; os 2.038 demais segmentos, 82 demais versículos, metadados e controles examinados foram preservados. C2-NEG recebe aprovação linguística local, sem correção adicional solicitada neste pacote. Permanecem os quatro casos explícitos e as pendências da seção 8. A validação de corpus não substitui os testes sintéticos de generalidade, fronteiras e componentes passivos.
