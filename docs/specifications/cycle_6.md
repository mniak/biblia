# Especificação linguística — ciclo 6

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-13.
- **Estado:** aprovação linguística estritamente local após implementação `a250f04` e comparação independente com a baseline C6. Confirmadas 16 mudanças em 12 versículos e controles C1–C5 preservados; as dívidas interpretativas de existência, nomeação e pertencimento continuam abertas. Evidência no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_6_2026-12-29_08-13.md#validação-linguística-independente-após-a250f04).
- **Pacote:** uma regra, **C6-LAMED**, para realização pessoal local de `3807a/R + 2967a/Sp1cs` sob `para`.

## 1. Decisão e objetivo exato

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_6_2026-12-29_08-13.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_6_2026-12-29_08-13.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_6_2026-12-29_08-13.md), [GRAFOS](../GRAPHS/cycle_6_2026-12-29_08-13.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_6_2026-12-29_08-13.md) e as instruções vigentes.

Escolho somente **3807a/R + 2967a/Sp1cs**, realizando `para meu → para mim` em todos os contextos que satisfaçam as guardas abaixo. A meta é **forma pessoal local sob uma preposição já escolhida**, não tradução contextual completa de לִי nem identificação universal de destinatário/beneficiário. Mantidos `para` e o complemento pessoal da fonte, `mim` é a forma portuguesa adequada; o pertencimento semântico da oração não transforma o sufixo em possessivo nominal preso ao nome.

**Aceito explicitamente esse estágio intermediário**, inclusive nos casos de existência, pertencimento e nomeação, com os limites da seção 5. Não se descobriu um detector de função semântica nem nova evidência que elimine as ambiguidades: a decisão é uma política formal própria, mais ampla que o adiamento de C5. Não selecionar contextos por verso, verbo próximo, glosa inglesa ou exclusão ad hoc de relativo.

Alternativas adiadas: `entre mim` teria um ganho menor claro; `comigo` teria dois ganhos contextuais, mas exige fusão, alteração de dois segmentos e prefixo C em um caso. Não acumular essas alternativas neste pacote.

Na baseline anterior à implementação, conferência independente dos tokens/glosas confirmou **16 pares**, em **12 versículos**, todos `para/meu`, palavra de dois segmentos H com índices 1/2. Em `RUT.3.17.6.1` a preposição tem pausa. A previsão de 16 mudanças foi confirmada na validação posterior.

## 2. Predicado fonte e palavra inteira

Somente a combinação completa, sensível a caixa:

| Posição | Idioma | Lema | Morfologia |
|---|---|---|---|
| 1, preposição | `H` | `3807a` | `R` |
| 2, sufixo final | `H` | `2967a` | `Sp1cs` |

- Palavra inteira de **exatamente dois registros adjacentes no vetor original**, sem prefixo, interposto ou segmento posterior. Excluir inclusive `C R Sp`, `R Nc Sp`, `R V Sp`, preposições encadeadas e sufixo não final.
- Referências com exatamente cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; componentes numéricos somente dígitos ASCII, positivos e convertíveis sem erro; mesma chave textual das quatro primeiras partes, índices numéricos **1 e 2**. Não reparar referências nem normalizar chaves para uni-las.
- Validar blocos no vetor inteiro: chave reaparecida de forma descontínua invalida todos os seus blocos. Malformados com chave extraível integram e invalidam o bloco; referências sem chave são barreiras. Não descartar registros, lacunas ou omissões para fabricar adjacência; `WordID` não identifica palavra.
- Idioma vazio/desconhecido, A/G/h, outro lema/código, `Rd`, `To`, nomes, numerais, pronomes livres e verbos de qualquer forma são excluídos. Sufixo somente **2967a/Sp1cs**, cinco bytes ASCII: singular comum aos gêneros; excluir 5204a, Sp1cp, Sp1ms/Sp1fs, segunda/terceira pessoa e códigos incompletos/estendidos.
- **Pausas são permitidas e preservadas nos dois segmentos.** Não classificam sentido nem rompem o vínculo intrapalavra. Maqaf é neutro para reconhecimento. Manter montagem e pontuação vigentes, inclusive o atnah da palavra de 3:17.
- Não exigir verbo de fala, verbo imediatamente anterior ou qualquer regente específico. Não classificar automaticamente posse, benefício, transferência, afetação ou nomeação. A ausência de contexto oracional não amplia o domínio: as guardas lexicais/morfológicas continuam obrigatórias.

## 3. Matriz portuguesa e precedência

Além da fonte elegível, exigir tradução efetiva da preposição exatamente **`para`**, antes de capitalização/montagem:

| Preposição efetiva | Sufixo efetivo | Decisão |
|---|---|---|
| `para` | `meu` | Somente o sufixo passa a `mim`. |
| `para` | `mim` | Ambos permanecem iguais. |
| Qualquer outra combinação | Qualquer valor | Abstenção; preservar ambos literalmente. |

Em particular, preservar:

- Preposição ausente/vazia, `-`, `Para`, espaços extras, `a`, `com`, `entre`, `de`, `em`, `junto de`, `para com`, `para mim` ou outra locução/texto personalizado. Não fabricar `para`, analisar última palavra ou remover preposição.
- Sufixo ausente/vazio, `-`, `eu`, `me`, `minha`, `meus`, `nós`, `de mim`, `Meu`, `Mim`, nomes, locuções ou variantes com espaços. `Mim` permanece `Mim` por abstenção; somente `mim → mim` é o ponto fixo autorizado. Não inferir intenção editorial.

**Nova exceção contextual explícita:** 3807a e 2967a estão preenchidos como `para` e `meu`. A autorização de `meu → mim` nesse novo lema modifica a reprodução literal da saída, embora os arquivos continuem intactos. Não é partícula automática nem autorização herdada de C5. Não preencher lacuna ou desfazer omissão.

Somente `Translation` do sufixo elegível pode mudar. Manter preposição, nome, verbo, demais sufixos, `Ref/Lemma/Morph/Text/Pause`, número e ordem dos registros. Não inserir `ter`, cópula, `mesmo`, nome de personagem, clítico, aspas ou outra pontuação. Não converter relativo em possessivo nem alterar sujeito, modalidade ou tempo verbal. Sem contrações, fusões, limpeza de strings ou restauração de `Agree`.

## 4. Contrato C5 e integração decidida

**C6 revoga apenas a exclusão lexical de 3807a para esta matriz e estrutura.** Os 16 casos antes protegidos como controles de C5 tornam-se agora o manifesto autorizado de C6. Não exigir simultaneamente sua igualdade e sua alteração. Os três resultados 413/C5 continuam controles estáveis `mim`; demais exclusões e guardas de C5 permanecem.

Autorizar a **extensão lexical explícita do reconhecedor existente de primeira pessoa para `{413, 3807a}`**, mantendo exatamente o restante de seu predicado. C5 continua identificável pelo lema 413 e C6 pelo lema 3807a; não executar um segundo reconhecedor sobre os mesmos índices. Atualizar somente os testes/documentação que exigiam exclusão irrestrita de 3807a, conservando testes de tradução alternativa, palavra inválida, outras pessoas e outros lemas. Os registros históricos de aprovação C5 não devem ser reescritos como se C6 já existisse.

A função portuguesa restrita `para/meu/mim` pode ser reutilizada; suas palavras ficam em `tools/biblia/portuguese`, sem novas tabelas ou preenchimentos. Não ampliar C4/Referent, conjugação, pipeline genérico, TSV ou montador.

Calcular C3, C4 e a realização de primeira pessoa C5/C6 sobre **a mesma visão anterior às realizações de sufixos**, após C1 e com C2 já realizado. Aplicar as decisões depois; usar sempre a fonte completa. Nenhum índice recebe duas decisões e não há política de “última regra vence”. Manter idempotência e entrada imutável.

## 5. Manifesto e limites de interpretação

Baseline: artefatos aprovados após C5, identificados pelos hashes do parecer BILINGUE C6. Preservar cópia antes da implementação. Todas as referências abaixo indicam **sufixo, `meu → mim`**; são dados de aceitação, nunca chaves da regra.

| Referência | Função contextual e limite obrigatório na validação |
|---|---|
| `RUT.1.11.9.2` | Pessoa na existência/posse interrogada. `Para mim filho` não resolve pergunta, número ou predicação; não afirmar gravidez ou recebimento. |
| `RUT.1.12.11.2` | Existência de esperança em hipótese. `Há para mim esperança` é estágio literal possível, não restauração integral de ter esperança ou do cenário hipotético. |
| `RUT.1.13.15.2` | Pessoa afetada pela amargura; não resolver comparação ou léxico de `amargou`. |
| `RUT.1.17.9.2` | Pessoa afetada na fórmula de juramento; não interpretar necessariamente como favor nem alterar o alcance de כי. |
| `RUT.1.20.5.2` | Nomeação negativa. `Não chameis para mim Noomí` continua com regência problemática; não declarar a falante mero beneficiário da convocação de outra pessoa. |
| `RUT.1.20.8.2` | Nomeação afirmativa; mesmo limite, preservando `chamai`. |
| `RUT.1.20.13.2` | Pessoa afetada; `revoltou` continua pendência lexical. |
| `RUT.1.21.9.2` | Nomeação em pergunta; preservar modalidade/verbos e declarar regência ainda pendente. |
| `RUT.1.21.16.2` | Aflição; o verbo transliterado continua lacuna. |
| `RUT.2.11.7.2` | Destinatário de informação; ganho pessoal mais direto, sem traduzir os verbos passivos ainda transliterados. |
| `RUT.2.21.11.2` | Associação dos trabalhadores ao locutor citado. `Que para mim` não fornece predicação de pertencimento nem identifica Bôaz. |
| `RUT.2.21.20.2` | Pertencimento da colheita; mesma ressalva. Não anunciar recuperação de “minha colheita”. |
| `RUT.3.17.6.2` | Recebedora da cevada: `deu para mim`; preservar pausa do hospedeiro e o `disse para mim` C5. |
| `RUT.4.4.19.2` | Destinatário do pedido de informação: `conta para mim`; manter Sh omitido e demais termos da negociação. |
| `RUT.4.6.7.2` | Interesse do falante em resgatar; não acrescentar reflexividade enfática `mesmo`. |
| `RUT.4.10.8.2` | Relação aquisitiva/conjugal; `comprei para mim para mulher` continua truncado. |

São **16 campos em 12 versículos: 1:11,12,13,17,20,21; 2:11,21; 3:17; 4:4,6,10**. 1:20 tem três mudanças; 1:21 e 2:21 têm duas cada. Não há novo controle real já `mim` no domínio incremental 3807a.

### Risco interpretativo assumido, não resolução semântica

Em **2:21**, o primeiro `mim` já realizado por 413 refere-se a Rut no enquadramento; os dois novos `mim` pertencem à fala atribuída a Bôaz. A forma comum não estabelece identidade entre eles. `Que para mim` pode tornar mais saliente uma leitura de destinação, embora a relação contextual seja pertencimento. Essa pendência é aceita como dívida de construção; não avaliar como tradução final nem excluir os dois casos por referência ou pela presença de אשר.

Em **1:20–21**, `chamar para mim` pode sugerir chamar alguém em benefício da falante, enquanto a nomeação exige outra regência. A preposição mecânica já não exprimia bem essa relação. A troca do pronome não neutraliza esse risco; não se pode reportar apenas melhora de fluência como recuperação da nomeação.

Uma validação que demonstre nova troca de participante, polaridade ou vínculo além desse limite de construção deve registrar regressão e devolver a decisão antes de aprovar. Cumprir contagens não dispensa a leitura dos contextos difíceis. Não manter `meu` como se fosse pronome pessoal correto só porque a construção inteira exige futura reestruturação.

## 6. Controles preservados

- **C5:** `RUT.2.21.7.2`, `RUT.3.5.6.2`, `RUT.3.17.9.2` continuam `mim`. Em 2:21 e 3:17, distinguir alterações C6 de ganho C5 já existente.
- **Primeira pessoa fora do domínio:** sete Sp1cs preposicionais intactos (dois com, três em, um entre, um de), 20 nominais/2967a, três verbais/5204a e o plural `para nós`. Não criar `com mim`, `filha mim`, `reconhecer mim` ou singularizar `nós`.
- **C1:** 35 omissões, sete 854/R, um 854/To e dois Sd. Em 4:4, o hospedeiro de C6 continua `para`; somente seu sufixo é autorizado a mudar. O Sh anterior não reaparece.
- **C2:** três ganhos automáticos, quatro proibições explícitas e cinco jussivos afirmativos intactos. Preservar `não chameis/chamai` em 1:20 e `não que venhas` em 3:17.
- **C3/C4:** todos os 56 nominais (28 dele, 26 dela, dois delas) e 30 preposicionais de terceira pessoa (sete ele, 19 ela, dois eles, dois elas) permanecem iguais. Sujeitos de infinitivo, objetos, numerais, outras pessoas e pronomes livres não entram no novo domínio.
- **2:18 integralmente igual**, ainda pendente de relativa nominal/conteúdo; preservar também 3:11 e genealogia. Nenhuma nova análise de relativas ou pontuação pertence a C6.

## 7. Verificação exigida

### Casos controlados de implementação

1. 3807a/R + 2967a/Sp1cs válido com `para/meu` muda; com `para/mim` permanece. 413 conserva C5. Confirmar mesmo efeito sob outras referências, regentes diferentes e sem verbo anterior, sem detector semântico.
2. Alterar isoladamente lema/código, idioma, pessoa/número, referência, índice, bloco ou prefixo. Excluir 5204a/Sp1cs, Sp1cp e demais pessoas; R Nc Sp, R V Sp, C R Sp, sufixo não final, interpostos omitidos/vazios e palavra descontínua. Nenhum registro inválido pode ser descartado para formar par.
3. Testar toda a matriz exata e abstenções: `com/entre/de/em/locução`, caixa/espaços, `eu/minha/Mim`, lacunas, omissões e preenchimento já composto. O mesmo valor português sob lema não autorizado não habilita a regra.
4. Pausa no hospedeiro e no sufixo, início/fim de versículo, maqaf, serialização e repetição: conservar metadados, pontuação e idempotência. Em 3:17, verificar a pausa depois da palavra inteira, não entre `para` e `mim`.
5. Intercalar C3/C4/C5/C6 sem conflito de escrita ou cascata; manter todos os controles anteriores, exceto os 16 agora explicitamente autorizados. Não enfraquecer testes de fronteira/preenchimento para ampliar o manifesto.

### Corpus após implementação e build pelo responsável

Exigir exatamente **16 campos `translation` alterados conforme manifesto**, todos `meu → mim`, nos 2.041 registros. **2.025 demais segmentos integralmente iguais**, demais campos dos 16 afetados intactos, tokens e dados linguísticos em disco preservados. Cobertura prevista **1.883/2.041**, inalterada.

No debug, somente os 12 versículos listados mudam; **73 versículos idênticos**. Alterações exclusivamente pronominais: preposições, verbos, nomes, espaços e pontuação permanecem. Conferir consistência nos formatos compartilhados e preservar baseline histórica C5.

Reler todos os 12, especialmente existência em 1:11–12, nomeação em 1:20–21 e pertencimento/citação em 2:21. Registrar separadamente ganho de forma, eventual leitura concorrente e dívida semântica. A aprovação será **local**, condicionada à leitura e aos controles, não à alegação de que 16 frases ou destinatários foram recuperados integralmente.

## 8. Encaminhamento e adiamentos

Domínio, matriz, nova precedência e integração estão fechados; o ARQUITETO pode definir o design mínimo da extensão lexical autorizada. Não há filtro semântico a inventar nem pendência linguística para iniciar esse recorte.

Continuam adiados entre/mim, comigo, outras preposições, plural/segunda pessoa, construções de ter, pertencimento, nomeação, clíticos, relativas, pontuação e formas verbais explícitas. A nova autorização substitui o adiamento formal de 3807a de C5, não suas ressalvas de semântica oracional. Não preencher tabelas, glossário ou verbos.

## 9. Resultado da validação

C6-LAMED aprovada somente como realização pessoal local sob `para`. A comparação independente confirmou exatamente o manifesto, 2.025 registros e 73 versículos intactos, demais campos preservados e cobertura 1.883/2.041 inalterada. Os controles C1–C5 foram mantidos, incluindo a pausa de 3:17 e os três resultados 413/C5.

Relidos os 12 versículos, não se demonstrou regressão além dos riscos de construção expressamente aceitos na seção 5. Em 1:20–21, a leitura de convocação/benefício continua possível; em 2:21, destinação e correferência indevida podem ficar mais salientes. Esses trechos **não recebem aprovação de fidelidade oracional**, pertencimento ou nomeação. Não foi solicitada correção adicional para o pacote formal; persistem as tarefas de reestruturação e avaliação contextual registradas no parecer. Controles sintéticos de abstenção não são demonstrados integralmente pelo corpus.
