# Ciclo 9

## Execução

- Início: 29/12/2026, 08:51 (horário local).
- Base: `6f0b979`, publicada em `origin/experiment/agentic-development`.
- Implementação anterior: `5618ed9`; validação: `87d6ecb`.
- Texto anterior em `../biblia_ptbr`: `fcf0ad6`.
- Cobertura inicial: 1.883/2.041 segmentos (92,3%).
- Identificador: `cycle_9_2026-12-29_08-51`.

## Andamento

Revisores e linguista auxiliar iniciam nova rodada. A seleção deverá considerar os bloqueios de compreensão ainda
recorrentes, além dos ganhos pronominais já realizados, com regras reutilizáveis e evidência suficiente. C1–C8 e
suas ressalvas permanecem controles. Não há autorização para preencher glossário ou verbos.
Publicação seletiva com verificação do hook de menos 12 horas integra o encerramento.

## Revisões recebidas

- LEIGO e LETRAS releram 85 versículos e priorizaram compreensão das frases completas, relativas e regência.
- AUXILIAR entregou seis grafos, 80 referências e cinco pares 853/To + 834/Tr conferidos. A sequência pode
  introduzir produto material, provável referente humano ou ação: não autoriza realização uniforme por si só.
- ARQUITETO registrou ponto de extensão, mas os tokens não oferecem dependências ou limites de oração. Atuação
  sobre o marcador de objeto exigiria nova exceção ao contrato C1, não autorizada automaticamente.
- BILINGUE concluiu a análise dos cinco pares de Rute e dos 42 relativos אשר, rejeitando a regra geral por
  adjacência. A leitura pessoal de Números 22:6 constitui contraexemplo; 2:19 permanece ambíguo.
- Todos os registros foram entregues. Especificador decide a viabilidade e os requisitos de informação antes
  de autorizar qualquer implementação; nenhum candidato alternativo foi auditado nesta rodada.
- Baselines e manifestos de hashes preservados no diretório temporário aprovado com prefixo `biblia-cycle-9-`.

## Decisão linguística e investigação necessária

- Revisão commitada em `d5d6bdd`.
- LINGUISTA_ESPECIFICADOR não autorizou implementação: a adjacência não distingue produto, pessoa e ação,
  e não há candidato alternativo suficientemente auditado nesta rodada.
- Decisão e critérios de retomada em `docs/specifications/cycle_9.md`. C1–C8 permanecem intactos.
- A coordenação inicia auditoria focal dos recursos sintáticos MACULA, conforme encaminhamento do linguista,
  para verificar disponibilidade, significado e alinhamento de evidência real. Nenhum esquema ou dependência
  será inventado. A auditoria pode concluir insuficiência; não constitui implementação ou melhoria publicada.
- C9 permanece aberto na investigação. Não há novo texto aprovado para publicar nem início de C10.

## Auditoria complementar

O parecer BILINGUE `cycle_9_2026-12-29_08-57.md` documenta árvores sintáticas e vínculos efetivamente disponíveis
no MACULA, corrigindo qualquer presunção de ausência geral na fonte. Contudo, Êxodo 33:19 apresenta referente pessoal
com padrão estrutural igual ao dos candidatos não pessoais, Rute 2:19 tem retomada sem referente anotado e alguns
vínculos não se alinham exatamente ao TSV fixado. Recomendação bilíngue: manter o bloqueio. A avaliação técnica
complementar foi concluída, e a síntese linguística final está em andamento.

O parecer ARQUITETO `cycle_9_2026-12-29_08-57.md` confirma `frame`, `subjref` e `participantref` no TSV local e
árvores `nodes/lowfat` na mesma versão MACULA. Documenta referências por `morphId` legado, ordem sintática diferente
da textual, cobertura incompleta e retomada focal de 2:19 sem referente. Também recomenda manter o bloqueio.
O impedimento remanescente é a classificação suficiente do referente e a integridade dos vínculos necessários,
não a inexistência de qualquer informação sintática na fonte.

## Conclusão após as auditorias

O parecer final LINGUISTA_ESPECIFICADOR `cycle_9_2026-12-29_08-57.md` mantém o bloqueio de realização C9.
Êxodo 33:19 refuta a classificação pelo padrão de árvore; Rute 2:19 permanece sem vínculo decisivo; as pontes
documentadas para alguns IDs legados não autorizam reparação numérica nem suprem a classificação semântica.

O loop fica pausado neste impedimento, conforme o protocolo da equipe. Nenhum código, tabela ou resultado gerado
foi alterado por C9, e não há melhoria textual nova para o PUBLICADOR. O último texto aprovado é C8,
`fcf0ad61827b37f2dacf0a720c05ee1cba9d9c12` em `../biblia_ptbr`. C10 não foi iniciado.

Uma retomada exige novo recorte com evidência suficiente, investigação adicional fundamentada ou seleção e auditoria
de outro candidato, preservando o histórico e sem apresentar a investigação como uma tradução melhorada.

## Retomada com protocolo revisado — 29/12/2026, 09:19

O usuário esclareceu que poucos problemas por ciclo não significam microalterações e autorizou correções de dados
linguísticos reutilizáveis, sem bancos de versos ou frases traduzidas prontas. O protocolo foi atualizado e commitado
em `83cf50e`, incluindo prioridade de compreensão/fidelidade e validação final independente pelos três revisores.

A coordenação retoma o ciclo aberto por seleção e auditoria de outro candidato. A decisão anterior sobre relativas
continua válida para aquele candidato; não impede o avanço da equipe em outras prioridades. Os registros históricos
acima descrevem a suspensão anterior e não representam a situação da retomada.

Nova rodada de pareceres: `cycle_9_2026-12-29_09-19`. Objetivo: escolher poucos problemas de alto impacto e resolver
o conjunto necessário de regras e dados, com avaliação das ocorrências afetadas. Os revisores devem reler as novas
instruções antes de atuar. A validação final reunirá LEIGO, LETRAS e BILINGUE antes da síntese do especificador.

LEIGO e LETRAS concluíram a nova leitura integral, priorizando compreensão de participantes, ações, causalidade e
negociação, sem reduzir o objetivo a quantidade de substituições. BILINGUE audita correções lexicais e ocorrências
afetadas; AUXILIAR analisa eventos e participantes; ARQUITETO examina suporte técnico. Nenhum escopo foi aprovado
antes dessas entregas. Os hashes dos artefatos de entrada conferem com C8, incluindo debug
`a11ffbd4eece959f10ac34b48bb54425342c0e6685087a5cb89ee89a34afc4cc`.

AUXILIAR entregou seis grafos e verificou 92 referências. Documentou a confusão entre descida e queda em 3:3/6,
entre nascimento e transporte em 4:13/17, e o risco de reforçar leitura factual da hipótese de 1:12–13 com uma
correção lexical isolada. Essas evidências e controles foram encaminhados ao especificador antes da seleção.

Todos os pareceres da retomada foram entregues. BILINGUE confrontou os 16 tokens candidatos com a fonte:
14 ocorrências de ילד (quatro qal, um pual e nove hiphil) e duas de ירד. Documentou polissemia externa, efeitos
indiretos da alteração de qal nas passivas, o objeto verbal de 4:15 e a relação de destino na descida à eira.
ARQUITETO confirmou os pontos de composição existentes e as dependências compartilhadas das tabelas.

O especificador recebeu duas opções auditadas: nascimento/filiação com realização coerente de participantes,
ou descida/destino com contraste frente à queda. A seleção deve incluir as mudanças relacionadas necessárias ao
benefício escolhido, sem apresentar uma troca lexical isolada como solução da construção completa.

## Seleção da retomada: ação e destino da descida

Nova especificação em `docs/specifications/cycle_9_resumption.md`: C9-DESCENT, para compreender a orientação de
descer à eira e seu cumprimento. O resultado esperado combina base verbal, relação de destino e determinante,
sem armazenar a expressão inteira como tradução pronta. O alvo não é explicar toda a visita noturna.

O reconhecimento exige valência lexical auditada e árvore MACULA V-ADV/DetNP alinhada, preservando os outros sentidos
de ירד e as ocorrências de נפל. ARQUITETO confirma a disponibilidade e define o suporte mínimo antes de liberar
design e implementação. Nascimento/filiação fica adiado por dependências de modalidade, valência e efeitos
compartilhados ainda não fechadas. A decisão histórica sobre relativas continua específica daquele candidato.

DESENVOLVEDOR levantou três contratos técnicos: compatibilidade textual das folhas, verificação do cache offline
e limite de persistência. O linguista esclareceu este último: falha na evidência impede nova glosa e saídas do livro
afetado, mas não exige desfazer tokens já importados nem transação de todo o build. Resultados antigos não podem
ser apresentados como novo resultado validado. ARQUITETO incorpora essa decisão e define alinhamento/cache.

ARQUITETO confirmou os dois nós oficiais V-ADV/DetNP, alinhamento de todos os 400 tokens de RUT 3 e inventário
global dos consumidores. Design liberado em `docs/designs/cycle_9_resumption.md`: recurso de revisão fixa com
hash também verificado offline, adaptador sintático mínimo, seleção lexical por ocorrência e aplicação conjunta
de verbo/artigo. Dados novos separam sentido, destino e morfologia nominal, sem armazenar a expressão pronta.

Design commitado em `3da5057`; DESENVOLVEDOR iniciou a implementação integral. DESENVOLVEDOR_2 preparou critérios
para fonte/cache, alinhamento completo, sintaxe obrigatória, dados e consumidores, decisão conjunta de verbo/destino,
preservação da base global, conflitos incluindo C1 e proteção de persistência por livro. A aprovação textual
continua condicionada aos três pareceres finais independentes, não às contagens de alterações.

## Implementação da retomada entregue para revisão

DESENVOLVEDOR concluiu o pacote: dados reutilizáveis, loader lowfat, alinhamento, reconhecimento e realização
conjunta, incluindo omissões C1 no lote de conflitos. Relatório em `cycle_9_resumption_implementation.md`.
Testes focais, suíte completa e `git diff --check` passaram; coordenação executou `go vet ./tools/biblia/...`
com sucesso. ARQUITETO e DESENVOLVEDOR_2 iniciaram revisões técnicas independentes. O texto do corpus ainda não
foi regenerado; comparação técnica e avaliações finais permanecem pendentes.

ARQUITETO encontrou o bloqueador ARQ-C9-01: o parser aceitava raiz XML diferente de `chapter`, demonstrado em teste
focal. DESENVOLVEDOR recebeu a correção de envelope/identificador e os controles negativos requeridos. A aprovação
inicial de DESENVOLVEDOR_2 não encerra esse achado; integração aguarda correção e revalidação explícita.

DESENVOLVEDOR corrigiu ARQ-C9-01: raiz única `chapter`, identificador exato e rejeição de envelopes ausentes,
arbitrários, aninhados ou múltiplos. Fixture ajustada e testes negativos adicionados. A coordenação executou
novamente `go test ./tools/biblia/...` após a mudança: aprovado. Os dois revisores revalidam o achado.

ARQUITETO e DESENVOLVEDOR_2 revalidaram independentemente o envelope e encerraram ARQ-C9-01. Aprovação técnica
restabelecida, sem bloqueadores remanescentes; o histórico da falha e os testes de reprodução foram preservados
nos pareceres. Integração liberada para commit, geração e revisão narrativa independente.

Implementação da retomada commitada em `d56cdf4`. Build coordenado aprovado com obtenção e verificação do lowfat
de produção. Comparação confirmou o manifesto de quatro campos, dois versículos alterados e 83 preservados,
sem mudança de tokens/metadados ou dados preexistentes. As cinco tabelas novas foram versionadas deliberadamente.
LEIGO, LETRAS e BILINGUE iniciaram avaliações finais independentes sob identificador `cycle_9_2026-12-29_09-52`.
Detalhes técnicos em `cycle_9_resumption_validation.md`; aprovação narrativa ainda pendente.

Os três revisores finais concluíram avaliações independentes e aprovaram o ganho de ação e destino. O especificador
consolidou a aprovação em `docs/reviews/LINGUISTA_ESPECIFICADOR/cycle_9_2026-12-29_09-52.md`, sem regressão impeditiva.
A retomada entregou uma melhoria narrativa delimitada; não declara resolvidos a visita inteira, nascimento ou o
candidato relativo bloqueado. Ciclo liberado para registrar a validação e publicar o texto.

## Publicação da melhoria aprovada

- Validação commitada em `95ce65f`, com os três pareceres finais independentes e a síntese.
- Texto publicado em `../biblia_ptbr`: `55f7071c5920759e301c7e6219ddfb6b2620efe3`.
- Commit seletivo dos dois textos e `publications/cycle_9.md`, registrando ganho de ação/destino e limites.
- Cópias e blobs conferidos byte a byte; demais arquivos e índice preservados; destino limpo.
- Hook confirmado: execução real em 29/12/2026, 12:57:44 UTC; autor e committer em 29/12/2026, 00:57:44 UTC.
- Texto SHA-256: `18a9435b405c3a35edf87d5dfa5b97aede69ddc2a665e94ce55db28f17b62342`.
- USFM SHA-256: `491868bcaa5122529bac3045f5d1eda5fdd63b3d13fb17db1279f2d408a1bf13`.

Ciclo 9 concluído após retomada sob o novo protocolo. O bloqueio histórico pertence ao candidato de relativas,
não à melhoria de descida efetivamente implementada, avaliada e publicada.
