# Especificação linguística — ciclo 7

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-25.
- **Estado:** aprovação linguística local após implementação `e3e637f` e comparação independente com a baseline C7. Confirmadas duas fusões em quatro campos, prefixo e pausa preservados, com controles C1–C6 intactos. Evidência no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_7_2026-12-29_08-25.md#validação-linguística-independente-após-e3e637f).
- **Pacote:** uma regra, **C7-WITH**, realização conjunta de preposição e primeira pessoa singular como `comigo`.

## 1. Escolha e fundamento

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_7_2026-12-29_08-25.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_7_2026-12-29_08-25.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_7_2026-12-29_08-25.md), [GRAFOS](../GRAPHS/cycle_7_2026-12-29_08-25.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_7_2026-12-29_08-25.md) e as instruções vigentes.

Escolho somente **comigo**, nos domínios definidos abaixo. Em 1:8, a locutora é pessoa com quem as noras agiram; em 1:11, é companhia no deslocamento. Ambos sustentam a forma portuguesa sem um detector de viagem, identidade de personagem ou tratamento de segunda pessoa. A locutora de 1:8 não se torna coagente apenas por estar introduzida por com.

`Entre mim` é alternativa menor, mas fica adiada: não acumular outra relação para aumentar a contagem. C7 introduz uma única operação de fusão com contrato explícito de dois campos. A representação exige **dois pares, quatro campos alterados, dois versículos**, não duas substituições de sufixo.

Conferência independente somente de leitura confirmou os dois casos da baseline C6: C R Sp em 1:8, R Sp em 1:11, preenchidos `com/meu`; conjunção `e` em 1:8 e `Pause=true` no hospedeiro de 1:11. Não houve implementação nem build nesta fase.

## 2. Domínio fonte fechado

Admitir somente estas palavras inteiras, com todos os tokens de idioma **exatamente H**:

| Estrutura | Segmentos exigidos |
|---|---|
| `R Sp` | preposição `5973/R` ou `5978/R`; depois `2967a/Sp1cs` |
| `C R Sp` | prefixo exatamente `2050b/C`; preposição `5973/R` ou `5978/R`; depois `2967a/Sp1cs` |

Autorizar **conjunção inicial opcional para ambos os lemas**: ela não muda o hospedeiro imediato do sufixo. Os pares cruzados (5978 sem C e 5973 com C) são generalidade a testar sinteticamente, não ocorrências positivas atestadas em Rute. Nenhum outro prefixo, quantidade de prefixos ou lema de conjunção entra.

- Exigir códigos/lemas completos, sensíveis a caixa. `Sp1cs` é primeira pessoa singular comum aos gêneros, não masculino. Rejeitar 5204a, Sp1cp, Sp1ms/Sp1fs, demais pessoas, `Rd`, `To`, 854/R, outros lemas e códigos incompletos/estendidos. A afinidade comitativa de 854 não autoriza incluí-lo.
- Preposição penúltima e sufixo último, adjacentes no vetor original. Palavra inteira de exatamente dois ou três registros conforme a tabela. Não saltar nome, verbo, artigo, omissão ou lacuna; R Nc Sp e R V Sp não são candidatos.
- Referências com cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; quatro componentes numéricos somente dígitos ASCII, positivos e convertíveis sem erro. Chave textual das quatro primeiras partes idêntica, índices consecutivos desde 1. Não normalizar/reparar chave ou referência; WordID não é identidade da palavra.
- Validar o vetor inteiro: blocos contíguos, únicos por chave; reaparecimento descontínuo invalida todos os blocos daquela chave, inclusive o primeiro. Malformados com chave extraível integram e invalidam o bloco; sem chave, são barreiras. Não descartar registros para criar adjacência.
- **Pausas são permitidas em prefixo, preposição e sufixo**, preservadas em suas posições. Maqaf não habilita nem impede a regra. Não confundir o sinal visível em 1:8 com atnah; o ponto ali decorre do fim do versículo.
- Não exigir verbo regente, tradução do verbo, nome próprio, glosa inglesa ou referência bíblica específica. A fonte demonstra a ligação preposição–pessoa; o papel contextual pode ser trato ou companhia.

## 3. Matriz conjunta e nova precedência

Ler as duas traduções efetivas da **mesma visão anterior às realizações contextuais**, antes de capitalização/montagem. A única entrada positiva neste ciclo é:

| Preposição | Sufixo | Nova tradução da preposição | Nova tradução do sufixo |
|---|---|---|---|
| exatamente `com` | exatamente `meu` | `-` | `comigo` |
| qualquer outro par | qualquer outro valor | original | original |

Decisão **atômica no par**: reconhecer fonte e validar ambos os preenchimentos antes de autorizar qualquer escrita. Falha de uma guarda preserva os dois campos; não omitir com primeiro para depois decidir o pronome.

Exclusões explícitas, sem tentativa de reparar:

- Preposição ou sufixo ausente/vazio é lacuna; `-` é omissão. Se qualquer um já estiver nesses estados, conservar ambos. Não preencher lacuna, reconstruir preposição ou desfazer omissão editorial.
- Preservar `com/mim`: embora seja candidato linguístico possível à fusão, não está autorizado por esta matriz mínima. C5/C6 não geram esse par; não criar cascata para torná-lo elegível.
- Preservar preposições `Com`, espaços extras, `junto de`, `para com`, `comigo`, `para`, `entre` e demais locuções/textos personalizados.
- Preservar sufixos `Meu`, `minha`, `eu`, `me`, `mim`, `comigo`, nomes, locuções e variantes com espaços. Não analisar intenção editorial ou recortar palavras.
- Preservar integralmente **`-/comigo`, `comigo/-`, `com/comigo`, `-/meu`, `com/-`, `comigo/meu`**. Somente a primeira é a saída canônica escolhida; a outra alocação não é normalizada, e os pares parciais não são completados. Estabilidade de `-/comigo` decorre de abstenção na segunda aplicação, não de autorização para modificar um `-` previamente preenchido.

**Nova exceção de reprodução literal sobre dois componentes:** 5973/5978 e 2967a estão preenchidos. C7 autoriza conjuntamente a supressão da emissão separada de `com` e a substituição de `meu` por `comigo`, somente sob a matriz. Isso não é autorização herdada de C3–C6 nem supressão de significado como C1: **a preposição e a pessoa continuam semanticamente representadas em comigo**.

### Prefixo C

A tradução efetiva do prefixo **não é guarda da fusão**. Preservá-la literalmente, inclusive texto personalizado, vazio ou `-`; não fabricar `e` nem desfazer omissão. A conjunção pertence a outro segmento e não é absorvida. A entrada real `e` continua `e`, produzindo `e comigo`. Estados alternativos do prefixo exigem controles sintéticos de preservação, não declaração de correção da conjunção.

## 4. Alocação, rastreabilidade, pausa e cobertura

**Alocação obrigatória:** preposição recebe omissão explícita `-`; sufixo recebe `comigo`. Não usar campo vazio como omissão e não trocar a alocação entre execuções.

Conservar ambos os registros e todos os campos fora de Translation: Ref, Lemma, Morph, Text e Pause. Não fundir os tokens hebraicos, mover referência, concatenar texto-fonte ou atribuir todo o significado exclusivamente ao sufixo. O relatório posterior deve ligar as duas referências ao mesmo resultado conjunto C7-WITH; não exige nova coluna de proveniência persistida.

A montagem vigente agrega as pausas da palavra após processar seus segmentos. Portanto, `Pause=true` na preposição agora omitida continua produzindo a pausa depois de comigo. Manter a política final de versículo, inclusive conversão de pausa final em ponto; não emitir sinal isolado, duplicado ou no meio da forma fundida. Cobrir pausas em todos os segmentos permitidos.

Nos dois casos reais, os dois componentes já eram preenchidos. `-` continua contando como traduzido: cobertura permanece **1.883/2.041**, embora cada par passe de dois vocábulos a um. Não contar a fusão como tradução de lacuna nem confundir vocábulos, campos, pares e versículos.

## 5. Integração e conflitos de escrita

Reconhecimento e índices pertencem ao hebraico; **forma `comigo` e matriz conjunta ficam em função restrita de `tools/biblia/portuguese`**, autorizadas aqui sem novas tabelas. A composição codifica a supressão técnica pela omissão vigente; não levar palavras portuguesas nem convenções de montagem ao reconhecedor fonte.

Calcular C3/C4/C5-C6 e C7 sobre **a mesma visão de glosas anterior às realizações**, após C1/C2, usando sempre todos os tokens originais. A fusão retorna resultado conjunto autorizado ou abstenção; acumular os dois campos antes de qualquer atribuição e aplicar depois de terminar os cálculos. Não usar valor produzido por outra regra como entrada.

Adaptar privadamente a lista de alterações por índice para permitir escrita no hospedeiro e no sufixo. **Todos os índices escritos devem ser disjuntos**, não apenas sufixos. O prefixo C nunca integra as escritas C7. Não usar última regra vence; conflito inesperado de escritas é erro de execução antes das atribuições, não autorização para sobrescrever. Testar a disjunção com as famílias anteriores no mesmo vetor.

Não ampliar os lemas/pessoas/prefixos C1–C6, montar parser geral, restaurar Agree ou mudar conjugação, TSV, montador e tabelas. Documentar a precedência conjunta e a alocação canônica na documentação da montagem.

## 6. Manifesto fechado sobre baseline C6 publicada

Usar baseline identificada pelos hashes do parecer BILINGUE C7, preservando cópia antes da implementação. Referências são evidência de aceitação, não condições no programa.

| Par | Campo Translation | Antes | Depois |
|---|---|---|---|
| 1:8 | `RUT.1.8.19.2`, preposição | `com` | `-` |
| 1:8 | `RUT.1.8.19.3`, sufixo | `meu` | `comigo` |
| 1:11 | `RUT.1.11.7.1`, preposição | `com` | `-` |
| 1:11 | `RUT.1.11.7.2`, sufixo | `meu` | `comigo` |

**Dois pares elegíveis/modificados, quatro campos, dois versículos.** Preservar o quinto segmento das palavras, `RUT.1.8.19.1 = e`, integralmente; preservar `Pause=true` em `RUT.1.11.7.1`. Resultado local esperado: 1:8 termina **`e comigo.`**; 1:11 conserva **`ireis comigo;`**. Não emitir `com comigo`, `com mim`, resíduo transliterado ou pontuação extra.

Comparação integral: **2.037 registros restantes iguais**, demais campos dos quatro afetados intactos, 2.041 registros no total e tokens/dados linguísticos em disco preservados. **83 versículos idênticos**; apenas 1:8 e 1:11 mudam pela fusão. A contagem de vocábulos emitidos cai em dois no total; cobertura por segmentos não muda. Verificar consistência dos formatos compartilhados.

## 7. Controles e testes exigidos

### Controles reais

- Dos sete Sp1cs preposicionais antes excluídos de C5/C6, somente os dois com recebem autorização nova C7. Os **cinco restantes** (três em, um entre e um de) permanecem intactos. `RUT.1.17.15.2` continua `meu`; não corrigir a contraparte Sp2fs nem o juramento.
- Preservar `com ela` (1:7, 1:18, 1:22), `com ele` (duas vezes em 2:19), `com seu` (1:8, 2:4, 1:10), todos os Sp1cp e demais pessoas. 854/R + Sp1cs sintético não entra.
- Preservar complementos nominais `com rapariga meu` (2:8), `com rapariga dele` (2:22; 3:2), `com sogra dela` (2:23), preposições encadeadas de 4:10 e 854/To de 4:5. Não saltar o nome nem apagar participantes.
- Preservar 20 Sp1cs nominais, três verbais/5204a, sujeitos de infinitivo, particípios, numerais e pronomes livres. `Senhor meu` e `filha meu` não viram comigo.
- Manter C1: 35 omissões e dez controles 854/Sd; C2: três ganhos, quatro explícitos e cinco afirmativos; C3: 56 nominais; C4: 30 preposicionais de terceira pessoa; C5: três 413/mim; C6: 16 3807a/mim. Nenhum campo desses grupos é alvo C7.
- Preservar integralmente 2:18, 1:20–21, 2:21, 3:11 e genealogia. C7 não resolve relativas, nomeação, pertencimento ou pontuação desses controles.

### Controles sintéticos

1. Ambos os lemas 5973/5978 com e sem 2050b/C; outras referências, regentes ou nenhum verbo adjacente. Mesmos papéis morfológicos sem lista de versos/personagens. Os padrões cruzados não são ganhos observados no corpus.
2. Alterar isoladamente idioma, R/Rd/To, lema da preposição/sufixo, Sp1cs/Sp1cp/outros códigos, conjunção, índices e chave. Rejeitar prefixos adicionais, artigo/nome/verbo interposto, registros omitidos/vazios interpostos, sufixo não final, palavras descontínuas e malformados. Não alterar helpers para ampliar regras antigas.
3. Cobrir toda a matriz conjunta, com falha independente em cada componente: **ambos permanecem**. Testar especialmente com/mim, com/comigo, -/meu, com/-, comigo/meu, vazio/meu, com/vazio, caixa/espaços e locuções. Confirmar -/comigo estável e comigo/- preservado por abstenção, sem relocalização.
4. Prefixo com tradução regular, personalizada, vazia ou omitida permanece byte a byte, sem impedir a fusão quando o par é elegível; manter seu efeito de emissão/transliteração/omissão vigente.
5. Pausa no prefixo/preposição/sufixo, começo/fim de verso e palavra seguida de outra: uma emissão de comigo, pausas nos metadados originais e pontuação vigente. Testar serialização/leitura TSV, cobertura e ausência de espaços duplicados ou transliteração do segmento tecnicamente omitido.
6. Intercalar todas as regras e preservar entrada e glosa usadas como fonte das decisões. Verificar dois índices por fusão, disjunção global, erro explícito antes de qualquer atribuição em conflito inesperado e repetição idempotente. Manter suítes C1–C6.

### Aceitação linguística posterior

Em 1:8, comigo deve recuperar a pessoa com quem se agiu, sem convertê-la em agente adicional nem eliminar a coordenação com os falecidos. Em 1:11, deve recuperar companhia de quem fala no deslocamento. Preservar pessoa e número, sem acrescentar gênero ou mesma. A pergunta inicial, a bênção, `o que morrem`, a existência posterior e demais relações continuam pendentes; não declarar os versículos inteiros resolvidos.

## 8. Reavaliação explícita de Mará e demais riscos C6

LEIGO fornece agora uma leitura concorrente concreta de **`chamai para mim Mará` como convocação de outra pessoa em favor da falante**. LETRAS distingue pessoa nomeada de destinatário/beneficiário; BILINGUE e GRAFOS confirmam que a relação original é atribuir nome à própria locutora. Portanto, **não há baixa de nomeação nem ganho semântico a presumir nessas ocorrências**. A maior familiaridade de mim pode mascarar a relação errada.

Essa evidência reforça o risco expressamente registrado e aceito em C6; não demonstra, por si, que a relação correta antes estivesse recuperável e tenha sido perdida agora, nem mudança adicional fora daquele contrato. **Mantenho a aprovação C6 somente formal, sem ampliar sua certificação semântica e sem alterar sua política neste ciclo.** Restaurar para meu não resolve a nomeação. Não criar exceção por Noomí/Mará, referência ou verbo próximo dentro de C7.

Nomeação 1:20–21, existência/hipótese 1:11–12 e pertencimento/citação 2:21 seguem pendências de construção. Em 2:21, mim não distingue Rut no relato de Bôaz na citação. A validação C7 deve registrar sua preservação e não contabilizá-las como ganhos. Evidência futura de deterioração além do limite C6 deve voltar como decisão separada com regra reutilizável e manifesto próprio; não ocultar revisão de C6 dentro da fusão.

## 9. Encaminhamento

Domínio, prefixo opcional, matriz conjunta, alocação, atomicidade, conflitos, pausas e manifesto estão decididos. O ARQUITETO pode definir a API mínima para essa única fusão; não há pendência linguística para iniciar o design. Entre/mim, outras fusões/pessoas/lemas e correções oracionais ficam adiadas. Código, dados e gen não são alterados nesta especificação; não preencher tabelas.

## 10. Resultado da validação

C7-WITH aprovada localmente, sem correção adicional solicitada. A comparação independente confirmou os dois pares na alocação preposição `-` / sufixo `comigo`, exatamente quatro campos alterados, 2.037 demais registros e 83 versículos idênticos. O prefixo `e` permanece em 1:8, que termina `e comigo.`; a pausa continua no hospedeiro original de 1:11, com emissão `ireis comigo;`. Cobertura 1.883/2.041 inalterada e controles C1–C6 preservados.

O ganho é da expressão de trato/companhia com a primeira pessoa; não resolve a bênção, a pergunta ou a existência subsequente. Nomeação/pertencimento C6 continuam pendências sem aprovação semântica adicional. Casos sintéticos de entrada parcial, prefixos alternativos e conflitos não são demonstrados integralmente pelos dois exemplos reais.
