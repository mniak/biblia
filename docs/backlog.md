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

## CAP-002 — Concordância e grupos nominais

- **Evidência:** [LETRAS C1, R02–R05/R14](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B06/B07/B08](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md).
- **Diagnóstico reaproveitável:** `dois filho`, `o mulher`, `filha meu`, construtos nome–nome sem relação explícita.
  O exemplo `morte` demonstra que gênero hebraico não fornece gênero português; plurais de massa impedem flexão cega.
- **Falta:** inventário por classe e dependências, dados portugueses suficientes para uso em escala e política de
  número/gênero; avaliar junto artigos, nomes, modificadores e relações necessárias ao escopo. Não restaurar
  heurísticas removidas sem fundamento nem inferir concordância por proximidade.
- **Dependências/aceitação:** léxico nominal português, morfologia fonte e vínculos do grupo; clareza das relações e
  concordância em amostra de classes, preservando casos de massa, gênero divergente e possessores de outro gênero.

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

## CAP-004 — Seleção lexical e valência em lote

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

## CAP-006 — Discurso, perguntas e condições

- **Evidência:** [LETRAS C1, R12/R16/R17](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B04/B11](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [LETRAS C9](reviews/REVISOR_LETRAS/cycle_9_2026-12-29_09-19.md) e [LEIGO C9](reviews/REVISOR_LEIGO/cycle_9_2026-12-29_09-19.md).
- **Conhecido:** perguntas confundidas com condições, causa versus conteúdo, limites de falas e argumento
  hipotético; afetam conselho de Noomí e negociação. Atnah não é limite universal de oração.
- **Falta:** inventário de construções por modalidade e vínculos, convenção de discurso e recorte executável;
  não trocar todo כי ou pontuar todo versículo com Ti como pergunta. Dados fonte e ordem/contexto são dependências.
- **Aceitação:** distinguir interlocutores, condições, respostas e relação causal; proteger afirmações e citações.

## CAP-007 — Relações espaciais, regência e contrações

- **Evidência:** [LETRAS C1, R05/R06/R15](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B03/B12](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md).
- **Entregue:** [C9-DESCENT](cycles/cycle_9_resumption_validation.md), seleção auditada 3381/qal + 1637 com V-ADV/DetNP;
  dois versículos, quatro campos. Loader alinhado/versionado existe, mas não reconhece todo destino ou todo sentido.
- **Falta:** inventariar classes recorrentes de regência/destino e dados para cobertura ampla. Não contar os 307 qal
  globais como corrigidos. Contrações dependem da função; preservar sujeitos de infinitivo e não fundir por string.
- **Dependências/aceitação:** valência, grupos fonte, gênero português, loader e guardas; direção e participantes
  corretos em múltiplas classes. Reusar provas C9 de cache/alinhamento quando o código e o recurso não forem afetados.

## CAP-008 — Comparação, quantidade, distribuição e tempo

- **Evidência:** [LETRAS C1, R04/R19](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md),
  [BILINGUE C1, B06/B12](reviews/REVISOR_BILINGUE/cycle_1_2026-12-29_07-07.md),
  [decisão C8 sobre comparativo](specifications/cycle_8.md).
- **Conhecido:** cardinal/ordinal em 4:15, comparação de precedência em 3:12, distribuição em 1:8–9 e medidas
  sem unidade legível. `De mim` não resolve automaticamente uma comparação; não inventar unidade de cevada.
- **Falta:** domínio por construção e dados de quantificação com alcance inventariado. Dependências: léxico de
  numerais, grupos comparados e morfologia nominal. Aceitação: quantidades e termos comparados recuperáveis.

## CAP-009 — Lacunas lexicais e apresentação de nomes

- **Evidência:** [LETRAS C1, R20](reviews/REVISOR_LETRAS/cycle_1_2026-12-29_07-07.md) e
  [LEIGO C1, L04/L05/L24](reviews/REVISOR_LEIGO/cycle_1_2026-12-29_07-07.md).
- **Conhecido:** transliterações ocupam posições de predicado ou participante; nomes também usam o destaque de
  debug. Distinção Salmá/Salmon exige evidência própria, não correção por aparência.
- **Falta:** inventário atual que separe nomes legítimos de lacunas prioritárias, revisão lexical em lote e política
  editorial de nomes. Dependências: glossário, fontes e transliteração. Aceitação: informação antes inacessível
  recuperada sem fabricar identidades nem confundir cobertura lexical com qualidade.

## CAP-010 — Marcadores gramaticais

- **Validado no recorte:** [C1](cycles/cycle_1_validation.md): 32 omissões 853/To e três Sh, com metadados e controles
  preservados. O marcador de objeto não introduz companhia; Sh não introduz direção.
- **Pendências:** 854/To em 4:5 e composição de Sd não estão resolvidos por C1. Não reabrir as omissões aprovadas
  a cada ciclo; mudanças no domínio/persistência/montagem ou contraexemplo novo justificam controles direcionados.
- **Dependências/aceitação:** lemas/morfologia, omissão explícita e pausas; nenhuma expansão por aparência gráfica.

## Próxima seleção

Usar este índice e os links para comparar poucas capacidades por alcance atual, benefício e esforço. Ainda faltam
estimativas comparáveis de alcance para os pacotes amplos; obtê-las por inventário focal, não por nova leitura geral
dos 85 versículos. Registrar aqui o ID selecionado e, no ciclo, as lacunas exatas a investigar. Nenhuma ordem fixa
nem implementação é autorizada por esta consolidação documental.
