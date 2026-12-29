# Backlog consolidado de capacidades linguísticas

## Uso e responsabilidade

Este arquivo é o estado operacional das capacidades e problemas conhecidos. A coordenação o mantém; o especificador
confirma decisões linguísticas e fundamenta baixas nos pareceres. Os relatórios vinculados preservam evidências,
proveniência, exemplos e contraexemplos. Não copiar seus inventários inteiros para cada ciclo.

**Consolidação inicial:** acervo dos ciclos 1–9, até a publicação do programa `22e3bcc`. Feita por leitura dos registros,
sem nova revisão integral do texto, execução de testes ou auditoria linguística. Os limites de cada parecer permanecem.
Contagens antigas são observações na base indicada, não estimativas automaticamente válidas para outra proposta.
Restrições antigas de não editar dados descrevem o protocolo daquela execução; o plano atual autoriza sua revisão.

Estados: **aberto** (diagnóstico, faltam decisões), **parcial** (recortes validados, capacidade incompleta),
**selecionado**, **em implementação**, **em validação**, **validado** (somente domínio declarado), **bloqueado**
(hipótese específica sem evidência suficiente). Nenhuma capacidade está selecionada por esta consolidação.

Cada entrada conserva ID, impacto/alcance conhecido, estado, evidências, decisões, lacunas e dependências.
Registrar responsável e ciclo ao selecionar. IDs não são renumerados; subdivisões futuras devem ligar ao ID de origem.
Atualizar a mesma entrada após validação, sem criar um problema duplicado a cada nova menção.

Para selecionar, registrar capacidade/recorte, ciclo e responsável, estimativa de alcance/custo, evidências ainda
aplicáveis e somente as lacunas que exigem trabalho novo. Para marcar um recorte como validado, vincular a geração,
os pareceres pertinentes e a síntese que comprovam seus critérios. Itens não escolhidos mantêm estado e links;
um diagnóstico não fica obsoleto por não ter sido implementado. Nova evidência que conteste uma baixa reabre apenas
o domínio afetado, com motivo e verificação necessários registrados.

### Quando reavaliar

A base de cada evidência é o commit/recurso/hash documentado no link. Conferir sua aplicabilidade antes do uso.
Mudança de fonte, consumidor compartilhado, regra, contexto interpretativo ou contraexemplo pode exigir revalidação
do recorte correspondente. Anotar o gatilho e a verificação necessária; não presumir invalidação global nem aprovação
por ausência de diff. Conclusões de domínios não afetados e seus controles permanecem reaproveitáveis.

As prioridades abaixo são de impacto histórico. A próxima seleção precisa estimar alcance atual, esforço e retorno
da capacidade em escala; nenhum exemplo isolado constitui escopo aprovado.

### Porte verificado — C10, 2026-12-29_11-41

Base operacional `87a11f7`; implementação textual `d56cdf4`, validação `95ce65f`.
[Escopo e critério de aborto do piloto](cycles/cycle_10.md). **Aplicabilidade documental confirmada com baixas
delimitadas**, não nova aprovação integral de Rute. Nesta verificação só este backlog foi editado.

- **Método mecânico:** diff Git desde ambas as bases, hashes SHA-256 dos artefatos existentes, comparação dos
  manifestos C1–C9 com `gen/intermediate/2-glossed/RUT.tsv` e buscas de trechos no debug. Desde `d56cdf4` só há
  mudanças documentais; `tools/`, `tables/`, fontes versionadas e dependências não têm delta até esta conferência.
  As cinco tabelas novas de C9 coincidem com os hashes da [validação C9](cycles/cycle_9_resumption_validation.md).
  Não houve build, testes de código, reconstrução de temporários ou nova auditoria linguística da fonte.
- **Julgamento semântico:** reutilizado dos pareceres vinculados, com seus limites originais. Igualdade de bytes
  permite transportar a evidência daquele texto, não certificar sua correção nem ampliar a amostra bilíngue C1.
  Buscas positivas abaixo confirmam persistência de exemplos; não medem todos os erros de uma capacidade.
- **Resultado focal C1–C9:** conferidos 106 campos dos manifestos, sem divergência: C1 35 omissões (32 + 3), C2 3,
  C3 28, C4 9, C5 3, C6 16, C7 4 (dois pares), C8 4, C9 4. Essa soma é de campos, não de ganhos semânticos.
  O debug é exatamente o validado em C9; os exemplos antigos corrigidos deixam de ser pendências atuais.

| Artefato conferido | SHA-256 atual | Base de comparação |
|---|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` | C1–C8; C9 registra igualdade |
| `gen/intermediate/2-glossed/RUT.tsv` | `526727f524d9f630c9b2bce6b0b56f29a04b1201192ffe6d8e621d37c4a39ece` | C9 |
| `gen/output/debug/RUT.md` | `f42d32b54981026120e5f7cf1b65099ce386543b2d3fba8f846da32c511b3965` | C9 |
| `assets/macula-hebrew/macula-hebrew.tsv` | `965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124` | [C2](cycles/cycle_2_validation.md) |
| MACULA `WLC/lowfat/08-Rut-003-lowfat.xml` | `587de0cdcfd3f20c95411d37e6b700370be4081922cb1f492af1892433a63833` | C9, revisão `47db250bd55d0d8577f2a94fba114ef16c35b23c` |
| `assets/wlc-uxlc/Tanach/Ruth.xml` | `18a0cf4f988e9cac74661acfbf6da7787fe32a580f29b06c7bb216eeaec60be7` | Igual ao blob em `d56cdf4` |
| `assets/hebrew-lexicon/HebrewStrong.xml` | `a628f4f89f8bdaf2483fd3faf1abc8653cc6717758dfc9f24beb7571d9bdd0c4` | Submódulo limpo, mesma revisão `21c9add13bc727d3a951361778e97e3ff7afd1ce` da base |

**Vocabulário de validade**, distinto do estado de implementação: **reutilizável** = premissas preservadas no
domínio documentado; **parcial** = achado composto com baixas e resíduos; **obsoleta** = descrição anterior de
exemplo já corrigido; **necessita revalidação** = extensão, alcance ou decisão ainda não demonstrados. Nenhuma CAP
inteira ficou obsoleta. Contagens externas e contraexemplos das auditorias C9 são evidência histórica reutilizada,
não nova contagem nem nova consulta dos recursos externos.

### Índice de proveniência, sem perda de achados

Origens estáveis: [R = LETRAS C1](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
[B = BILINGUE C1](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
[L = LEIGO C1](reviews/REVISOR_LEIGO/cycle_1_2026-12-29_07-07.md). Números de destino abaixo significam CAP-001–010.
Cada origem permanece inteira no link; o mapeamento inclui capacidades complementares, sem transformar dúvidas
leigas em diagnósticos da fonte. Baixas se aplicam só aos recortes explicitados nas entradas, nunca à origem inteira.

| Origens | CAPs de destino |
|---|---|
| R01 / R02 / R03 / R04 | 001 / 001,002 / 001,002,003 / 002,008 |
| R05 / R06 / R07 | 002,007 / 001,004,007,010 / 001 |
| R08 / R09 / R10 / R11 | 003 / 003,004 / 003,004 / 001,003 |
| R12 / R13 / R14 | 003,006 / 001,003,007 / 002,003,005 |
| R15 / R16 / R17 | 005,007 / 006 / 001,005,006,009 |
| R18 / R19 / R20 | 004 / 008 / 009 |
| B01 / B02 / B03 / B04 | 010 / 001,002,003 / 007,010 / 006 |
| B05 / B06 / B07 / B08 | 003 / 001,002,008 / 002,003 / 001,002,003 |
| B09 / B10 / B11 / B12 | 003,004 / 003,004 / 003,006 / 005,007,008 |
| L01 / L02 / L03 / L04 / L05 | 001,002,005,006 / 001,002,003 / 006 / 009 / 009 |
| L06 / L07 / L08 | 001,002,003,004,007,008 / 004,006,007,010 / 001,002,003,004,006,008,009 |
| L09 / L10 / L11 | 001,003,004,005,006,007 / 001,002,004,005,006,009 / 001,002,003,004,005,006 |
| L12 / L13 / L14 | 001,002,003,004,006,007 / 001,002,004,007,008,009 / 001,003,004,005,007,008,010 |
| L15 / L16 / L17 | 001,002,003,004,005,006 / 001,002,003,004,006,007,010 / 001,002,003,004,006,008 |
| L18 / L19 / L20 | 001,002,003,004,006,007,008,010 / 002,004,007,010 / 001,002,003,004,006,007,010 |
| L21 / L22 / L23 / L24 | 001,003,004,005,006,008,010 / 001,002,003,004,008,010 / 001,002,003,004,008,009 / 002,009,010 |

Cobertura: R01–R20, B01–B12 e L01–L24 (56 IDs). Os inventários por versículo de R e as seções sem ID de B
(desvios lexicais → CAP-004; incertezas/controles → CAP-001/002/003/005/008/009/010) permanecem vinculados,
inclusive questões não selecionadas. Os pareceres posteriores refinam esses destinos; não apagam a proveniência.

## Índice operacional

| ID | Capacidade | Estado | Impacto conhecido | Próxima lacuna, sem repetir diagnóstico |
|---|---|---|---|---|
| CAP-001 | Pronomes por função e tratamento pessoal | Parcial | Participantes, posse e objetos ao longo do livro | Inventário residual por função/pessoa; política de tratamento e objetos verbais |
| CAP-002 | Concordância e estrutura de grupos nominais | Aberto | Gênero, número e relações nominais recorrentes | Dados portugueses e relações de dependência para um pacote amplo |
| CAP-003 | Realização verbal contextual | Parcial | Proibições, modalidade, voz e predicação | Classes verbais ainda incorretas e efeitos das formas explícitas compartilhadas |
| CAP-004 | Seleção lexical e valência em lote | Parcial | Eventos, causa do retorno e desfecho | Selecionar conjunto de alto impacto; completar auditorias só onde faltam |
| CAP-005 | Relativas, conteúdo e participantes internos | Bloqueado no atalho geral | Objetos e participantes em 2:17–19 e outras construções | Evidência que distinga referente e retomada, além de adjacência ou padrão de árvore |
| CAP-006 | Discurso, perguntas e condições | Aberto | Conselho, promessas e negociação | Delimitação de orações/falas e critérios de modalidade |
| CAP-007 | Relações espaciais, regência e contrações | Parcial | Movimentos e complementos recorrentes | Classes além da combinação estreita validada em C9 |
| CAP-008 | Comparação, quantidade, distribuição e tempo | Aberto | Argumentos e quantidades importantes | Distinguir construções e dados cardinais/medidas sem inventar unidades |
| CAP-009 | Lacunas lexicais e apresentação de nomes | Aberto | Predicados e participantes sem tradução | Inventário atual distinguindo nomes e lacunas; política editorial |
| CAP-010 | Marcadores gramaticais sem realização lexical | Parcial | Companhia/direção indevidas em C1 | Preservar domínio validado; outra ampliação só com evidência nova |

## CAP-001 — Pronomes por função e tratamento pessoal

- **Evidência:** [LETRAS C1, R01/R02/R07/R17](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B02/B06/B08](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md).
- **Entregue:** recortes nominais de terceira pessoa C3; preposicionais C4; primeira pessoa C5/C6; comigo C7;
  em/entre C8. Evidências de alcance e limites: [C3](cycles/cycle_3_validation.md), [C4](cycles/cycle_4_validation.md),
  [C5](cycles/cycle_5_validation.md), [C6](cycles/cycle_6_validation.md), [C7](cycles/cycle_7_validation.md),
  [C8](cycles/cycle_8_validation.md). Não são um paradigma completo.
- **Decisões/controles:** hospedeiro nominal, preposicional e verbal não são intercambiáveis; sufixo de infinitivo
  pode ser sujeito. Gênero fonte não resolve sozinho referente discursivo. Ganhos formais C6/C8 mantêm riscos
  registrados de nomeação, pertencimento e leitura física/interior.
- **Falta:** delimitar capacidade residual de alcance amplo, tratamento pessoal e valência/realização de objetos;
  não gastar novo ciclo em cada preposição. Reutilizar inventários e grafos anteriores; recontar apenas domínios
  afetados pela nova seleção. Dependências: glossário de sufixos, regras de palavra, conjugação, contexto de fala.
- **Aceitação:** distinguir quem age, recebe ou possui; validar classes e riscos, não apenas formas pronominais isoladas.
- **Verificação C10 — parcial:** manifestos C3–C8 mantidos. São obsoletos como pendências `filho ela` (1:3,
  agora `filho dela`), `para dele` (2:4, `para ele`), `com meu` (1:8/11, `comigo`) e os `para meu` corrigidos
  por C5/C6. Persistem `restabeleceu eu` (1:21), `entre seu` (1:17), `amou seu`/`portou dele` (4:15).
  Revalidar semanticamente apenas o novo recorte; existência/nomeação/pertencimento C6 e os três `em mim` C8
  não receberam aprovação das orações completas. Tratamento e gênero discursivo continuam lacunas.

## CAP-002 — Concordância e grupos nominais

- **Evidência:** [LETRAS C1, R02–R05/R14](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B06/B07/B08](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md).
- **Diagnóstico reaproveitável:** `dois filho`, `o mulher`, `filha meu`, construtos nome–nome sem relação explícita.
  O exemplo `morte` demonstra que gênero hebraico não fornece gênero português; plurais de massa impedem flexão cega.
- **Falta:** fechar as lacunas do inventário focal C10 e as dependências, dados portugueses suficientes para uso em escala e política de
  número/gênero; avaliar junto artigos, nomes, modificadores e relações necessárias ao escopo. Não restaurar
  heurísticas removidas sem fundamento nem inferir concordância por proximidade.
- **Dependências/aceitação:** léxico nominal português, morfologia fonte e vínculos do grupo; clareza das relações e
  concordância em amostra de classes, preservando casos de massa, gênero divergente e possessores de outro gênero.
- **Verificação C10 — parcial:** persistem `dois filho dela` (1:3), `o mulher` (1:5) e `filha meu` (1:11);
  a posse `ela → dela` está baixada em C3, não a concordância nem os construtos. Premissas de gênero português
  versus fonte permanecem reutilizáveis. A manutenção do backlog não repetiu o inventário; a triagem independente
  abaixo acrescenta alcance estimado, ainda sem aprovação linguística do pacote.
- **Triagem C10 preservada:** [parecer focal](reviews/LINGUISTA_ESPECIFICADOR/cycle_10_2026-12-29_11-41.md) inventariou
  61 grupos potenciais em 40 versículos/29 lemas: 50 ajustes de gênero singular e 11 grupos com plural. Excluiu casos
  adequados, massas e equivalentes problemáticos; numerais e dependências entre palavras não foram creditados.
  Reutilizar essa distribuição e os controles, sem refazer a contagem enquanto tokens, equivalentes e regras relevantes
  forem os mesmos. Falta fechamento contextual de 15 amostras, dados do lote e solução dos resíduos externos.
- **Decisão da coordenação C10: piloto abortado antes do design.** O parecer recomendou GO condicionado, com estimativa
  restante de 7–11,5 horas (não tempo medido). A coordenação não considerou demonstrado retorno suficiente: predominam
  ajustes singulares e há risco explícito de manter `todo a cidade`/`retribuição sua inteiro`, sem ganho de compreensão
  confirmado. Isso não refuta a capacidade nem invalida o inventário; CAP-002 permanece aberta, não selecionada.
  Retomar exige reduzir custo ou demonstrar benefício coerente suficiente com as evidências preservadas. Não iniciar
  outra auditoria ampla para justificar a mesma proposta; a interrupção atende ao pedido explícito do usuário.

## CAP-003 — Realização verbal contextual

- **Evidência:** [LETRAS C1, R08–R13](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B09–B11](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [arquitetura C2](reviews/ARQUITETO/cycle_2_2026-12-29_07-21.md).
- **Entregue:** [C2](cycles/cycle_2_validation.md) suprimiu partícula automática em três proibições; quatro formas
  explícitas permaneceram. A proteção de dados daquele ciclo não é veto permanente à revisão dessas tabelas.
- **Falta:** pacote de classes verbais com modalidade, equivalentes explícitos, auxiliares e participantes auditados;
  distinguir particípio nominal/predicativo, infinitivo com sujeito e passiva válida de `foi ficada`.
- **Dependências/controles:** tabelas verbais compartilhadas e modelos, seleção contextual, voz fonte e valência
  portuguesa; C2 e desejos afirmativos são controles. A hipótese de 1:12–13 não deve virar notícia factual.
- **Aceitação:** o leitor recupera pedido, hipótese, estado ou ação pretendidos; formas naturais não reforçam evento falso.
- **Verificação C10 — parcial:** os três resultados C2 conferem (`toques`, `chameis`, `temas`); suas antigas
  partículas são baixas, não problemas abertos. Continuam `não que vás` (2:8), `não que sejas sabida` (3:3),
  `não que seja sabido` (3:14), `não que venhas` (3:17) e `foi ficada` (1:3/5). A extensão às formas explícitas,
  particípios e modalidade exige decisão própria; o novo fluxo autoriza rever os dados antes protegidos.

## CAP-004 — Seleção lexical e valência em lote

- **Seleção atual:** triagem C11, coordenação com REVISOR_BILINGUE. [Registro](cycles/cycle_11.md). Pergunta delimitada:
  quais eventos distorcidos podem ser corrigidos em lote por dados já suportados? Reusar evidências abaixo; separar
  entradas seguras de seleção contextual pendente. Não há autorização de um lote específico antes da triagem.

- **Evidência ampla:** [BILINGUE C1, desvios lexicais](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [LETRAS C1, R18](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [prioridades narrativas LEIGO C9](reviews/REVISOR_LEIGO/cycle_9_2026-12-29_09-19.md).
- **Auditoria reutilizável:** [BILINGUE C9](reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_09-19.md) conferiu 14
  ocorrências de ילד e duas de ירד em Rute, com contraexemplos externos; [ARQUITETO C9](reviews/ARQUITETO/cycle_9_2026-12-29_09-19.md)
  documentou lookup por tronco, passivas derivadas e locuções. Não repetir esse levantamento se suas bases permanecerem.
- **Entregue:** C9 validou somente a descida à eira em 3:3/6, ligada a CAP-007. Ganho local aprovado, retorno de
  automação insuficiente segundo a avaliação posterior do usuário; não classificar a capacidade lexical como concluída.
- **Lacunas conhecidas:** nascimento precisa de objeto em 4:15, modalidade em 1:12 e efeitos de troncos passivos;
  `dar à luz` global é refutado por usos paternos/metafóricos. Outros alvos históricos incluem castigo/provisão,
  viver/sentar, término/falha, nome preservado/cortado. Seus diagnósticos não equivalem a auditorias completas.
- **Dependências/aceitação:** lemas, sentidos, valência e consumidores diretos/indiretos. Selecionar conjunto relevante
  e completar apenas suas lacunas; reconhecer os acontecimentos e a causalidade sem trocar os participantes.
- **Verificação C10 — parcial:** `cairás/caiu o eira` (3:3/6) é descrição obsoleta; os quatro campos C9
  permanecem `descerás/desceu` + `para a`. Persistem `castigou` (1:6), `portou dele` (4:15) e `não será feito
  nome` (4:10). Auditoria C9 de criança/nascimento e seus contraexemplos é reutilizável na mesma base, mas não
  autoriza implementação sem resolver objeto, modalidade e consumidores passivos. Outros lemas não foram auditados de novo.

## CAP-005 — Relativas e conteúdo

- **Evidência:** [decisão C9](specifications/cycle_9.md), [auditoria técnica](reviews/ARQUITETO/cycle_9_2026-12-29_08-57.md)
  e [auditoria bilíngue](reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_08-57.md).
- **Já estabelecido:** 42 אשר e cinco pares diretos em Rute; `853 + 834 → o que` foi refutado. NUM 22:6 e EXO 33:19
  são controles pessoais; o padrão de árvore também não basta. RUT 2:19 tem retomada sem vínculo decisivo.
- **Bloqueio preciso:** falta de classificação suficiente do referente e de resolução validada dos vínculos
  necessários. Há sintaxe MACULA real; não repetir pesquisa para descobrir sua existência.
- **Retomada:** somente evidência nova sobre função interna/referente ou outro recorte demonstrado com contraexemplos.
  Comparar com os recursos e versões já auditados. A seleção lexical C9 e a proteção de conflitos C1 foram depois
  implementadas; limites técnicos antigos devem ser lidos junto ao [design da retomada](designs/cycle_9_resumption.md).
- **Aceitação:** distinguir produto, pessoa, ação e conteúdo sem reatribuir participantes. Esta hipótese bloqueada
  não bloqueia as demais capacidades nem autoriza repetir a mesma investigação sem pergunta nova.
- **Verificação C10 — reutilizável:** bloqueio e refutações C9 mantidos; nenhum delta reabre a hipótese.
  Saída atual ainda traz `viu sogra dela que colheu` (2:18) e `que fez com ele` (2:19). As antigas adições
  de `com` por 853/To e `com dele` estão baixadas em C1/C4; objeto/referente das relativas não estão resolvidos.
  Nova classificação sintática necessita evidência focal, não repetição da auditoria geral.

## CAP-006 — Discurso, perguntas e condições

- **Evidência:** [LETRAS C1, R12/R16/R17](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B04/B11](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [LETRAS C9](reviews/REVISOR_LETRAS/cycle_9_2026-12-29_09-19.md) e [LEIGO C9](reviews/REVISOR_LEIGO/cycle_9_2026-12-29_09-19.md).
- **Conhecido:** perguntas confundidas com condições, causa versus conteúdo, limites de falas e argumento
  hipotético; afetam conselho de Noomí e negociação. Atnah não é limite universal de oração.
- **Falta:** inventário de construções por modalidade e vínculos, convenção de discurso e recorte executável;
  não trocar todo כי ou pontuar todo versículo com Ti como pergunta. Dados fonte e ordem/contexto são dependências.
- **Aceitação:** distinguir interlocutores, condições, respostas e relação causal; proteger afirmações e citações.
- **Verificação C10 — reutilizável:** continuam `disseram se este Noomí` (1:19, sem interrogação),
  `porque escutou … porque castigou` (1:6) e a sequência hipotética de 1:12 com `fui`/`portei`.
  Fonte/tokens estáveis sustentam o porte dos diagnósticos B04/B11; segmentação e política de discurso ainda
  necessitam especificação. Correções pronominais não baixam esses problemas de modalidade/conteúdo.

## CAP-007 — Relações espaciais, regência e contrações

- **Evidência:** [LETRAS C1, R05/R06/R15](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B03/B12](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md).
- **Entregue:** [C9-DESCENT](cycles/cycle_9_resumption_validation.md), seleção auditada 3381/qal + 1637 com V-ADV/DetNP;
  dois versículos, quatro campos. Loader alinhado/versionado existe, mas não reconhece todo destino ou todo sentido.
- **Falta:** inventariar classes recorrentes de regência/destino e dados para cobertura ampla. Não contar os 307 qal
  globais como corrigidos. Contrações dependem da função; preservar sujeitos de infinitivo e não fundir por string.
- **Dependências/aceitação:** valência, grupos fonte, gênero português, loader e guardas; direção e participantes
  corretos em múltiplas classes. Reusar provas C9 de cache/alinhamento quando o código e o recurso não forem afetados.
- **Verificação C10 — parcial:** C9-DESCENT reutilizável, recurso/hash e tabelas conferidos; baixa restrita à
  eira em 3:3/6. Permanecem `solo para` (2:10), `veio o mulher o eira` (3:14) e `veio o cidade` (3:15).
  `Caiu` de 2:10 e `como cairá palavra` de 3:18 persistem como controles do escopo, não ambos como erros a trocar.
  Generalizar destino/regência necessita revalidação por classes; Sh já não é pendência aqui.

## CAP-008 — Comparação, quantidade, distribuição e tempo

- **Evidência:** [LETRAS C1, R04/R19](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B06/B12](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [decisão C8 sobre comparativo](specifications/cycle_8.md).
- **Conhecido:** cardinal/ordinal em 4:15, comparação de precedência em 3:12, distribuição em 1:8–9 e medidas
  sem unidade legível. `De mim` não resolve automaticamente uma comparação; não inventar unidade de cevada.
- **Falta:** domínio por construção e dados de quantificação com alcance inventariado. Dependências: léxico de
  numerais, grupos comparados e morfologia nominal. Aceitação: quantidades e termos comparados recuperáveis.
- **Verificação C10 — reutilizável:** `próximo de meu` (3:12), `de sétima filho` (4:15) e `meia dúzia cevada`
  (3:15) permanecem. A menção anterior a `de mim` é limite de uma solução possível, não ganho entregue em 3:12.
  Cardinal, distribuição e medida seguem pendentes; unidade e interpretação comparativa não são inferidas da busca.

## CAP-009 — Lacunas lexicais e apresentação de nomes

- **Evidência:** [LETRAS C1, R20](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md) e
  [LEIGO C1, L04/L05/L24](reviews/REVISOR_LEIGO/cycle_1_2026-12-29_07-07.md).
- **Conhecido:** transliterações ocupam posições de predicado ou participante; nomes também usam o destaque de
  debug. Distinção Salmá/Salmon exige evidência própria, não correção por aparência.
- **Falta:** inventário atual que separe nomes legítimos de lacunas prioritárias, revisão lexical em lote e política
  editorial de nomes. Dependências: glossário, fontes e transliteração. Aceitação: informação antes inacessível
  recuperada sem fabricar identidades nem confundir cobertura lexical com qualidade.
- **Verificação C10 — reutilizável:** `zakánti` (1:12) e a alternância `Salmá`/`Salmon` (4:20/21) continuam
  no mesmo debug. Não houve auditoria fonética ou de identidade. O efeito editorial das crases refere-se ao debug;
  não estender esse diagnóstico automaticamente a outros formatos. Inventário priorizado de lacunas ainda falta.

## CAP-010 — Marcadores gramaticais

- **Validado no recorte:** [C1](cycles/cycle_1_validation.md): 32 omissões 853/To e três Sh, com metadados e controles
  preservados. O marcador de objeto não introduz companhia; Sh não introduz direção.
- **Pendências:** 854/To em 4:5 e composição de Sd não estão resolvidos por C1. Não reabrir as omissões aprovadas
  a cada ciclo; mudanças no domínio/persistência/montagem ou contraexemplo novo justificam controles direcionados.
- **Dependências/aceitação:** lemas/morfologia, omissão explícita e pausas; nenhuma expansão por aparência gráfica.
- **Verificação C10 — parcial:** 32 registros 853/To e três Sh continuam com `translation=-`; os diagnósticos
  desses acréscimos (`gerou com`, `parte para vive para`, `conta para para`) são obsoletos como pendências.
  As nove ligações genealógicas não permanecem abertas por companhia; nomes/concordância seguem CAP-009/002.
  Resíduos conferidos: `RUT.4.5.8.3` (854/To) = `com`; `RUT.1.7.6.2` e `RUT.2.10.5.2` (Sd) = `para`.
  Reutilizar a baixa C1; qualquer extensão a esses resíduos necessita validação específica.

## Próxima seleção

Usar este índice e os links para comparar poucas capacidades por alcance atual, benefício e esforço. Ainda faltam
estimativas comparáveis de alcance para os pacotes amplos; obtê-las por inventário focal, não por nova leitura geral
dos 85 versículos. Registrar aqui o ID selecionado e, no ciclo, as lacunas exatas a investigar. Nenhuma ordem fixa
nem implementação é autorizada por esta consolidação documental.

**Decisão pendente C10:** esta migração não exige nova revisão integral e não demonstrou motivo para invalidar
globalmente o acervo. Também não demonstra que CAP-002 seja um ciclo rentável. A triagem independente deve fornecer
classe recorrente, benefício em múltiplos lemas/contextos e custo delimitado. Se só produzir microcorreção ou exigir
reinvestigação ampla, abortar o piloto antes de implementar, conforme pedido do usuário; não iniciar outro ciclo
automaticamente. Gaps de validade: alcance atual dos pacotes amplos, decisões semânticas ainda abertas e qualquer
recurso externo não reconferido além dos hashes/versões declarados acima.
