# Especificação — retomada do ciclo 9

- **Rodada:** 2026-12-29_09-19; protocolo atualizado em `83cf50e`.
- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Estado:** **aprovada após validação final independente de LEIGO, LETRAS e BILINGUE**, consolidada em 2026-12-29_09-52, sobre implementação `d56cdf4`. Ganho demonstrado de ação + destino em RUT 3:3/6; [síntese final](../reviews/LINGUISTA_ESPECIFICADOR/cycle_9_2026-12-29_09-52.md). A aprovação não abrange a visita inteira, nascimento/filiação ou relativas gerais.
- **Problema selecionado:** **deslocamento descendente até a eira, na orientação e no cumprimento**, incluindo verbo, ligação de destino e determinante português.
- **Identificador:** `C9-DESCENT`. Um problema narrativo, não dois microciclos de verbo e preposição.

## 1. Evidência e benefício esperado

Lidos os pareceres da retomada [LEIGO](../reviews/REVISOR_LEIGO/cycle_9_2026-12-29_09-19.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_9_2026-12-29_09-19.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_09-19.md), [ARQUITETO](../reviews/ARQUITETO/cycle_9_2026-12-29_09-19.md) e [AUX](../GRAPHS/cycle_9_2026-12-29_09-19.txt), além das instruções atuais.

O leitor encontra `cairás o eira` (3:3) e `caiu o eira` (3:6), permitindo imaginar ordem de cair ou queda acidental. O resultado deve permitir reconhecer **a orientação para descer a um destino e a execução desse deslocamento**, sem tornar a eira objeto derrubado. Não se promete explicar o objetivo inteiro da visita, o pedido conjugal ou a negociação do capítulo 4.

Exemplos de avaliação, nunca saídas consultadas por referência:

| Contexto | Antes | Efeito composto esperado |
|---|---|---|
| Instrução em 3:3 | `cairás o eira` | `descerás para a eira` |
| Cumprimento em 3:6 | `caiu o eira` | `desceu para a eira` |

A preposição escolhida é **para**, evitando acrescentar um mecanismo geral de crase. `Descer` vem do sentido lexical; `para` realiza o destino; `a` realiza o artigo da fonte segundo o gênero do nome português; `eira` continua tradução lexical independente do nome. Não armazenar a locução completa descer para a eira como equivalente verbal.

### Fundamentação adicional conferida nesta especificação

- BDB local, `BrownDriverBriggs.xml`, entrada `j.dh.aa`, qal 1c: descida à eira com acusativo direcional. A mesma entrada documenta outras extensões de ירד; não é autorização para tratar todo uso como movimento físico.
- Na cópia oficial já retida pela auditoria, `WLC/lowfat/08-Rut-003-lowfat.xml`, revisão `47db250bd55d0d8577f2a94fba114ef16c35b23c`, conferi as duas construções: **cl/V-ADV**, verbo diretamente com `role=v`, e **np/DetNP com role=adv**, contendo artigo Td e nome 1637/Ncbsa. A combinação de valência lexical documentada e constituinte adverbial, não role=adv sozinho, sustenta destino.
- A identidade das folhas segue WordID/xml:id. As auditorias 08-57 já verificaram o alinhamento lexical de RUT 3; não se usaram campos de domínio/sentido derivados da UBS.
- Varredura somente de leitura de todo o TSV fixado: **somente dois versículos contêm simultaneamente 3381 qal e 1637**, os dois de Rute. Essa busca é um limite superior de candidatos lexicais, não substitui reconhecimento da construção pela árvore. O nome 1637 aparece em 32 segmentos globais, cujos outros contextos não recebem a realização de destino desta regra.

## 2. Por que não trocar globalmente o glossário

3381/qal tem 307 ocorrências; hiphil, 67; hophal, seis. ISA 15:3 é figurativo de pranto; PSA 7:17 usa imagem de violência que recai; JOS 18:16 tem fronteira, não pessoa, como participante. Hiphil causativo e hophal não podem herdar uma mudança intransitiva não auditada.

**Não alterar o preenchimento global 3381/qal=cair neste pacote.** Corrigir o sentido direcional reconhecido por dados de construção reutilizáveis; fora dele, manter o comportamento anterior e registrar as outras ocorrências como não corrigidas. O valor global atual não é considerado adequado por essa preservação: sua revisão ampla permanece pendente, inclusive as passivas derivadas. Assim, a nova seleção não alimenta acidentalmente o fallback hophal.

A seleção lexical pelo nome eira é justificável como construção atestada no léxico, **não como correspondência com uma frase hebraica completa**. Nenhuma linha contém sequência de palavras traduzidas, referência bíblica, personagem, forma flexionada dos dois versos ou texto original a casar. A ligação sintática e a flexão continuam calculadas a partir da fonte.

## 3. Dados linguísticos autorizados

Criar dados reutilizáveis de seleção/construção e realização, em arquivos com nomes e campos ingleses definidos no design, contendo os seguintes fatos e apenas estes para o novo domínio:

1. **Fonte/construção:** hebraico, lema verbal 3381, classe verb, tronco qal; sentido de deslocamento descendente; complemento nominal adverbial não preposicionado, com cabeça lexical 1637/noun, interpretado como destino nesta construção. Evidência: BDB `j.dh.aa`, qal 1c, e estrutura oficial auditada.
2. **Realização portuguesa desse sentido:** base infinitiva `descer`; relação de destino realizada pela preposição `para`. Não embutir o nome ou sua forma definida na base verbal.
3. **Dado nominal português:** lexema `eira`, gênero feminino, singular `eira`. Não derivar o gênero português de `b` em Ncbsa nem de terminação ortográfica. A realização definida singular feminina usa `a`.

Essas linhas fornecem lema/sentido, valência, preposição e morfologia nominal; não são um banco de passagens. O mesmo registro de realização pode servir a outras construções lexicalmente auditadas no futuro, sem ampliar agora o domínio. O design deve fixar esquema, validação e precedência determinística, evitando múltiplas regras incompatíveis para a mesma ocorrência.

Não há necessidade demonstrada de preencher descer.yaml: verificar as formas regulares produzidas e a grafia desça em controle técnico, sem criar arquivo vazio apenas para o ciclo. Não alterar cair.yaml, dar.yaml, entradas de ילד, נפל ou נשא. A autorização de tabelas não exige preenchimentos desnecessários.

## 4. Evidência sintática mínima e reconhecimento executável

Esta regra **requer consulta à árvore oficial alinhada**; não implementá-la como janela de tokens. Incorporar somente o suporte necessário para recuperar membros e papéis da construção, sem classificar relativas ou resolver correferência.

### Proveniência e alinhamento

- Mesma revisão MACULA fixada no projeto. Recurso lowfat obtido pelo mecanismo de fontes, em função dos livros/capítulos solicitados, nunca um path RUT 3 codificado na regra. O design deve definir obtenção/cache/verificação e funcionamento sem rede quando o recurso já estiver disponível; cópia temporária da auditoria não é dependência de produção.
- As folhas participantes precisam resolver univocamente por `xml:id = WordID`, com idioma, lema normalizado segundo o importador vigente, morfologia e texto compatíveis com os tokens. Registrar origem e hash do recurso utilizado. Não decodificar identidade por posição de caractere nem reparar ID por proximidade.
- Preservar ordem original dos tokens; árvore fornece conjuntos de folhas, não ordem de emissão. Não importar campos lexicográficos de sentido para decidir destino. `subjref`, `participantref` e frames não são necessários ao predicado escolhido e não justificam explicitar Rut/Noomí na saída.
- Fonte obrigatória indisponível, inválida, de versão incompatível ou falha de alinhamento é erro diagnóstico antes da persistência da **nova glosa do livro afetado**. Não gravar/substituir seu `2-glossed` nem gerar/substituir suas saídas nessa execução a partir de evidência inválida, glosa parcial ou fallback silencioso. Construção válida fora do domínio sofre abstenção normal.
- **Limite de persistência confirmado ao ARQUITETO:** é permitido que `importBook` já tenha gravado `1-tokens` a partir da fonte vigente antes da falha em `glossBook`. Não se exige transação ou rollback do build inteiro, nem reversão de outros livros concluídos. Preservar artefatos anteriores do livro afetado, se existirem, sem apresentá-los como resultado novo validado; interromper a etapa dependente e informar o erro. Não montar saídas usando um `2-glossed` antigo como se fosse o resultado bem-sucedido dessa execução. O requisito é impedir persistência/publicação de uma correção sem evidência, não impedir a importação independente dos tokens.

### Domínio fechado da construção

Todos os requisitos são cumulativos:

1. Um constituinte `wg class=cl rule=V-ADV`, com **exatamente dois filhos de conteúdo**: folha verbal diretamente `role=v`, e grupo `role=adv class=np rule=DetNP`. Nenhum S/O/PP ou outra oração dentro desse cl é admitido.
2. Verbo H/3381 de qal **finito**: código completo `Vq` + modo p/q/i/w + pessoa/gênero/número válido. Terminações admitidas: 1cs/1cp; 2ms/2fs/2mp/2fp; 3ms/3fs/3cs/3mp/3fp/3cp. Não inferir gênero natural; excluir imperativo, infinitivos, particípios, jussivo/coortativo e códigos desconhecidos neste recorte. A realização mantém o mapeamento temporal vigente; em Rute, q é instrução prospectiva e w narrativa.
3. Grupo adverbial com **exatamente duas folhas diretas**, nesta ordem fonte: H/1886a/Td e H/1637/Ncbsa. Não aceitar preposição, marcador de objeto, sufixo, coordenação, relativo, outro nome ou modificador no grupo. O grupo é um único vocábulo-fonte de dois segmentos; sua função não é deduzida apenas por estar perto do verbo.
4. A árvore deve ligar exatamente esse verbo e esse grupo como filhos da mesma oração; as folhas, mapeadas ao vetor, devem ser contíguas. Palavra verbal completa: verbo sozinho ou 2050b/C + verbo; conjunção externa ao cl, se presente, não é consumida. Palavra nominal imediatamente seguinte, diferença numérica de palavra 1, no mesmo versículo. O salto existente antes do verbo em RUT 3:3 não é lacuna dentro da construção.
5. Validar integridade das palavras envolvidas: referências de cinco partes válidas, livro não vazio/sem espaços, componentes numéricos positivos ASCII, índices consecutivos desde 1, idioma H em todos os segmentos; chaves repetidas em blocos descontínuos ou malformados invalidam o reconhecimento. Não pular segmentos omitidos, lacunas ou registros inválidos.
6. Pausas são preservadas; podem ocorrer na palavra verbal ou nominal, sem mover atnah. A ausência de Pause não demonstra sintaxe; a árvore é indispensável. Maqaf não é uma guarda de sentido. Em Rute, a pausa final do destino permanece após eira.

Esse domínio é deliberadamente restrito à construção lexical auditada e à estrutura V-ADV/DetNP. Não significa que todo adv nominal seja destino, nem que todas as descidas de ירד requeiram eira ou sujeito humano. Casos não representados continuam fora até revisão própria.

## 5. Realização, precedência e atomicidade

Sobre a construção reconhecida, ler os dados anteriores às mudanças contextuais:

- Lookup da base verbal precisa ser o valor atual **cair** ou o valor já corrigido **descer**, exatos; a seleção de sentido autorizada usa descer antes de conjugar. Texto personalizado/literal, omissão, lacuna ou outra base implica abstenção da construção inteira, não uma atualização parcial.
- Nome deve estar traduzido exatamente **eira**. O dado nominal precisa fornecer gênero feminino singular sem conflito; caso contrário, diagnóstico ou abstenção conforme se trate de dado inválido ou entrada fora do domínio. Não alterar a tradução do nome.
- Artigo efetivo exatamente **o** ou **a**: realizar no mesmo segmento **para a**, composto da preposição de destino e artigo feminino. Campo já `para a` permanece estável. Qualquer locução personalizada, vazio, - ou outro valor preserva o conjunto por abstenção. Não cortar strings ou duplicar preposição.
- A conjunção, se presente, permanece literal, inclusive sua omissão/lacuna; não fabricar e. Forma verbal explícita adequada de descer, se houver em configuração de teste, mantém precedência normal da tabela sobre a regra; o complemento direcional não integra a tabela verbal.
- **Decisão conjunta:** aprovar base verbal, artigo e nome antes de escrever o verbo ou o artigo. Falha de guarda conserva ambos os alvos. Não produzir descer o eira nem cair para a eira como meia aplicação da melhoria.
- Alvos: somente Translation da folha verbal e da folha Td. Não alterar C1/853, nome, fonte, referência, pausa, ordem/quantidade ou outro segmento. A tradução composta para a é realização de construção, não prova de um morfema hebraico para presente no texto.
- Calcular sobre visão estável da fonte e glosas; não usar texto produzido por C3–C8 como evidência. Conflito de escrita/índice inválido impede aplicação/persistência, inclusive sobreposições com regras anteriores. Não depender só do lote atual para detectar eventual escrita prévia C1.

O design deverá escolher o transporte mínimo de construção e o ponto de seleção lexical anterior à conjugação, sem duplicar lookup ou criar parser de português. O mapeamento de sentido é independente do português; descer/para/a e gênero de eira ficam nos dados e realização portugueses. Não restaurar Agree geral ou concordância por vizinhança.

## 6. Manifesto e consumidores compartilhados

Baseline: artefatos C8, identificados no parecer BILINGUE 09-19. A entrada global do glossário 3381/qal e suas passivas ficam intactas: **o domínio novo é contextual**, não 307 substituições cegas.

| Referência de avaliação | Antes | Depois esperado |
|---|---|---|
| `RUT.3.3.8.2` | cairás | descerás |
| `RUT.3.3.9.1` | o | para a |
| `RUT.3.6.1.2` | caiu | desceu |
| `RUT.3.6.2.1` | o | para a |

As referências não são seletores. Esperam-se **quatro campos de Translation em dois versículos**, 2.037 demais registros e 83 demais versículos idênticos na baseline atual; cobertura por segmentos 1.883/2.041 inalterada. Metadados, tokens e quatro folhas verbais/nominais pertinentes conservam identidade. Os dados novos têm hashes novos autorizados; não exigir imutabilidade de tabelas deliberadamente criadas.

Antes da implementação, congelar o inventário completo dos consumidores da nova construção no TSV integral: 3381/qal (307), outros troncos (67 hiphil, seis hophal), os 32 nomes 1637 e todas as coocorrências de ambas as chaves. A varredura desta especificação encontrou apenas RUT 3:3/6 como coocorrências; recontar e explicar divergências antes de ampliar o manifesto. Classificação estrutural dos dois candidatos exige árvore, não só coocorrência.

Não há alteração de infinitivo português compartilhado global nem tabela verbal existente: nenhuma entrada de cair, portar, dar, gerar ou descer de outro lema recebe revisão por string. A auditoria precisa comprovar também consumidores indiretos: hophal vazio de 3381 continua derivado da base global anterior, não do sentido direcional de outro token. Isso preserva comportamento, não aprova a qualidade antiga desses passivos.

### Controles de fidelidade e generalidade

- RUT 2:10 נפל/5307 conserva caiu e a cena corporal; RUT 3:18 conserva seu uso figurado ainda pendente. Nenhuma troca global de cair.
- JOS 18:16, fronteira que desce: reconhecer que não é obrigatório sujeito humano; fica fora da construção específica. ISA 15:3 (pranto) e PSA 7:17 (violência sobre cabeça) não recebem destino fabricado. GEN 37:25 hiphil não vira descida intransitiva.
- Todos os outros 1637 permanecem fora da nova realização se não houver o vínculo lexical/sintático aprovado. Eira em construção de outro verbo não recebe para a por ser um lugar.
- Preservar todos os resultados C1–C8, nomeação/relativas ainda pendentes, verbos e pronomes depois do destino em 3:3/6, e genealogia. Não adicionar nomes de personagens por subjref.

## 7. Nascimento/filiação: candidato adiado com motivo preciso

Não selecionar ילד nesta rodada. Corrigir nascer/gerar exige pacote relacionado coerente: objeto verbal de 4:15, troca de sujeito após Yehvá em 4:13, pual de 4:17 sem transformar Noomí em mãe e enquadramento hipotético de 1:12–13. A auditoria demonstrou as dificuldades, mas não forneceu predicado seguro para a hipótese nem classificação de sentido materno aplicável aos contraexemplos externos.

Qal=dar à luz global é refutado por GEN 4:18 e usos metafóricos; qal=gerar é alternativa abrangente, mas ainda pode fortalecer notícia factual indevida em 1:12. Preencher pual=nascer exige avaliar contextualmente seus 25 consumidores, não apenas enumerá-los. Alterar qal também alcançaria nifal/hophal vazios. Não deixar esses efeitos previsíveis para validação como surpresas.

Próximo trabalho desse candidato: análise de modalidade e valência reutilizável, auditoria completa dos consumidores dos troncos que forem editados e construção de objeto em 4:15. Não preencher dados de nascimento nesta especificação nem prometer melhoria do desfecho familiar por uma troca pontual.

## 8. Verificação e validação final obrigatórias

### Antes do build

- ARQUITETO deve confirmar leitura versionada/alinhamento dos nós V-ADV/DetNP e viabilidade do plano de realização atômico. Se o suporte mínimo não couber ou houver divergência na árvore, devolver via coordenador; **não substituir evidência por adjacência**. Essa é a negociação técnica necessária, não permissão para improvisar reconhecimento.
- Testar dados reutilizáveis, seleção de sentido e base global separadas; duas formas reais e controles de conjugação regular. Verificar descerás/desceu/desça; não salvar formas flexionadas por verso.
- Testar árvore adversa: mesmo texto linear sob O/S/PP, grupo com artigo/nome interposto, nome de outro lema, tronco diferente, palavra inválida, folha desalinhada/duplicada, ordem XML diferente da textual, fonte faltante e conflitos de regras. Somente a evidência completa autoriza destino.
- Testar entradas explícitas/lacunas/omissões/locuções nos três componentes, atomicidade, pausa em posições pertinentes e idempotência; preservar todos os metadados e contratos anteriores. Dados de gênero não podem se propagar para todo nome próximo.

### Depois da implementação

Preservar baseline, executar verificações técnicas e regenerar pelo fluxo normal. Comparar manifesto, consumidores globais, dados e formatos. Os contadores são controles, não medida de benefício.

**Solicitar três pareceres finais independentes antes da síntese do especificador:**

- **LEIGO:** ler 3:1–8 antes/depois, com destaque para instrução e cumprimento: Rut foi orientada a cair ou a deslocar-se? Para onde? 3:6 realiza o mesmo tipo de ação? Houve leitura nova de derrubar a eira? Não exigir que explique o pedido/negociação ainda fora do escopo.
- **LETRAS:** avaliar as duas construções completas de movimento, flexão, regência e determinante; confirmar que para a eira é destino, com ordem/pausa adequadas. Ler a continuação para não atribuir a descida à sogra por reparação da frase seguinte.
- **BILINGUE:** validar direção, participante, estatuto de instrução versus narrativa e destino, além de todos os consumidores efetivamente reconhecidos e controles externos. Avaliar se a entrada de construção não captura pranto, causa, queda, objeto movido ou outra função.

Aceitar somente com ganho demonstrável em **ação e destino**, preservando contraste com queda. Uma oração mais fluente que crie deslocamento/destino errado é regressão e exige correção/recorte antes da publicação; não basta registrar ressalva. Se os revisores não recuperarem o benefício escolhido, revisar com ARQUITETO/DESENVOLVEDOR e repetir a avaliação afetada.

## 9. Alcance da retomada

O bloqueio das relativas gerais permanece em `cycle_9.md`, preservado como decisão histórica específica, sem paralisar este candidato lexical/construcional. Esta retomada não aprova o pacote de nascimento nem promete resolver negociação, propósito da visita, proibições, sujeitos de outras orações ou todas as ocorrências de ירד.

As tabelas autorizadas são revisáveis e devem ser auditadas; a restrição vigente é contra copiar frases/versos, não contra dados lexicais. Nenhuma implementação, dado, build, commit ou push é executado por esta entrega documental.

## 10. Resultado da validação final — 09-52

Recebidos e lidos os três pareceres independentes antes da consolidação:

- [LEIGO](../reviews/REVISOR_LEIGO/cycle_9_2026-12-29_09-52.md): reconhece a orientação de Noomí a Rut para descer à eira e seu cumprimento; deixa de precisar reconstruir uma queda como deslocamento e não atribui a descida à sogra.
- [LETRAS](../reviews/REVISOR_LETRAS/cycle_9_2026-12-29_09-52.md): confirma relação sintática de destino, determinante feminino, flexões de orientação/narrativa e continuidade contextual, sem aumento da leitura de sogra como executante.
- [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_09-52.md): confirma direção, destino, participante e estatuto dos eventos pela fonte, árvore e valência lexical; verifica consumidores compartilhados e não identifica leitura incorreta nova no domínio examinado.

**C9-DESCENT aprovado para o objetivo selecionado.** As perguntas sobre ação, executante contextual, destino e correspondência orientação–cumprimento receberam respostas convergentes. O ganho não é apenas formal: os dois trechos agora expressam o mesmo tipo de movimento com um destino sustentado pela fonte, em vez de queda/acidente ou objeto derrubado. Nenhuma divergência ou regressão impeditiva foi identificada pelos três revisores nesse recorte e nos controles examinados.

A [validação técnica](../cycles/cycle_9_resumption_validation.md) e a comparação independente BILINGUE confirmam quatro campos alterados, dois versículos, 2.037 registros e 83 versículos restantes iguais, metadados preservados e cobertura 1.883/2.041. Esses números delimitam o efeito; não fundamentam por si o juízo de qualidade. O loader de produção utilizou a fonte oficial fixada; as 400 folhas de RUT 3 e o inventário global de 412 consumidores foram conferidos, com somente duas coocorrências que também satisfazem a estrutura.

Os dados novos compõem verbo, relação, artigo e nome separadamente; não armazenam frase traduzida. O glossário global e os passivos derivados ficam fora da alteração, sem aprovação lexical tácita de suas saídas antigas. A não incidência externa foi sustentada pelo inventário/domínio e pela auditoria do fluxo, não por uma geração comparativa de todos os livros.

Permanecem elipses de sujeito recuperadas pelo contexto, a continuação irregular de 3:6, a proibição de 3:3, o propósito da visita, a alternância de ações em 3:7–8 e a negociação posterior. Essas pendências já existiam; os revisores não encontraram reforço de uma leitura incorreta causado pela solução. Nascimento/filiação continua adiado e o bloqueio específico das relativas gerais permanece. A publicação e seus procedimentos pertencem à coordenação/PUBLICADOR; esta aprovação não executa nem certifica essa fase.
