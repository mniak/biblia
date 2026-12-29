# Especificação de decisão — ciclo 9

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-51.
- **Atualização final após auditorias:** 2026-12-29_08-57.
- **Base informada e examinada pelos revisores:** `6f0b979`, resultado publicado de C8.
- **Estado:** **bloqueio mantido após auditoria sintática e técnica**; há sintaxe real e parcialmente alinhável, mas não evidência suficiente de tipo de referente/função interna para liberar a realização. Nenhum incremento autorizado.
- **Candidato examinado:** realização de relativa nominal após 853/To omitido por C1.

## 1. Decisão

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_9_2026-12-29_08-51.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_9_2026-12-29_08-51.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_08-51.md), [GRAFOS](../GRAPHS/cycle_9_2026-12-29_08-51.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_9_2026-12-29_08-51.md) e as instruções vigentes.

Conclusão atual incorpora as auditorias [BILINGUE 08-57](../reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_08-57.md) e [ARQUITETO 08-57](../reviews/ARQUITETO/cycle_9_2026-12-29_08-57.md), com decisão final registrada no [parecer LINGUISTA_ESPECIFICADOR 08-57](../reviews/LINGUISTA_ESPECIFICADOR/cycle_9_2026-12-29_08-57.md). As evidências externas são as auditadas nesses relatórios; esta atualização não declara nova inspeção independente de todo o recurso.

**Não aprovar `853/To + 834/Tr → o que`, nem um subconjunto escolhido por referência, verbo português, gênero/aspecto verbal ou janela arbitrária.** Há diagnóstico linguístico forte de complementos mal realizados, mas não foi demonstrado um predicado executável que distinga as funções relevantes de modo reutilizável nos dados consumidos pelo programa.

O impedimento não é falta de toda sintaxe ou de ponto de extensão: é **insuficiência de classificação semântica e de vínculos internos/retomadas validados, com resolução de identificadores ainda incompleta**. Árvores de constituintes, funções externas e alguns participantes existem na versão MACULA fixada, mas não bastam para escolher entre o que, quem/com quem e conteúdo. Acrescentar “o” pode alterar a interpretação do referente; não é equivalente aos ajustes de forma pessoal dos ciclos anteriores.

Também não há nesta rodada outro incremento já auditado o suficiente para substituir o candidato. Contrações, nomeação, pertencimento e proibições explícitas não recebem autorização por estarem pendentes. **C9 não tem manifesto de alterações aprovado, implementação ou melhora a validar.** A suspensão é uma decisão concreta, não um ciclo implementado com zero mudanças.

## 2. Evidência que impede a regra curta

Inventário documentado por BILINGUE: 42 ocorrências 834/Tr em Rute, sendo cinco imediatamente após 853/To, sete após 3605/כל e 30 em outros contextos. Os cinco pares diretos, com palavras consecutivas e Pause=false, não compartilham um único referente:

| Relativo | Leitura sustentada e distinção necessária |
|---|---|
| `RUT.2.17.7.1` | Produto colhido, objeto externo de bater/debulhar e objeto interno de colher. Ganho local provável com expressão substantiva. |
| `RUT.2.18.7.1` | Produto visto pela sogra, colhido por Rut no contexto. O sujeito externo antes de את não é por isso antecedente do relativo. Ver admite também percepção de proposição. |
| `RUT.2.18.13.1` | Resto transferido à sogra, distinto do produto colhido. Preservar destinatária e ligação de saciedade sem inventar sujeito. |
| `RUT.2.19.15.1` | Leitura pessoal favorecida por עמו e pela identificação subsequente do homem; alternativa de atividade permanece aberta. Não impor “o que fez com ele” nem “quem” sem resolver essa análise. |
| `RUT.3.4.18.1` | Ação/instrução a executar, não objeto físico nem simples afirmação de que uma ação ocorrerá. Conteúdo semântico pode ser realizado por relativa ou interrogativa indireta. |

**Contraexemplo externo documentado:** Números 22:6, MACULA `NUM 22:6!22–25`: 0853/To + 0834/Tr + Vpi2ms + VPsmsa, com referência pessoal a quem é abençoado. A combinação inclui verbo finito e não assegura a leitura não pessoal de “o que”. Os identificadores com zeros são os da fonte, não um novo formato já importado. A análise foi conferida por BILINGUE no UXLC/MACULA; esta especificação se apoia nessa evidência, sem alegar nova auditoria externa independente.

Controles adicionais:

- RUT 2:19, segundo relativo: antecedente humano expresso e retomada por com + sufixo.
- RUT 3:4, primeiro relativo: artigo/nome de lugar entre marcador e relativo, com retomada locativa שם. Não saltar o nome nem transformar lugar em sujeito de deitar.
- RUT 3:16: את + כל + אשר, totalidade de ações; há quantificador interveniente. Conteúdo de relato não equivale automaticamente a completiva declarativa.
- RUT 1:6: primeiro כי causal, segundo introdutor de conteúdo; 1:18 e 3:14 também oferecem controles de conteúdo com כי. Não substituir todos os conectores.
- NUM 5:7: marcador + nome + relativa com antecedente e relativa pessoal preposicionada. Não fabricar adjacência nem usar ausência de nome como prova de não humanidade.

As expressões portuguesas propostas nos pareceres são exemplos de avaliação, não frases a incorporar ao programa. Os cinco pares constituem inventário; **cinco campos em quatro versículos não é uma meta de implementação autorizada**.

### Evidência nova das auditorias 08-57

- Revisão oficial examinada: `Clear-Bible/macula-hebrew@47db250bd55d0d8577f2a94fba114ef16c35b23c`, a mesma fixada pelo projeto. O TSV local contém frame/subjref/participantref; as árvores nodes/lowfat foram consultadas em capítulos selecionados. O importador atual não transporta esses vínculos ou a árvore.
- Os cinco objetos focais de Rute são **OmpRelp**. A árvore separa a sogra como sujeito externo e Rut como sujeito interno em 2:18, e distingue o PP destinatário do objeto de dar. Isso reduz de fato parte da incerteza estrutural anterior.
- **NUM 22:6** tem objeto OmpNP com CL2NP e relativa promovida a sujeito interno: a árvore o distingue legitimamente dos cinco OmpRelp. Continua contraprova à adjacência, mas não é prova de que todo OmpRelp seja não pessoal.
- **GEN 44:1** contém OmpRelp pessoal. **EXO 33:19** contém duas relativas pessoais com o mesmo padrão **OmpRelp → relCL → V2CL**, sem PP ou objeto interno expresso, encontrado também em produtos/ação de Rute. Esse é o contraexemplo decisivo ao filtro estrutural mais estreito.
- **RUT 2:19:** o primeiro עמו não tem participantref/Ref no TSV, lowfat ou nodes; o segundo aponta explicitamente para o nome homem. Não copiar o vínculo do segundo, nem interpretar o vazio do primeiro como ausência linguística de retomada.
- Frame é parcialmente verificado e pode apontar para a cabeça verbal formal do constituinte. A0/A1, classe np, role=o, head ou ausência de argumento expresso **não são etiquetas de humano/produto/ação**. As elipses/objetos compartilhados não têm anotação geral suficiente demonstrada.
- Há alinhamento lexical exato entre folhas lowfat e TSV nos capítulos conferidos, e os 2.041 WordID locais de Rute coincidem com xml:id do TSV. **Isso não garante resolução direta de todos os links de participante:** alguns usam morphId legado.
- O ARQUITETO demonstrou a ponte explícita em nodes para `morphId=080030030123 → m/xml:id=o080030030122`, e para `080020040063 → o080020040072`. Portanto, o primeiro destino não é simplesmente inexistente: falha sua busca direta no TSV. Usar somente ponte documentada e cardinalidade verificada, nunca deslocamento numérico por proximidade. Os demais vínculos não resolvidos fora da cobertura nodes continuam lacuna delimitada.
- A ordem de percurso da árvore pode diferir da ordem textual; representar extensão por conjunto de folhas verificadas, não por intervalo mínimo–máximo presumido. Lowfat seleciona a primeira árvore e reduz nós; a estrutura é baseada em versículos e não resolve toda a ligação de discurso direto.

Hashes, paths, cobertura e limitações constam nas duas auditorias. Nenhuma dessas descobertas autoriza por si implementação ou classificador semântico novo.

## 3. Informação mínima para retomar o reconhecimento

Uma proposta futura deverá demonstrar, para seu recorte, evidência executável das distinções abaixo. Não é obrigatório construir um parser geral ou resolver todo o discurso, mas não se pode omitir a distinção necessária à realização escolhida.

| Informação necessária | Por que importa | Estado atual demonstrado |
|---|---|---|
| Extensão do constituinte externo e sua ligação ao regente | Diferenciar objeto, sujeito nominal anterior e conteúdo; não tomar proximidade como antecedência. | Árvores nodes/lowfat delimitam os objetos focais por dominância e funções. Ainda não consumidas; respeitar descontinuidade e revisão da fonte. |
| Antecedente expresso, suporte quantificado ou referente recuperado | Evitar duplicar núcleo em relativas com nome, ou assimilar כל אשר à relativa sem suporte expresso. | Ramos NpRelp/DetNP e quantificador permitem reconhecer suportes expressos nos controles. Ausência de suporte não classifica o referente. |
| Função interna do referente e retomadas | O objeto externo pode corresponder a participante de preposição, localização, objeto ou ação interna. | Funções V/PP/ADV e alguns links existem. Falta ligação decisiva de lacuna/retomada nos alvos; primeiro עמו de 2:19 não tem vínculo preenchido. |
| Tipo de referente exigido pela realização | Distinguir pessoa, produto, ação e lugar; “informação” não implica sempre que declarativo. | Nenhum atributo/classificador suficiente foi validado na auditoria. EXO 33:19 refuta inferência não pessoal pelo mesmo padrão estrutural curto. |
| Fronteiras e encaixe de orações | Impedir captura de conteúdo pertencente a outra oração ou citação. | Árvores CL/relp dão encaixe intraversículo; discurso e análises alternativas têm limites documentados. Pause continua sendo apenas atnah. |
| Separação de sujeitos/participantes quando afetada | Sogra vê, Rut colhe/dá; terceira feminina singular não distingue as duas. | S, subjref, participantref e frames fornecem evidência útil em 2:18. Cobertura parcial, listas e IDs legados exigem resolução auditável; não preencher vínculos ausentes. |

Uma análise pode preservar sujeito elíptico sem resolver seu nome, desde que a transformação não o reatribua nem dependa de uma correferência não demonstrada. Conhecimento lexical/valência pode ajudar, mas precisa de origem auditada, combinações justificadas e contraexemplos; não basta uma lista dos verbos dos exemplos.

**Ausente, conflitante ou insuficiente a informação decisiva, o futuro reconhecedor deve se abster.** Ausência de retomada numa janela fixa não comprova ausência na oração; ausência de pausa não comprova continuidade. Uma janela só pode ser consequência de uma construção já fundamentada, não substituto para ela.

## 4. Resultado da auditoria e caminhos condicionais

A auditoria de disponibilidade solicitada foi **concluída** pelas entregas 08-57. Resultado: opção de evidência insuficiente para a realização, agora com sintaxe real documentada e contraexemplos mais fortes. Não repetir a pergunta genérica “há sintaxe?” nem tomar a tarefa de auditoria como implementação linguística.

O bloqueio remanescente tem três componentes:

1. **Discriminação semântica não demonstrada:** distinguir referente pessoal de produto/ação em estruturas que coincidem, especialmente EXO 33:19 versus RUT 2:17–18/3:4. Não inferir tipo pela cabeça, A0/A1, pessoa verbal, ausência de PP ou classe np.
2. **Função interna/retomada incompleta:** ligação do primeiro עמו de RUT 2:19 e de argumentos elípticos não está preenchida ou não foi validada. Campo vazio exige incerteza/abstenção, não uma classificação não pessoal.
3. **Resolução/alinhamento de vínculos ainda parcial:** há ponte real morphId–xml:id nos nodes, mas não resolução completa e validada de todos os destinos pertinentes. É problema delimitado de identificadores/cardinalidade, não ausência geral de alinhamento das folhas.

Opções a submeter à coordenação, **sem execução autorizada por esta decisão**:

- **Continuar investigação semântica focal:** auditar fonte de valência/referente ou anotação de ligação interna com procedência e qualidade adequadas. Demonstrar que a evidência distingue pessoas e não pessoas sem enumerar verbos/versículos convenientes; incluir EXO 33:19, GEN 44:1, NUM 22:6/5:7 e os casos ambíguos. Se não houver dado suficiente, manter a abstenção.
- **Propor infraestrutura de evidência, em design separado:** objetivo verificável de preservar nós, membros das folhas, funções externas e resolução exata de links, sem alterar tradução. Exigir versão fixada, alinhamento por WordID/xml:id, ponte documentada via morphId, cardinalidades/listas, diagnósticos de vínculos ausentes/ambíguos e preservação de ordem textual/metadados. Benefício: tornar evidência consultável e auditável. Mesmo funcionando, isso **não libera o que/quem** sem resolver os dois primeiros componentes.
- **Escolher outro candidato somente após auditoria própria:** inventário, evidência reutilizável, precedência, negativos e manifesto previamente fechados. Nenhuma alternativa foi auditada nesta rodada para substituir C9, e esta decisão não abre C10.

Não usar colunas semânticas/lexicográficas só porque existem; sua procedência, uso e suficiência precisam ser avaliados especificamente. Não inventar human/freeRelative/internalRole, copiar links de uma oração para outra, criar tabela de classificações por verso ou reparar IDs por proximidade. Nenhum esquema novo, download amplo, alteração de dados ou código está aprovado aqui.

## 5. Critérios para futura aprovação linguística

Uma especificação posterior só libera implementação se fechar:

1. **Predicado fonte demonstrado**, com cobertura, limitações e abstenção, distinguindo o referente no recorte. Rejeitar as generalizações refutadas por NUM 22:6, GEN 44:1 e sobretudo EXO 33:19. OmpRelp/relCL/V2CL, fonte/idioma/lemas/códigos não são classificação semântica suficiente.
2. **Fronteiras comprovadas no vetor original**, sem salto de registros omitidos, palavras inválidas, nomes ou quantificadores. Blocos válidos filtrados não são necessariamente adjacentes na entrada. Não usar fim de versículo ou atnah como substituto universal de oração.
3. **Realização portuguesa por função**, com matriz de preenchimentos, personalizados, lacunas, omissões e formas prontas. Não presumir que Tr sempre recebe o que, que ou quem. Não reconstruir sujeito, mudar pessoa/tempo ou acrescentar objeto físico sem autorização específica.
4. **Alvo e precedência explícitos.** C1 continua omitindo 853/To. Se o alvo futuro for 834, documentar a exceção ao preenchimento que; se for 853, aprovar antes a exceção C1 e sua rastreabilidade. O detector atual de duplicatas do lote não detecta sobrescrita de C1 já aplicado; ausência de conflito técnico não basta para autorizar mudança.
5. **Manifesto derivado do domínio**, não lista de alvos usada como regra. As referências servem exclusivamente à avaliação. Proteger os demais campos, verbos, participantes, omissões, traduções explícitas e contratos C1–C8.
6. **Ganho de compreensão verificável:** nos exemplos de produto, reconhecer o que é visto/afetado/transferido e distinguir destinatária de tema; na instrução, reconhecer a ação a executar sem convertê-la em mera declaração de ocorrência. Não exigir que uma mudança de relativo resolva léxico, unidade de medida, lacuna totsê ou toda correferência.
7. **Controles pessoais e de outras construções:** não despersonalizar NUM 22:6, GEN 44:1 ou EXO 33:19; não impor análise não pessoal a RUT 2:19. Não duplicar antecedentes, nominalizar locativo/temporal, absorver todo ou reescrever conteúdo com כי. Não tomar ausência de participantref como ausência de retomada nem cabeça verbal como referente de atividade. Vínculo indispensável ausente, ambíguo ou sem resolução validada impõe abstenção.
8. **Verificação antes e depois:** primeiro testes positivos/negativos fundamentados; depois geração e comparação integral de intermediários/formatos e leitura dos contextos. Contagens, eliminação de que colheu e fluência, isoladamente, não demonstram acerto.

Até que esses itens tenham resposta executável, não há forma portuguesa nova, janela, guarda de pausa, alocação ou manifesto autorizados. Não converter os requisitos acima em campos fictícios do token.

## 6. Estado dos contratos e encerramento desta fase

Preservar integralmente C1–C8, incluindo 32 marcadores 853/To omitidos, 854/To excepcional, relativos participiais existentes e as quatro proibições explícitas protegidas. 2:18 foi investigado como candidato, mas continua inalterado e pendente até autorização sintática suficiente.

Os riscos C6 de nomeação/pertencimento e C8 de leitura física/interior permanecem documentados, sem baixa semântica adicional. A correção de relativas não pode ser apresentada como solução indireta desses problemas.

**Encaminhamento final 08-57:** devolver ao coordenador o bloqueio remanescente e as opções condicionais da seção 4. A auditoria foi concluída e não liberou a transformação. Não avançar C9 para design de realização, implementação, build ou publicação de melhoria inexistente; não abrir C10 por consequência automática. Não há manifesto de mudanças nem ganho textual produzido. Retomar somente mediante trabalho novo explicitamente autorizado e evidência que satisfaça os critérios acima.
