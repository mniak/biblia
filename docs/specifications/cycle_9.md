# Especificação de decisão — ciclo 9

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_08-51.
- **Base informada e examinada pelos revisores:** `6f0b979`, resultado publicado de C8.
- **Estado:** **impedido para implementação linguística**; nenhum incremento autorizado nesta rodada.
- **Candidato examinado:** realização de relativa nominal após 853/To omitido por C1.

## 1. Decisão

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_9_2026-12-29_08-51.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_9_2026-12-29_08-51.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_9_2026-12-29_08-51.md), [GRAFOS](../GRAPHS/cycle_9_2026-12-29_08-51.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_9_2026-12-29_08-51.md) e as instruções vigentes.

**Não aprovar `853/To + 834/Tr → o que`, nem um subconjunto escolhido por referência, verbo português, gênero/aspecto verbal ou janela arbitrária.** Há diagnóstico linguístico forte de complementos mal realizados, mas não foi demonstrado um predicado executável que distinga as funções relevantes de modo reutilizável nos dados consumidos pelo programa.

O impedimento não é falta de ponto de extensão: é **ausência de evidência sintática/semântica validada para decidir qual referente a relativa recupera e como ele participa das duas orações**. Integridade das palavras e adjacência não fornecem essa classificação. Acrescentar “o” seleciona uma realização substantiva e pode alterar o referente; não é equivalente aos ajustes de forma pessoal dos ciclos anteriores.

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

## 3. Informação mínima para retomar o reconhecimento

Uma proposta futura deverá demonstrar, para seu recorte, evidência executável das distinções abaixo. Não é obrigatório construir um parser geral ou resolver todo o discurso, mas não se pode omitir a distinção necessária à realização escolhida.

| Informação necessária | Por que importa | Estado atual demonstrado |
|---|---|---|
| Extensão do constituinte externo e sua ligação ao regente | Diferenciar objeto, sujeito nominal anterior e conteúdo; não tomar proximidade como antecedência. | Ref, ordem e To indicam segmentos/função do marcador, não a extensão ou dependência completa. |
| Antecedente expresso, suporte quantificado ou referente recuperado | Evitar duplicar núcleo em relativas com nome, ou assimilar כל אשר à relativa sem suporte expresso. | A presença de tokens pode ser observada; seu vínculo sintático não é garantido por vizinhança. |
| Função interna do referente e retomadas | O objeto externo pode corresponder a participante de preposição, localização, objeto ou ação interna. | Morfologia identifica elementos; não fornece árvore que ligue automaticamente עמו/שם/בעיניו ao relativo. |
| Tipo de referente exigido pela realização | Distinguir pessoa, produto, ação e lugar; “informação” não implica sempre que declarativo. | Tr/classe rel e flexão do verbo não codificam a distinção suficiente. |
| Fronteiras e encaixe de orações | Impedir captura de conteúdo pertencente a outra oração ou citação. | Versículo/palavra são identificáveis; Pause é somente atnah, não limite geral de oração. |
| Separação de sujeitos/participantes quando afetada | Sogra vê, Rut colhe/dá; terceira feminina singular não distingue as duas. | Identidades vêm de análise contextual, não do código 3fs sozinho. Não exigir nomes explícitos na saída. |

Uma análise pode preservar sujeito elíptico sem resolver seu nome, desde que a transformação não o reatribua nem dependa de uma correferência não demonstrada. Conhecimento lexical/valência pode ajudar, mas precisa de origem auditada, combinações justificadas e contraexemplos; não basta uma lista dos verbos dos exemplos.

**Ausente, conflitante ou insuficiente a informação decisiva, o futuro reconhecedor deve se abster.** Ausência de retomada numa janela fixa não comprova ausência na oração; ausência de pausa não comprova continuidade. Uma janela só pode ser consequência de uma construção já fundamentada, não substituto para ela.

## 4. Próximo trabalho necessário e verificável

Solicitar à coordenação uma **auditoria focal de disponibilidade e qualidade de evidência sintática**, antes de design de realização. Esta é uma tarefa de investigação, não uma nova infraestrutura aprovada para escrita nesta rodada.

1. Examinar os recursos locais MACULA pertinentes para saber se há representação utilizável de constituinte, antecedente, dependência, retomada e limites. O importador atual não carrega tais vínculos; **não se conclui que o ecossistema da fonte não os possua**. Não presumir nomes, tipos ou significado de campos ainda não examinados.
2. Para cada informação efetivamente encontrada, registrar recurso, versão/procedência, identificador original, significado documentado, cobertura e limitações; demonstrar alinhamento com segmentos existentes. Distinguir atributo da fonte de inferência linguística e preservar variantes/segmentação.
3. Produzir matriz de evidências para os cinco pares de Rute, controles de antecedentes/quantificadores/conteúdo e NUM 22:6/5:7. Resolver ou delimitar a ambiguidade de RUT 2:19; se continuar aberta, exigir abstenção nesse tipo, sem exceção por referência.
4. Buscar contrastes adicionais fora dos cinco alvos para qualquer predicado proposto. Não escolher um filtro apenas por excluir o contraexemplo já conhecido. Registrar exemplos que ele reconhece, rejeita e não consegue classificar.
5. Entregar conclusão de viabilidade: **(a)** evidência suficiente para um recorte reutilizável, com predicado e abstenções definidos; ou **(b)** evidência insuficiente e manutenção do bloqueio. Uma conclusão negativa bem documentada satisfaz a auditoria; não prometer implementação.

Benefício esperado dessa tarefa: estabelecer se a seleção de referente pode ser sustentada por dados, separando a análise linguística humana do que o programa consegue demonstrar. Critério de conclusão: cada decisão proposta deve apontar para evidência disponível e verificável, ou estar explicitamente marcada como não decidível. **Não criar tabela de etiquetas por versículo como substituto do reconhecedor, preencher glossário/verbos ou inventar dependências ausentes.**

Se houver dados suficientes, o ARQUITETO poderá propor, em documento separado, o transporte mínimo dos vínculos efetivamente auditados e seus testes de integridade. Só então se autoriza desenho de infraestrutura ou transformação. No estado atual não existe base para escolher uma API/esquema novo como se os metadados estivessem disponíveis.

## 5. Critérios para futura aprovação linguística

Uma especificação posterior só libera implementação se fechar:

1. **Predicado fonte demonstrado**, com cobertura, limitações e abstenção, distinguindo o referente no recorte e rejeitando a generalização refutada por NUM 22:6. Fonte/idioma/lemas/códigos são necessários, mas não suficientes.
2. **Fronteiras comprovadas no vetor original**, sem salto de registros omitidos, palavras inválidas, nomes ou quantificadores. Blocos válidos filtrados não são necessariamente adjacentes na entrada. Não usar fim de versículo ou atnah como substituto universal de oração.
3. **Realização portuguesa por função**, com matriz de preenchimentos, personalizados, lacunas, omissões e formas prontas. Não presumir que Tr sempre recebe o que, que ou quem. Não reconstruir sujeito, mudar pessoa/tempo ou acrescentar objeto físico sem autorização específica.
4. **Alvo e precedência explícitos.** C1 continua omitindo 853/To. Se o alvo futuro for 834, documentar a exceção ao preenchimento que; se for 853, aprovar antes a exceção C1 e sua rastreabilidade. O detector atual de duplicatas do lote não detecta sobrescrita de C1 já aplicado; ausência de conflito técnico não basta para autorizar mudança.
5. **Manifesto derivado do domínio**, não lista de alvos usada como regra. As referências servem exclusivamente à avaliação. Proteger os demais campos, verbos, participantes, omissões, traduções explícitas e contratos C1–C8.
6. **Ganho de compreensão verificável:** nos exemplos de produto, reconhecer o que é visto/afetado/transferido e distinguir destinatária de tema; na instrução, reconhecer a ação a executar sem convertê-la em mera declaração de ocorrência. Não exigir que uma mudança de relativo resolva léxico, unidade de medida, lacuna totsê ou toda correferência.
7. **Controles pessoais e de outras construções:** não despersonalizar NUM 22:6; não impor análise não pessoal a RUT 2:19; não duplicar antecedentes, nominalizar locativo/temporal, absorver todo ou reescrever conteúdo com כי. Distinguir referente humano de gênero/pessoa do sujeito verbal.
8. **Verificação antes e depois:** primeiro testes positivos/negativos fundamentados; depois geração e comparação integral de intermediários/formatos e leitura dos contextos. Contagens, eliminação de que colheu e fluência, isoladamente, não demonstram acerto.

Até que esses itens tenham resposta executável, não há forma portuguesa nova, janela, guarda de pausa, alocação ou manifesto autorizados. Não converter os requisitos acima em campos fictícios do token.

## 6. Estado dos contratos e encerramento desta fase

Preservar integralmente C1–C8, incluindo 32 marcadores 853/To omitidos, 854/To excepcional, relativos participiais existentes e as quatro proibições explícitas protegidas. 2:18 foi investigado como candidato, mas continua inalterado e pendente até autorização sintática suficiente.

Os riscos C6 de nomeação/pertencimento e C8 de leitura física/interior permanecem documentados, sem baixa semântica adicional. A correção de relativas não pode ser apresentada como solução indireta desses problemas.

**Encaminhamento:** devolver ao coordenador o impedimento e a auditoria necessária. Não avançar C9 para design de transformação, implementação, build ou publicação de melhoria inexistente. A investigação deste ciclo produziu uma decisão de inviabilidade do atalho, não uma tradução melhorada. Reabrir a especificação somente após evidência nova ou seleção de outro candidato com auditoria própria.
