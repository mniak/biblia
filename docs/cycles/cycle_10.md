# Ciclo 10 — piloto do fluxo incremental

## Pedido e base

- Início: 29/12/2026, 11:41 (horário local).
- Protocolo/backlog commitados e enviados em `87a11f7`; alterações anteriores do usuário em `8e9e9e2` preservadas.
- Última implementação textual: `d56cdf4`; última validação: `95ce65f`.
- Pedido explícito: confirmar aplicabilidade das análises migradas e abortar se o ciclo continuar ineficiente.

## Seleção preliminar e orçamento de investigação

Capacidade candidata: CAP-002, concordância de grupos nominais, recorrente nos pareceres existentes. A seleção
definitiva depende de uma triagem focal de alcance, dados necessários e viabilidade. Não há autorização de código
ou de alterações linguísticas antes dessa decisão. Nenhuma nova leitura integral é solicitada aos três revisores.

Duas tarefas independentes nesta primeira rodada: consolidar a aplicabilidade do acervo no backlog e triar CAP-002
usando evidências já existentes e inventário automático do corpus. Não repetir os grafos ou a auditoria sintática
de relativas. Não abrir rodada de preparação de desenvolvedor ou revisores técnicos.

## Critério de continuidade e aborto

Antes do design, exigir uma classe recorrente com benefício em múltiplos lemas e contextos, inventário verificável,
dados disponíveis ou preenchimento revisado de custo delimitado e critérios linguísticos suficientes. Não basta
contagem alta de tokens nem promessa de infraestrutura reutilizável.

Abortar o piloto antes de implementar se a triagem só permitir microcorreção, depender de nova investigação ampla
sem limite, ou exigir repetir substancialmente as análises anteriores. Registrar o que foi aprendido e atualizar o
backlog mesmo em caso de aborto. Não publicar texto idêntico como melhoria nem iniciar outro ciclo automaticamente.
O pedido de abortar por ineficiência prevalece sobre a continuidade automática do plano.

## Porte do acervo confirmado

Consolidação concluída em `docs/backlog.md`: 56 IDs originais R01–R20/B01–B12/L01–L24 mapeados, além dos
achados complementares vinculados. CAP-001–010 têm aplicabilidade, baixas delimitadas, pendências atuais e lacunas
de revalidação. Verificações mecânicas confirmaram ausência de delta de código/dados desde `d56cdf4`, hashes
compatíveis e 106 campos dos manifestos C1–C9 sem divergência.

Essa confirmação reutiliza o julgamento linguístico histórico dentro de sua cobertura; não certifica o texto
inteiro nem reaudita recursos externos. Nenhum build ou nova leitura integral foi necessário. A triagem focal
CAP-002 ainda está em andamento; o porte concluído não justifica por si só prosseguir para implementação.
