# Especificação linguística — ciclo 5

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-00.
- **Estado:** aprovação linguística local após implementação `6203be7` e comparação independente com a baseline do ciclo 5. Confirmadas três mudanças em três versículos, com 3807a e controles C1–C4 preservados; evidência no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_5_2026-12-29_08-00.md#validação-linguística-independente-após-6203be7).
- **Pacote:** uma regra, **C5-FIRST**, para primeira pessoa singular após `413/R`, realizado como `para`.

## 1. Escolha e fundamento

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_5_2026-12-29_08-00.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_5_2026-12-29_08-00.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_5_2026-12-29_08-00.md), [GRAFOS](../GRAPHS/cycle_5_2026-12-29_08-00.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_5_2026-12-29_08-00.md) e as instruções vigentes do projeto/papel.

Escolho **413/R + 2967a/Sp1cs**, com realização `para meu → para mim`. Os três contextos atuais são destinatários de fala, mas a regra reconhece **complemento pessoal preposicional**, não um papel semântico universal de destinatário. Não depende do lema do verbo regente, personagem ou versículo. `Mim` conserva primeira pessoa singular sem decidir gênero ou tratamento de segunda pessoa.

Adiar integralmente **3807a**, mesmo nos contextos em que `para mim` seria melhora clara. Seus 16 Sp1cs incluem existência, pertencimento, pessoa afetada, nomeação e destinatário: não há detector seguro dessas funções no programa. A exclusão é lexical e deliberada, não uma afirmação de que todo לִי expresse posse ou de que `para mim` seja sempre inadequado ali.

Na baseline anterior à implementação, conferência independente somente de leitura confirmou três pares elegíveis, todos `para meu`, sem prefixos nem pausas. Inventário: **49 Sp1cs = 26 preposicionais + 20 nominais + três verbais**; os 26 preposicionais incluem três 413, 16 3807a e sete de outros lemas. O único Sp1cp preposicional é controle separado. A previsão de três alterações em três versículos foi confirmada na validação posterior.

## 2. Predicado fonte fechado

Reconhecer somente palavra inteira de **exatamente dois segmentos adjacentes no vetor original**, com:

| Posição | Idioma | Lema | Morfologia |
|---|---|---|---|
| 1, hospedeiro | `H` | `413` | `R` |
| 2, sufixo final | `H` | `2967a` | `Sp1cs` |

Valores completos, sensíveis a caixa, sem normalização. `Sp1cs` tem cinco bytes ASCII e significa primeira pessoa singular comum aos gêneros; não admitir `Sp1ms/Sp1fs`, plural, segunda/terceira pessoa ou outro alomorfe. Rejeitar `5204a/Sp1cs`, ainda que um caso sintético o coloque depois de R. Excluir R de outros lemas, `Rd`, `To`, nome, numeral, pronome livre e todo verbo, inclusive infinitivo/particípio. A tradução parecida com `para` não substitui identidade fonte.

### Palavra inteira, referências e pausas

- Referências com exatamente cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; componentes numéricos somente dígitos ASCII, positivos e convertíveis sem erro. Mesma chave textual das quatro primeiras partes, índices numéricos exatamente **1 e 2**. Não reparar referência nem unir chaves por normalização.
- Bloco contíguo e único no vetor inteiro. Chave reaparecida de forma descontínua invalida todos os seus blocos, inclusive o primeiro. Referência malformada com chave extraível integra e invalida o bloco; referência sem chave é barreira. Não descartar registros para fabricar adjacência.
- **Nenhum prefixo ou terceiro segmento é permitido**, inclusive C. Palavra C R Sp, R Nc Sp, R V Sp, preposição encadeada, sufixo não final, índices repetidos/invertidos ou lacuna causam abstenção.
- Não pular lacunas ou segmentos omitidos por C1/glossário; não buscar preposição anterior ao hospedeiro imediato. `WordID` não é identidade de palavra.
- **Pausas são permitidas nos dois segmentos e preservadas**; não são critério de função semântica. Maqaf é neutro para o reconhecimento. Não mudar a política de pontuação, omitir a preposição ou fundir segmentos. Os três casos reais não exercitam pausa: exigir controle sintético.

## 3. Guarda portuguesa e precedência

Além da fonte elegível, exigir tradução efetiva do hospedeiro exatamente **`para`**, antes de capitalização/montagem. Para o sufixo, somente esta matriz autoriza realização:

| Tradução da preposição | Tradução do sufixo | Resultado |
|---|---|---|
| `para` | `meu` | Manter `para`; substituir somente o sufixo por `mim`. |
| `para` | `mim` | Manter ambos integralmente. |
| Qualquer outra combinação | Qualquer valor | Preservar integralmente ambos. |

Em particular:

- Preposição ausente/vazia, `-`, `Para`, espaços extras, `a`, `contra`, `até`, `com`, `entre`, `junto de`, `para com`, `para mim` ou qualquer locução/texto personalizado **não habilita** a regra. Não fabricar `para`.
- Sufixo ausente/vazio continua lacuna; `-` continua omissão. `eu`, `me`, `minha`, `meus`, `nosso`, `nós`, `de mim`, `Meu`, `Mim`, espaços extras, nome próprio, locução ou outro texto são preservados. Não inferir intenção editorial.
- Não aplicar a 3807a mesmo com os valores exatos `para/meu`. A guarda lexical antecede a portuguesa.
- **Nova exceção explícita de reprodução do preenchimento:** `meu` está armazenado no glossário, não é material automático do conjugador. C5 autoriza sua substituição apenas nesse domínio e matriz; não herda autorização de C4. Preservar o arquivo não significa reprodução literal irrestrita da saída.
- Somente `Translation` do sufixo muda. Conservar preposição, verbo regente, outros sufixos, `Ref`, `Lemma`, `Morph`, `Text`, `Pause`, ordem e quantidade de segmentos. Não preencher lacunas, desfazer omissões, acrescentar `mesmo`, nomear a locutora ou alterar discurso direto/relatado.
- `mim → mim` garante estabilidade textual. `Mim` permanece `Mim` por abstenção, sem conversão de caixa. Não usar busca global, trim, corte de prefixo ou análise da última palavra de locução. Não realizar contração, fusão, declinação geral ou transformação em construção com `ter`.

## 4. Integração mínima e isolamento do português

Autorizar **`mim` e a matriz exata `para/meu/mim` em função restrita de `tools/biblia/portuguese`**, sem novas tabelas nem alteração das existentes. A análise hebraica não conhece palavras portuguesas; a composição mantém tokens e glosas alinhados antes da persistência.

Manter **C5 como domínio específico**, sem acrescentar primeira pessoa genericamente ao reconhecedor ou à matriz C4. Não representar Sp1cs por um valor de terceira pessoa de `Referent`. Uma função dedicada pode reutilizar privadamente a validação de palavra inteira já disponível; não exige paradigma pronominal geral ou novas interfaces do conjugador.

Calcular C3, C4 e C5 sobre **a mesma visão de glosas anterior às três realizações de sufixo**, após C1 e com C2 já realizado; aplicar as decisões depois. Usar sempre todos os tokens originais. Domínios disjuntos por hospedeiro/pessoa: nenhum índice recebe duas decisões; não adotar “última regra vence”. Não ampliar os contratos anteriores por reuso de helpers. Persistência, montador e política de pontuação permanecem vigentes.

Documentar a nova exceção na seção de montagem, com seus limites. Não restaurar `Agree`, preencher glossário/verbos ou alterar `words/pronouns.tsv` reflexivo.

## 5. Manifesto e critérios linguísticos locais

Baseline: artefatos aprovados após C4, identificados por hashes no parecer BILINGUE C5. Preservar cópia antes da implementação. As referências são **dados de aceitação**, nunca condições da regra.

| Único campo autorizado em cada ocorrência | Antes | Depois | Ganho e limite |
|---|---|---|---|
| `RUT.2.21.7.2` | `meu` | `mim` | `disse para mim`: pessoa que recebe a fala no enquadramento do relato. Os dois `que para meu` de 3807a permanecem, com mudança de centro de referência dentro da fala citada ainda dependente do discurso. |
| `RUT.3.5.6.2` | `meu` | `mim` | `dirás para mim`: complemento pessoal singular; preservar segunda pessoa do verbo e primeira pessoa de `farei`. `Todo que` continua pendente. |
| `RUT.3.17.9.2` | `meu` | `mim` | Somente `disse para mim`; `deu para meu` de 3807a permanece. `Não que venhas` continua forma explícita protegida; não modificar pessoa/tempo da citação. |

São **três pares elegíveis e três mudanças**, sem par real já realizado como `mim`. A idempotência nessa forma exige teste sintético. A regra não insere destinatário: o participante já estava codificado no sufixo. Tampouco resolve nomes de personagens, regência global ou alcance de falas.

### Controles excluídos e preservação anterior

- **16 pares 3807a/R + Sp1cs:** todos idênticos, inclusive existência/posse em 1:11–12, pertencimento em 2:21, destinatários em 2:11, 3:17 e 4:4, pessoa afetada em 1:17 e nomeação em 1:20–21. Não selecionar alguns por referência nem por palavra próxima.
- **Sete outros Sp1cs preposicionais:** dois `com meu`, três `em meu`, um `entre meu`, um `de meu`; preservar, sem produzir `com mim`. Com os 16 acima, são **23 controles singulares preposicionais** fora do domínio.
- **20 nominais Sp1cs**, inclusive `Senhor meu`, `povo meu`, `filha meu` e o nome interno de R Nc Sp, ficam iguais. **Três verbais Sp1cs** com 5204a também: `restabeleceu eu`, `aliviaste eu`, `para reconhecer eu`. São defeitos distintos, não autorização para `mim` pós-verbal.
- `RUT.2.20.19.2`, Sp1cp `nós`, continua `para nós`; segunda pessoa, pronomes livres, flexão pessoal e sujeitos de infinitivo em outras pessoas não mudam.
- **C1:** 35 omissões, sete 854/R, um 854/To, dois Sd e preposição independente de 4:4 preservados.
- **C2:** três formas automáticas corrigidas, quatro proibições explícitas e cinco jussivos afirmativos preservados. A prioridade de LETRAS não revoga essa proteção nem autoriza preencher verbos.
- **C3:** 56 pares nominais preservados, 28 `dele`, 26 `dela`, dois `delas`.
- **C4:** 30 pares preservados, sete `ele`, 19 `ela`, dois `eles`, dois `elas`; conservar tanto os nove ganhos quanto os 21 controles já adequados. 413 com terceira pessoa continua C4, não é bloqueado pela especialização C5.
- **2:18 integralmente idêntico**, incluindo `sogra dela`, `para ela`, `fartura dela` e a relativa ainda ambígua. Sem Sp1cs elegível, não há motivo para alteração. Preservar também a delimitação pendente de 3:11 e a genealogia.

## 6. Aceitação executável

### Casos controlados para implementação

1. Positivo com outra referência, contexto verbal diferente de dizer e ausência de verbo imediatamente anterior: não transformar o domínio morfológico em detector de fala. A matriz depende do par e das realizações, não do verbo regente.
2. Negativos variando isoladamente lema 413/3807a/outros, R/Rd/To, lema 2967a/5204a, morfologia Sp1cs/Sp1cp/Sp1ms/Sp1fs/Sp2/Sp3, códigos incompletos/estendidos e idioma ausente/divergente. Preservar C4 para 413 + terceira pessoa.
3. Cobrir palavra de dois segmentos válida, prefixo C, preposição encadeada, nome/verbo interposto, segmento omitido ou vazio interposto, sufixo não final, índices inválidos, chave descontínua e referências malformadas com/sem chave. Nenhum registro pode desaparecer da validação.
4. Cobrir integralmente as guardas e abstenções portuguesas da seção 3, incluindo `mim` já correto, valores personalizados, caixa/espaços, lacunas e omissões dos dois componentes. Não alterar 3807a com `para/meu`.
5. Pausa na preposição e no sufixo, maqaf presente/ausente, contexto misto C3/C4/C5, repetição e idempotência: conservar entrada, metadados, ordem, pontuação e independência das decisões. Manter suítes anteriores, sem adaptar expectativas para acomodar ampliação.

### Corpus após implementação e build pelo responsável

Comparar todos os 2.041 registros: **exatamente três campos `translation` alterados**, nas referências e valores do manifesto; **2.038 registros integralmente iguais**, todos os demais campos dos três afetados intactos. Tokens e dados linguísticos em disco permanecem iguais; cobertura prevista **1.883/2.041**, inalterada.

No debug, somente **2:21, 3:5 e 3:17** mudam por uma substituição `meu → mim` em cada; **82 versículos** ficam idênticos. Preposições, verbos, demais palavras, espaços e pontuação devem permanecer. Verificar consistência nos formatos compartilhados.

Reler o ganho como complemento pessoal de primeira pessoa singular, preservando interlocução e modalidade dos verbos. Em 2:21, mudar somente o complemento de 413; em 3:17, somente o de `disse`. Confirmar os contrastes acima e não declarar corrigidos os outros `para meu` pela melhora de um deles. A aprovação depende da saída regenerada, não apenas da contagem.

## 7. Adiamentos e encaminhamento

Adiados 3807a inteiro, outras preposições, primeira plural, segunda pessoa, alomorfes/prefixos adicionais, contrações/fusões, posse existencial, objetos verbais, relativas e as quatro proibições explícitas. Não se nega o potencial de ganho em destinatários claros de 3807a; sua seleção requer predicado reutilizável ou uma futura política formal própria, não exceções por verso.

Domínio, fronteiras, pausas, precedência, matrizes e manifesto estão decididos. O ARQUITETO pode definir a integração específica e mínima, sem ampliar C4 genericamente. Inviabilidade técnica concreta deve voltar ao especificador; não há pendência linguística para iniciar o design deste recorte.

## 8. Resultado da validação

C5-FIRST aprovada localmente, sem correção adicional solicitada. Confirmados os três pares elegíveis e as três alterações `meu → mim` nas referências previstas. Os 16 casos 3807a, demais controles de primeira pessoa e resultados C1–C4 permanecem iguais. Os 2.038 demais segmentos, 82 versículos e todos os campos não autorizados foram preservados; cobertura 1.883/2.041 inalterada.

A aprovação abrange a realização do complemento pessoal nos três contextos, não o conteúdo integral das falas, posse existencial, regência geral ou relativas. Controles sintéticos de abstenção, idempotência e pausas não são demonstrados integralmente por esses exemplos reais.
