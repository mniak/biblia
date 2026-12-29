# Especificação linguística — ciclo 8

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-39.
- **Estado:** aprovação linguística local após implementação `5618ed9` e comparação independente com a baseline C8: ganho relacional parcial em entre mim e aprovação somente formal dos três em mim. Confirmados quatro campos/versículos e controles C1–C7 preservados; evidência no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_8_2026-12-29_08-39.md#validação-linguística-independente-após-5618ed9).
- **Pacote:** **C8-OBLIQUE**, realização local de primeira pessoa singular após `871a/em` e `996/entre`, com avaliação dos dois subgrupos separada.

## 1. Escolha, evidência e nível de aprovação

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_8_2026-12-29_08-39.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_8_2026-12-29_08-39.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_8_2026-12-29_08-39.md), [GRAFOS](../GRAPHS/cycle_8_2026-12-29_08-39.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_8_2026-12-29_08-39.md) e as instruções vigentes.

Seleciono **entre mim** e os três **em mim**, agrupados pelo mesmo tipo de operação: forma pessoal tônica, sem contração e sem alterar o hospedeiro. A identidade lexical da preposição permanece parte obrigatória da guarda; não é uma política universal de R + Sp1cs.

- **996/entre:** ganho de pessoa e relação local bem sustentado; a locutora é um termo da separação, não possuidora de algo separado.
- **871a/em:** autorização **formal**, mantida a preposição já escolhida. `Mim` realiza a pessoa, mas não traduz automaticamente o valor adverso de ב nem corrige o verbo. Aceito o estágio intermediário com riscos explicitados na seção 5; não prometer recuperação de contra mim ou da insistência de 1:16.
- **4480/de:** excluído integralmente. Em 3:12, uma forma fluente próximo de mim pode deslocar o padrão de comparação para alguém próximo ao falante. A construção comparativa precisa de decisão conjunta; não produzir de eu, nem introduzir mais/do que eu por esta regra.

Conferência independente somente de leitura confirmou quatro pares elegíveis, em quatro versículos: palavras H de dois segmentos, índices 1/2, sufixo 2967a/Sp1cs preenchido como meu; três preposições em e uma entre. Todos têm Pause=false nos dois segmentos. O quinto par, 4480/de, tem estrutura semelhante, mas continua controle excluído. Nenhum resultado futuro foi gerado nesta fase.

## 2. Predicado fonte fechado

Admitir somente palavra inteira de **exatamente dois registros adjacentes**, na ordem:

| Posição | Idioma | Lema | Código completo |
|---|---|---|---|
| 1, hospedeiro | `H` | `871a` ou `996` | `R` |
| 2, sufixo final | `H` | `2967a` | `Sp1cs` |

- Valores exatos, sensíveis a caixa. Sp1cs é primeira pessoa singular comum aos gêneros, código de cinco bytes ASCII; rejeitar 5204a, Sp1cp, Sp1ms/Sp1fs, demais pessoas e códigos incompletos/estendidos. Idioma ausente/desconhecido, A/G/h, Rd, To e outros lemas são excluídos.
- **Nenhum prefixo ou terceiro segmento**, inclusive C. R Nc Sp e R V Sp continuam nominal/verbal; não saltar nome, verbo, artigo, lacuna ou omissão. Sufixo não final, índice repetido/invertido ou sequência incompleta causa abstenção.
- Referências com cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; componentes numéricos somente dígitos ASCII, positivos e convertíveis sem erro. Mesma chave textual das quatro primeiras partes, índices numéricos exatamente 1 e 2. Não reparar referências ou normalizar chaves; WordID não é identidade de palavra.
- Validar blocos em todo o vetor original: chave descontínua invalida todos os seus blocos, inclusive o primeiro. Malformados com chave extraível integram e invalidam o bloco; sem chave, são barreiras. Não descartar registros para obter par válido.
- **Pausas permitidas e preservadas** em ambos os segmentos. Maqaf não decide elegibilidade. Manter montagem e pontuação vigentes; não usar pausa como filtro semântico. Casos com pausa devem ser testados sinteticamente, pois os quatro reais não os exercitam.
- Não exigir nome de personagem, verso, glosa inglesa, verbo de separação/tocar/responder ou regente adjacente. Reconhecer o hospedeiro intrapalavra, sem detector de localização, afetação, pressão ou comparação.

## 3. Guarda conjunta de lema e realização portuguesa

Depois do reconhecimento fonte, exigir a linha exata:

| Lema/R | Única tradução habilitadora do hospedeiro |
|---|---|
| `871a/R` | `em` |
| `996/R` | `entre` |

Não aceitar cruzamentos `871a/entre` ou `996/em`, nem `para/com/de/sobre/contra`, locuções ou variantes editoriais. A realização efetiva é lida antes de capitalização/montagem, sem trim ou conversão de caixa.

Com hospedeiro habilitado, a única matriz de sufixo é:

| Entrada do sufixo | Saída |
|---|---|
| exatamente `meu` | `mim` |
| exatamente `mim` | `mim`, sem mudança |
| qualquer outro valor | original, por abstenção |

- Preposição ou sufixo ausente/vazio permanece lacuna; `-` permanece omissão. Se qualquer guarda falhar, preservar os dois componentes; não criar em/entre para viabilizar o pronome.
- Preservar hospedeiros `Em`, `Entre`, espaços extras, `em mim`, `entre nós`, `a respeito de` ou qualquer texto personalizado; não interpretar última palavra de locução.
- Preservar sufixos `Mim`, `Meu`, `eu`, `me`, `minha`, `meus`, `nós`, `de mim`, `comigo`, nomes ou locuções e variantes com espaços. Não normalizar caixa; `Mim` não vira `mim`. Não inferir autoria ou intenção editorial.
- **Nova exceção contextual de preenchimento:** os valores do glossário não são material automático do conjugador. C8 autoriza meu → mim somente nas duas linhas e estrutura definidas. Preservar arquivos em disco não equivale a preservar literalmente a saída; documentar essa exceção.
- Somente **Translation do sufixo** pode mudar. Preposição, nome, verbo, outros pronomes, Ref/Lemma/Morph/Text/Pause, quantidade e ordem dos registros permanecem. Não inserir contra, mais, mesmo, eu, nome de personagem, clítico, cópula ou pontuação; não alterar regência ou modalidade verbal.
- Sem contração/fusão: não omitir hospedeiro, não gerar nela, não desfazer -/comigo nem tornar com/mim elegível para C7. A forma pronta mim é ponto fixo; não usar substituição textual no resultado montado.

## 4. Integração e isolamento dos contratos

Escolher **reconhecedor específico C8 e função portuguesa própria com lema explícito**, reutilizando privadamente a validação de palavra inteira. C5/C6 continuam 413/3807a sob para; não ampliar sua lista de textos para em/entre nem alterar C4/Referent. Na função portuguesa, a matriz lexical acima é obrigatória mesmo que ambas as saídas sejam mim.

Autorizar forma mim e guardas em/entre/meu na função restrita de `tools/biblia/portuguese`, sem criar/preencher tabelas ou alterar o arquivo de reflexivos. A análise hebraica conhece somente fonte/índices. Não alterar conjugador, pipeline genérico, TSV, montador, domínios dos helpers ou restaurar Agree.

Calcular C3–C8 sobre a mesma visão de glosas após C1/C2, antes de aplicar qualquer realização contextual. Fonte original completa, incluindo segmentos omitidos; não consumir mim de outra regra como entrada. Acumular somente a mudança do sufixo C8 no lote existente.

Verificar disjunção de **todos** os índices escritos, inclusive ambos os componentes C7. Conflito ou índice inválido é erro antes de qualquer atribuição/persistência, inclusive duplicatas com texto idêntico. Não acrescentar prioridade ou última regra vence; manter atomicidade do lote vigente.

## 5. Manifesto e limites semânticos obrigatórios

Baseline: artefatos aprovados após C7, identificados pelos hashes BILINGUE C8. Preservar cópia anterior à implementação. Referências abaixo são avaliação, nunca condições de execução.

| Referência do sufixo | Mudança | Avaliação pretendida e limite |
|---|---|---|
| `RUT.1.13.20.2` | `meu → mim` sob 871a/em | `partiu em mim mão Yehvá`: separar a pessoa do nome mão, sem falso reagrupamento meu mão. A imagem é de atuação adversa, não necessariamente interior/localização; verbo e nexo nominal da mão continuam pendentes. |
| `RUT.1.16.5.2` | `meu → mim` sob 871a/em | `não toques em mim`: complemento pessoal regular, preservando C2. A frase pode ficar mais convincente como contato físico, mas o contexto de insistência/pressão continua mal traduzido. Não declarar ganho lexical ou resolução do pedido completo. |
| `RUT.1.17.15.2` | `meu → mim` sob 996/entre | `entre mim e entre seu`: recuperar primeiro participante da separação. Preservar contraparte, coordenação, repetição de entre e juramento; não decidir ti/você. |
| `RUT.1.21.13.2` | `meu → mim` sob 871a/em | `respondeu em mim`: forma pessoal corrigida; pode sugerir resposta interior/instrumental e não testemunho adverso. A acepção do verbo e a preposição final exigem decisão própria. |

**Quatro pares, quatro campos, quatro versículos: 1:13,16,17,21.** Nenhum par real já mim neste incremento; estabilidade e entradas alternativas exigem controles sintéticos.

### Decisão editorial explícita

Aceito os três em mim como estágio **formal local**, não como aprovação das relações de afetação, pressão ou testemunho. A adequação de mim sob em é diferente da adequação de em e do verbo à construção hebraica. A leitura física de não toques em mim, ou interior de respondeu em mim, deve ser registrada após a geração; não presumir melhora semântica porque a frase soa mais natural.

Entre mim tem relação contextual mais clara, mas não torna entre seu correto nem resolve a fórmula do juramento. Não agregar seus resultados aos três em como quatro orações recuperadas.

**De comparativo permanece integralmente excluído:** `RUT.3.12.12.1–2`, 4480/R + 2967a/Sp1cs, de/meu. Não alterar para de mim, de eu ou do que eu, nem inserir mais. A relação de comparação exige definir grau, padrão, dimensão e sintaxe; não existe neste pacote um predicado que os recupere. Manter meu nesse controle não o considera tradução correta.

Nomeação C6 em 1:20–21 e pertencimento em 2:21 continuam sem aprovação semântica: a familiaridade de para mim pode favorecer convocação/destinação inadequadas. C8 não as modifica por exceção de verso/verbo. Em 1:21, somente em meu muda; os para mim de nomeação/afetação permanecem como baseline, com suas ressalvas.

## 6. Controles preservados

- Os cinco Sp1cs preposicionais antes excluídos de C5–C7 passam a **quatro autorizados C8 e um excluído 4480/de**. Não exigir igualdade dos quatro autorizados nem reescrever as validações históricas como se a autorização já existisse.
- Preservar os **20 Sp1cs nominais/2967a**, inclusive filha meu, povo meu, Deus meu, Senhor meu e **R Nc Sp de em corpo meu** em 1:11. Não gerar em corpo mim ou reinterpretar mão como possuída pela locutora em 1:13.
- Preservar os **três Sp1cs verbais/5204a**, os pronomes livres eu, a primeira plural para nós, demais pessoas, infinitivos/particípios e seus sujeitos/objetos. Em 1:21, Eu e restabeleceu eu não são alvos C8; em 1:16, abandonar seu não vira complemento direto de R.
- Preservar a contraparte **C + 996/R + Sp2fs** de 1:17 e todos os `em ela` de terceira pessoa. Não iniciar política de tratamento ou contrações por analogia.
- C1: 35 omissões e dez controles 854/Sd. C2: três ganhos, quatro formas explícitas e cinco afirmativos. C3: 56 nominais. C4: 30 preposicionais de terceira pessoa. C5/C6: três 413 e 16 3807a com mim. C7: dois pares -/comigo, prefixo e em 1:8 e pausa no hospedeiro de 1:11.
- Preservar integralmente **3:12, 2:18, 2:21, 1:20 e 3:11**, além da genealogia. 1:21 é parcialmente alterado, mas a pendência de nomeação não recebe baixa nem outra alteração. Relativas de produto/conteúdo não são alvo desta regra.

## 7. Verificação exigida

### Casos controlados para implementação

1. Positivos 871a/em e 996/entre, sufixo 2967a/Sp1cs, com outros livros/contextos, regente diferente ou ausente. Não filtrar pelos verbos dos quatro exemplos.
2. Matriz cruzada: 871a/entre, 996/em, novos lemas com para/com/de, 413/3807a com em/entre e 4480 com em/entre não habilitam C8. Preservar os domínios antigos sob suas guardas exatas.
3. Alterar isoladamente idioma, lema/código R/Rd/To, sufixo 5204a/outra pessoa/Sp1cp, código truncado/extra, referência, índices, fronteiras, prefixo/interposto e segmento final. Palavra descontínua ou malformada não pode ser reparada pelo descarte de registros.
4. Cobrir toda a matriz e abstenções: mim pronto, Mim/Meu, espaços, locuções, texto personalizado, lacuna e - em qualquer componente. Preservar a entrada e idempotência; não gerar preposição nem fusão.
5. Pausa em preposição/sufixo, maqaf, início/fim de verso, serialização e leitura: metadados e pontuação vigentes preservados. Os exemplos reais false/false não demonstram esses casos.
6. Vetor misto C1–C8: decisões pela fonte original e mesma visão; escritas disjuntas, incluindo ambos os índices C7; duplicata é erro antes de qualquer atribuição. Não enfraquecer testes anteriores para aceitar ampliações não autorizadas.

### Corpus após implementação e build pelo responsável

Exigir **exatamente quatro campos Translation**, todos meu → mim, nas referências do manifesto; **2.037 registros integralmente iguais**, demais campos dos quatro afetados intactos, total 2.041. Tokens/dados linguísticos em disco preservados. Cobertura prevista **1.883/2.041**, inalterada.

No debug: quatro versículos alterados e **81 idênticos**. Cada alterado tem uma substituição meu → mim; todas as outras palavras, preposições, espaços e pontuação permanecem. Conferir consistência dos formatos compartilhados e todos os controles da seção 6.

Reler os quatro resultados, separando **ganho de forma**, **ganho da relação local de separação** e **dívida lexical/regencial dos três em**. Verificar pessoa, sujeito e vínculo da mão em 1:13, preservação da proibição em 1:16, coordenação em 1:17 e distinção sujeito/objeto/alvo em 1:21. Leitura concorrente não é prova automática de regressão, mas deve ser registrada; evidência de nova troca de participante ou relação além do limite aceito deve voltar ao especificador antes da aprovação. Contagem não substitui avaliação linguística.

## 8. Encaminhamento

Domínio, prefixos excluídos, guardas por lema, matriz, precedência, pausas, integração e manifesto estão decididos. O ARQUITETO pode definir as funções mínimas, sem pendência linguística para esse recorte. Permanecem adiados 4480/comparação, contrações, outras pessoas, nomeação, pertencimento, léxico, relativas e as quatro proibições explícitas protegidas. Não preencher glossário, tabelas ou verbos.

## 9. Resultado da validação

C8-OBLIQUE aprovada localmente, sem correção adicional solicitada. A comparação independente confirmou os quatro pares e o manifesto exato: quatro campos meu → mim, 2.037 demais registros e 81 versículos iguais, demais campos preservados e cobertura 1.883/2.041 inalterada. 4480/de de 3:12 e controles C1–C7 permanecem intactos.

Entre mim torna mais legível o primeiro participante da separação, sem resolver entre seu ou o juramento. Os três em mim têm somente aprovação da forma pessoal: as leituras física, corporal/interior ou instrumental continuam possíveis e não recuperam automaticamente pressão ou atuação adversa. Não foi demonstrada regressão além dos limites interpretativos explicitados na seção 5. Não há aprovação lexical/regencial das três orações; os controles sintéticos de abstenção continuam pertencendo à verificação técnica.
