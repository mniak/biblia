# Especificação linguística — ciclo 1

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_07-07.
- **Estado:** aprovação linguística local após implementação `ba61bd2` e leitura comparativa do resultado regenerado. C1-OBJ e C1-PAR aceitas; a aprovação não abrange a tradução completa dos versículos. Evidência e pendências no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_1_2026-12-29_07-07.md#validação-linguística-independente-após-ba61bd2).
- **Decisão:** duas regras, identificadas abaixo como **C1-OBJ** e **C1-PAR**.

## 1. Fontes e evidência

Foram lidos os documentos do projeto e do papel, os três pareceres do ciclo, os grafos e o levantamento arquitetural:

- [REVISOR_LEIGO](../reviews/REVISOR_LEIGO/cycle_1_2026-12-29_07-07.md): sobretudo L19, L20 e L24, além dos problemas de participantes e regência.
- [REVISOR_LETRAS](../reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md): R06, inventário de 4:1, 4:4 e 4:18–22; R01–R02 orientam o incremento pronominal adiado.
- [REVISOR_BILINGUE](../reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md): B01 e B03 fundamentam as regras escolhidas; B02, B05 e as ressalvas de fonte delimitam alternativas.
- [Grafos](../GRAPHS/cycle_1_2026-12-29_07-07.txt): documentam relações pessoais e locativas, sem fornecer dependências sintáticas automáticas.
- [ARQUITETO](../reviews/ARQUITETO/cycle_1_2026-12-29_07-07.md): documenta o contrato de preservação, os dados disponíveis e os riscos das heurísticas removidas.

Também foram examinados `pipeline.Gloss`, a classificação dos tokens, `bible.Segment`, `pipeline.Assemble`, `tables/README.md` e o diff de `424185f`.

Na fase de especificação, uma conferência somente de leitura nos dois TSVs de Rute confirmou a seguinte baseline:

| Grupo na fonte | Quantidade | Tradução do segmento na baseline |
|---|---:|---|
| Hebraico, lema `853`, morfologia `To` | 32 | `com` em todos |
| Hebraico, lema `854`, morfologia `To` | 1 | `com` |
| Hebraico, lema `854`, morfologia `R` | 7 | `com` em todos |
| Hebraico, lema `1886j`, morfologia `Sh` | 3 | `para` em todos; hospedeiro imperativo na mesma palavra |
| Hebraico, lema `1886c`, morfologia `Sd` | 2 | `para` em ambos |

São contagens de segmentos e de suas realizações, não contagens de versículos corrigidos. Não houve build nesta fase.

## 2. Prioridade e comparação com a proposta pronominal

**C1-OBJ tem prioridade principal:** elimina uma relação de companhia indevidamente introduzida em 32 segmentos, incluindo os nove marcadores da genealogia de 4:18–22. O diagnóstico combina identidade lexical e função morfológica. Não requer escolher outra tradução para o verbo ou resolver o referente de um pronome.

**C1-PAR completa o pacote:** elimina três realizações espaciais de um sufixo paragógico, com contraste explícito frente a `Sd` e à preposição independente de 4:4. Seu alcance é pequeno, inteiramente verificável na amostra.

A proposta preliminar de complemento pessoal após preposição e posse nominal continua linguisticamente importante. Contudo, exige classificar hospedeiros e decidir formas portuguesas, contrações e tratamento pessoal. O recorte nominal de terceira pessoa é mais simples, mas ainda amplia a substituição de escolhas preenchidas e requer critérios para nomes, particípios e infinitivos. As duas regras selecionadas têm evidência mais fechada e não precisam dessas decisões.

B05, proibição com אַל e jussivo, fica para o incremento seguinte: a forma verbal explícita e a partícula acrescentada automaticamente precisam ser distinguíveis. Cortar um prefixo textual `que` pode apagar uma escolha preenchida. A seleção de apenas duas regras permite verificar o novo limite de preservação antes de ampliar as transformações.

## 3. Contrato de preservação e precedência

O contrato atual de `tables/README.md` preserva o preenchimento, exceto conjugação verbal. **Este ciclo autoriza uma mudança deliberada e estritamente enumerada nesse contrato:** nos segmentos reconhecidos por C1-OBJ e C1-PAR, a realização gramatical portuguesa nula prevalece sobre a tradução preenchida.

Ordem de decisão exigida:

1. Verificar idioma e todos os requisitos estruturais da regra usando os tokens da fonte.
2. Se uma das duas regras for satisfeita, realizar aquele segmento sem palavra portuguesa, inclusive quando o glossário trouxer `com`, `para` ou outro texto não vazio. A regra não depende da grafia portuguesa existente.
3. Se o segmento elegível já tiver omissão explícita `-`, manter essa omissão. Se estiver sem tradução, produzir omissão gramatical explícita; não deixá-lo como lacuna transliterável.
4. Se nenhum reconhecimento for completo, seguir integralmente o comportamento anterior do pipeline, inclusive traduções preenchidas, omissões, lacunas e conjugação. Morfologia desconhecida, idioma ausente ou contexto inválido não autorizam uma tentativa aproximada.

O limite é **a realização do próprio marcador gramatical identificado**. Nenhuma palavra do hospedeiro, complemento, nome, verbo ou sufixo pessoal recebe substituição por essas regras. Mesmo um preenchimento editorial não vazio no marcador elegível fica subordinado à exceção aqui autorizada; isso deve estar documentado, e não apresentado como preservação literal irrestrita.

Os arquivos de glossário e as tabelas de verbos não são editados. Não são necessárias novas tabelas linguísticas para este pacote. Na implementação, a documentação de montagem em `tables/README.md` deverá declarar essas duas exceções, sem sugerir reintrodução de concordância geral.

## 4. Separação entre análise da fonte e realização portuguesa

### Informação da fonte

- `853/To` identifica, no recorte hebraico reconhecido, um marcador de objeto; não introduz companhia.
- `1886j/Sh` ligado a imperativo identifica extensão paragógica; não é marcador espacial `Sd`.
- Idioma, lema, morfologia, referência, texto original e pausas continuam disponíveis nos estágios pertinentes. A análise não pode ser inferida procurando palavras portuguesas na saída montada.

### Realização portuguesa

Os dois marcadores reconhecidos recebem realização lexical nula. Esta é a política desta tradução em português, não uma afirmação de que toda língua de destino deve omiti-los.

A informação original permanece no segmento. Preservar `To` não equivale a fornecer uma árvore sintática ou a resolver a extensão completa do objeto. As regras não criam agentes, pacientes, destinos ou vínculos de parentesco adicionais.

O ARQUITETO deve manter o reconhecimento dependente do hebraico distinto da política de realização portuguesa, respeitando a localização do comportamento português em `tools/biblia/portuguese`. A localização concreta das interfaces pertence ao design.

## 5. C1-OBJ — marcador de objeto com realização nula

### Reconhecimento obrigatório

Conjunção exata de:

- idioma hebraico explicitamente identificado no token (`H` na fonte atual);
- lema `853`;
- morfologia `To`.

Não é suficiente ter apenas a escrita אֵת, apenas `To`, apenas o lema ou a tradução `com`. A regra independe de livro, capítulo, versículo, nome próprio, tradução do verbo ou posição na frase.

### Efeito

Somente o marcador recebe omissão explícita na realização portuguesa. Os demais segmentos conservam sua tradução e sua ordem. Um eventual sufixo ligado ao marcador continua representado e segue o comportamento anterior; esta regra não o converte em objeto clítico nem em possessivo.

### Exemplos positivos

| Âncora de validação | Efeito local esperado |
|---|---|
| `RUT.1.6.14.1` | O `com` entre o verbo e `povo dele` deixa de ser emitido por esse marcador. A escolha lexical `castigou` continua pendente. |
| `RUT.2.9.9.1` | O marcador deixa de introduzir `com o menino`. Concordância e regência final do verbo não estão resolvidas pelo apagamento. |
| `RUT.3.14.11.1` | O reconhecimento do vizinho deixa de ganhar companhia a partir desse marcador. A oração temporal continua pendente. |
| `RUT.4.18.6.1` | `gerou com Hetsṙon` passa localmente a `gerou Hetsṙon`, preservada a apresentação do nome. |
| Genealogia de 4:18–22 | Os nove `853/To` deixam de emitir `com`; os nomes e os verbos permanecem na mesma sequência. |

Os exemplos são âncoras de avaliação, nunca condições de execução nem frases a copiar para o programa.

### Contraexemplos e abstenções

- `854/R`, inclusive companhia em 1:10 e 1:18: conservar `com`; os pronomes inadequados não autorizam apagá-lo.
- `RUT.4.5.8.3`, **854/To**: conservar o comportamento anterior. A construção com מִן e אֵת tem valor de procedência documentado no parecer; a etiqueta `To` isolada não autoriza C1-OBJ. Preservar `e de com` neste ciclo não significa aprovar a formulação.
- `853` com morfologia diferente de `To`, ou `To` com outro lema: abster-se.
- Qualquer `com` de outra origem, inclusive conteúdo de uma locução preenchida: conservar.
- Tokens aramaicos, gregos ou de idioma não identificado: nenhuma aplicação destas regras hebraicas.

## 6. C1-PAR — extensão paragógica do imperativo

### Reconhecimento obrigatório

Conjunção de:

- token hebraico, lema `1886j`, morfologia exatamente `Sh`;
- segmento imediatamente anterior na mesma palavra original identificado como verbo hebraico no imperativo;
- limites de livro, capítulo, versículo e palavra coincidentes, com sequência de segmentos válida.

O modo imperativo é o valor morfológico reconhecido pelo esquema da fonte, por exemplo `Vqv2ms` e `Vhv2ms`. Não se reconhece o hospedeiro por sua tradução, pela ocorrência avulsa da letra `v` ou por uma lista de verbos de Rute. Prefixos anteriores ao verbo na mesma palavra não impedem o reconhecimento. Na ausência de hospedeiro inequívoco, preservar o comportamento anterior.

### Domínio morfológico fechado do hospedeiro — decisão para o design

O reconhecimento do imperativo em C1-PAR exige **exatamente seis bytes ASCII**, sensíveis a maiúsculas, com a estrutura inteira:

`V` + tronco conhecido + `v` + uma das terminações `2ms`, `2fs`, `2mp`, `2fp`.

O conjunto fechado de letras de tronco neste ciclo é:

`q N p P h H t Q o O r m M k K i l L f D j u c v z`

Esse conjunto corresponde ao inventário hebraico de `hebrewStems` em `tools/biblia/pipeline/class.go`. A letra de tronco não é um lema verbal. **Adotar validação estrutural para todas essas letras, sem uma matriz adicional de combinações tronco/modo.** Não restringir aos troncos `q` e `h` dos exemplos de Rute nem aos troncos encontrados em uma amostra. A etiqueta da fonte é a evidência do modo; esta regra não pretende validar o paradigma linguístico completo de cada tronco.

**Não admitir gênero comum:** `2cs` e `2cp` causam abstenção neste ciclo. Também rejeitar pessoa diferente de `2`, gênero diferente de `m/f`, número diferente de `s/p`, tronco desconhecido, códigos truncados, caracteres extras, prefixo de idioma dentro de `Morph`, espaços ou correspondência apenas parcial. Não normalizar um código rejeitado para torná-lo elegível. O idioma `H` continua sendo exigido separadamente para hospedeiro e sufixo.

A conferência integral da fonte local `assets/macula-hebrew/macula-hebrew.tsv`, selecionando registros `lang=H` cujo código começa por verbo e tem `v` na posição de modo, encontrou 4.273 registros: 2.319 `2ms`, 314 `2fs`, 1.614 `2mp` e 26 `2fp`. Nenhum trouxe `2cs/2cp`. Foram encontrados inclusive `VHv2ms` e `VHv2mp`; portanto, não excluir troncos apenas por uma expectativa geral sobre voz passiva. Essa contagem documenta as etiquetas da fonte, não uma auditoria linguística de todas as ocorrências nem prova de impossibilidade universal de gênero comum.

O recorte conservador é rejeitar códigos fora desse domínio explícito e exigir adicionalmente `1886j/Sh` e o vínculo intrapalavra já definido. Eventual ampliação para gênero comum ou revisão do inventário de troncos exige nova decisão documentada; não pode decorrer silenciosamente da permissividade do conjugador português.

Controles executáveis do hospedeiro, supondo satisfeitos os demais requisitos de C1-PAR:

- aceitar `Vqv2ms`, `Vhv2ms`, `VNv2fs`, `Vqv2fp`, `VHv2mp` e `Vvv2ms`;
- `Vvv2ms` é um controle estrutural: o primeiro `v` identifica o tronco e o segundo, o modo; não se afirma que esse código específico esteja atestado na fonte;
- rejeitar `Vqv2cs`, `Vqv2cp`, `Vqv3ms`, `Vqv2md`, `Vxv2ms`, `Vvp2ms`, `Vqv2m`, `Vqv2msx` e `HVqv2ms`;
- cobrir as quatro terminações permitidas e todo o conjunto de troncos, distinguindo aceitação estrutural de atestação no corpus. Não exigir uma lista de lemas ou versículos.

### Efeito e exemplos

Somente `Sh` recebe omissão explícita. O verbo continua traduzido/conjugado pelo mecanismo vigente.

- `RUT.4.1.13.2` e `RUT.4.1.14.2`: `parte para vive para aqui` perde os dois `para` de `Sh`, resultando localmente em `parte vive aqui`. A escolha `viver` e a delimitação dos comandos continuam pendentes.
- `RUT.4.4.18.2`: `conta para para meu` perde somente o primeiro `para`, proveniente de `Sh`, resultando em `conta para meu`. O לְ seguinte mantém sua realização, e `meu` continua pendência pronominal.

### Contraexemplos e abstenções

- `1886c/Sd` em 2:10, ligado ao nome de terra/chão: conservar sua realização atual. Há relação direcional que necessita composição própria.
- `1886c/Sd` em 1:7, ligado ao advérbio: conservar sua realização atual; a leitura locativa contextual não o transforma em `Sh`.
- `1886j/Sh` sem verbo imperativo imediatamente anterior na mesma palavra: abster-se, inclusive se o imperativo estiver no fim da palavra ou do versículo anterior.
- `Sh` com lema divergente, código verbal desconhecido ou idioma incompatível: abster-se.
- Preposição לְ, partículas interrogativas e outras ocorrências da letra ה: conservar.

## 7. Rastreabilidade e limites técnicos exigidos

- Nenhum token ou segmento pode ser removido da sequência intermediária. `Ref`, `Lemma`, `Morph`, `Text` e `Pause` permanecem inalterados; o reconhecimento não reescreve a análise importada.
- Usar omissão explícita, equivalente ao `-` já reconhecido pelo montador, nunca `""` como substituto da omissão. Campo vazio significa lacuna e acionaria transliteração.
- Aplicar a decisão antes da montagem textual, enquanto existem identidade do token e idioma. Não usar substituição textual de `com`, `para` ou de trechos completos no texto final.
- A referência completa deve permitir localizar cada omissão no intermediário e atribuí-la a C1-OBJ ou C1-PAR no relatório de validação. Este ciclo não exige um novo sistema genérico de dependências ou um novo formato de persistência.
- O reconhecimento usa somente a fonte, sem depender de efeitos de outra regra. C1-OBJ e C1-PAR são disjuntas; repetição da realização não deve produzir alterações adicionais.
- **Decisão sobre pausas, esclarecida após consulta do DESENVOLVEDOR/ARQUITETO:** preservar `Pause` integralmente no intermediário e manter o comportamento de omissão já existente no montador. Ao finalizar uma palavra com pausa, o montador anexa `;` ao último texto disponível no versículo, quando houver. Se a palavra for inteiramente omitida no início do versículo e não houver texto ao qual anexar a pausa, não emitir pontuação isolada nem transferir a pausa para texto futuro. O metadado permanece preservado mesmo sem sinal visível. A política vigente de encerramento do versículo, inclusive a substituição de `;` final por ponto, continua aplicável. Este requisito não exige nova política de pontuação.

## 8. Critérios de aceitação

### Casos controlados de generalidade e preservação

O responsável pela implementação deve verificar:

1. Os mesmos requisitos produzem o mesmo efeito sob referências de outro livro e com outros verbos, nomes e traduções preenchidas. As referências de Rute são dados de avaliação, não chaves da regra.
2. Tradução preenchida arbitrária, tradução vazia e omissão explícita nos marcadores elegíveis seguem a precedência da seção 3.
3. Os pares `853/To` versus `854/To` e `854/R`, e `1886j/Sh` versus `1886c/Sd`, mantêm comportamentos distintos.
4. C1-PAR não atravessa fronteiras de palavra, versículo, capítulo ou livro, nem aceita hospedeiro não imperativo ou morfologia fora do domínio fechado da seção 6. Verificar explicitamente a rejeição de `2cs/2cp` e a validação estrutural das letras de tronco conhecidas, sem matriz adicional tronco/modo.
5. Sufixos pessoais, conteúdo lexical, locuções preenchidas, formas verbais explícitas e lacunas não elegíveis continuam seguindo o comportamento anterior. Incluir palavras portuguesas `com` e `para` em traduções não elegíveis como controles negativos.
6. Idioma diferente ou ausente não ativa as regras. Preservar metadados, contagem de segmentos e idempotência. Para `Pause=true` em marcador omitido, verificar dois controles: havendo texto precedente no versículo, a pausa segue a montagem vigente; sem texto disponível no início do versículo, não aparece pontuação isolada nem pausa deslocada para texto futuro. Em ambos os casos, `Pause` permanece intacto no intermediário. Respeitar também a política vigente de pontuação final.
7. O montador não translitera os marcadores omitidos, não cria palavras vazias nem espaços espúrios e utiliza o mesmo resultado nas saídas de texto, debug e demais formatos compartilhados.

### Comparação obrigatória com o corpus regenerado

Após a implementação, executar os testes pertinentes e regenerar pelo comando do projeto, `go run ./tools/biblia build`, a partir da raiz. A validação deverá comparar a mesma entrada e os mesmos preenchimentos, registrando qualquer divergência de baseline antes de interpretar números.

Para a amostra atual de Rute:

| Critério | Resultado exigido |
|---|---|
| C1-OBJ | 32 segmentos antes realizados como `com` passam a omissão explícita. |
| C1-PAR | 3 segmentos antes realizados como `para` passam a omissão explícita. |
| Proteção de `854` | Os 7 segmentos `854/R` e o único `854/To` conservam suas realizações. |
| Proteção de `Sd` | Os 2 segmentos `1886c/Sd` conservam suas realizações. |
| Proteção do לְ em 4:4 | A preposição depois da palavra com `Sh` continua emitindo seu `para`. |
| Limite de alteração | Exatamente 35 campos `Translation` mudam em `2-glossed/RUT.tsv`; todos os demais campos e segmentos permanecem iguais. |
| Integridade | Os 2.041 segmentos permanecem representados; arquivos de glossário e tabelas de verbos não mudam. |
| Genealogia | Os nove marcadores deixam de produzir companhia entre `gerou` e o descendente; nomes e verbos permanecem. |

A comparação da saída montada deve explicar cada diferença por uma dessas omissões e pelos efeitos normais de montagem, como capitalização inicial. Versículos sem marcador elegível permanecem iguais. Não basta procurar a ausência de uma sequência defeituosa: os controles negativos e a correspondência entre segmento e efeito são obrigatórios.

O montador atual conta `-` como traduzido. Como todos os 35 segmentos já tinham preenchimento, o total e o percentual de cobertura de Rute devem permanecer iguais. Essa estabilidade não significa ausência de ganho, e cobertura não mede fidelidade.

O relatório posterior deve listar acertos e regressões por regra e ancorar os exemplos no texto regenerado. O sucesso será **local**: remoção das relações acrescentadas por esses marcadores. Não declarar os versículos completos ou o livro linguisticamente aprovados.

## 9. Adiamentos explícitos

- B02 e grafos: complementos pessoais, posse nominal, pronomes independentes, sujeitos e objetos de infinitivo. Retomar com política de tratamento e hospedeiro demonstrável.
- B05: proibições e jussivos, distinguindo material acrescentado pelo conjugador de formas verbais preenchidas.
- B04: interrogativos e pontuação de falas, após delimitação de oração; `Ti` isolado não determina alcance.
- `Sd`: composição locativa/direcional em 1:7 e 2:10, sem apagamento global.
- `854/To` em 4:5: análise da construção preposicional e jurídica, incluindo ressalvas textuais; nenhum remapeamento automático de lema ou etiqueta.
- Concordância nominal, numerais, construtos, particípios, passivas do nifal, modalidade e gênero discursivo: exigem decisões próprias, sem restaurar as heurísticas removidas em `424185f`.
- Problemas lexicais, lacunas, nomes e unidades de medida permanecem registrados nos pareceres. Não são corrigidos por preenchimento de glossário, tabelas verbais ou frases particulares neste ciclo.

## 10. Encaminhamento ao ARQUITETO

Este documento toma a decisão linguística de escopo e precedência. O levantamento arquitetural recebido é anterior a ela e não constitui anuência a um design específico. O ARQUITETO deve confirmar a viabilidade das duas regras, a disponibilidade do idioma e dos limites de palavra no ponto escolhido e o mecanismo de omissão rastreável. Qualquer redução de condições, ampliação de escopo ou inviabilidade deve voltar ao LINGUISTA_ESPECIFICADOR para decisão registrada antes da implementação.

A comparação posterior foi registrada em `docs/reviews/LINGUISTA_ESPECIFICADOR/cycle_1_2026-12-29_07-07.md`: as duas regras receberam aprovação linguística local, com exatamente 35 omissões previstas, controles preservados e pendências sintáticas e lexicais explicitadas. A evidência de corpus não substitui os controles sintéticos de generalidade e fronteiras da seção 8.
