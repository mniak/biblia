# Registro dos ciclos

O experimento segue o [plano de desenvolvimento automatizado](../plan_automated_development.md), com os
[papéis da equipe](../agents/README.md) e branch `experiment/agentic-development`.

Cada `cycle_<numero>.md` registra execução, verificações e resultado. As análises ficam em `docs/reviews/`, os grafos
em `docs/GRAPHS/`, as especificações linguísticas em `docs/specifications/` e os designs em `docs/designs/`.

## Como retomar

1. Conferir a branch, o estado de trabalho e o último registro; preservar alterações em andamento.
2. Identificar a última fase realmente concluída pelo registro e pelo histórico Git.
3. Consultar [o backlog](../backlog.md), identificar IDs selecionados, evidências reutilizáveis e lacunas da fase
   pendente. Continuar sem repetir diagnóstico, commits ou publicação já realizados.
   Se apenas um candidato estiver bloqueado, manter seu registro e condições de retomada e selecionar outro recorte
   ou prioridade, com a análise e especificação necessárias, dentro do ciclo aberto. Só pausar o loop por impedimento
   da execução como um todo ou decisão indispensável do usuário.
4. Só iniciar outro número de ciclo depois de validar e publicar o anterior.

O PUBLICADOR mantém o texto aprovado em `../biblia_ptbr`, com um commit por ciclo e hook `time-shift` de `-12h`.
O registro do ciclo identifica tanto o commit de validação do programa quanto o commit final do texto publicado.

## Evidência de resultado

Registrar o problema do leitor, o benefício escolhido, exemplos de avaliação antes/depois, alcance e pendências.
A validação final reúne os três pareceres independentes e a síntese do especificador, com controles das ocorrências
afetadas por código e tabelas. Distinguir ganho de compreensão ou fidelidade de métricas técnicas e de trabalho
preparatório. Não classificar como melhoria uma alteração que apenas torne mais convincente uma leitura incorreta.

Antes de design, registrar triagem curta de famílias candidatas: alcance no corpus gerado, variedade de construções,
benefício e esforço estimado. Não aceitar ciclo textual restrito a uma expressão em um ou dois versículos.
Ao encerrar, comparar alcance previsto/obtido e ganho versus esforço. Separar cobertura automática integral de
amostragem humana declarada. Não justificar entrega pontual por contagem global do lema ou promessa de uso futuro.

## Registro mínimo por ciclo

Usar o documento do ciclo para decisões e links, não duplicar todos os pareceres. Registrar:

1. **Seleção:** IDs estáveis do backlog, capacidade, resultado, alcance/custo e por que foi escolhida.
2. **Reuso e lacunas:** evidências com base/versão, dependências ainda válidas e perguntas novas destinadas a papéis
   específicos. Se houver revalidação, registrar gatilho e recorte afetado.
3. **Execução:** decisões linguísticas/técnicas, commits, alterações de código/dados e testes, com links aos detalhes.
4. **Pacote final:** baseline e resultado identificados, diff reproduzível, ocorrências/dependências afetadas,
   comparação automática integral, contexto antes/depois, amostra por classe, controles e casos de risco.
5. **Conclusão:** três pareceres independentes, síntese, resultado por critério, IDs/recortes resolvidos e pendentes,
   novas descobertas, alcance previsto/obtido e trabalho automatizado. Atualizar o backlog antes da publicação.
6. **Publicação:** commit do texto, verificações e próximo estado de trabalho.

Os materiais podem ser seções e links aos arquivos existentes; não criar um relatório redundante só para cumprir
este formato. LEIGO/LETRAS recebem a parte portuguesa do pacote, sem fonte ou conclusões bilíngues; BILINGUE recebe
também a fonte e os vínculos pertinentes. O contexto deve permitir avaliar efeitos indiretos, não apenas linhas editadas.

Se os artefatos de uma análise continuam aplicáveis, registrar seu reuso é suficiente. Se uma correção altera só
parte do pacote, revisar seu delta e as dependências, preservando as conclusões não afetadas. Descobertas incidentais
entram no backlog; não obrigam repetir o diagnóstico integral nem ampliar o ciclo.

Uma revisão ampla requer motivo explícito: corpus ainda não examinado, marco de desenvolvimento, mudança transversal
ou evidência de regressão além do recorte. O novo número de ciclo, isoladamente, não é motivo.

Nomear a capacidade linguística que constitui a unidade de trabalho do ciclo e inventariar suas construções,
ocorrências e contextos antes da implementação. A entrega inclui os dados necessários ao uso em escala, não só
infraestrutura com um exemplo. Revisar o conjunto em lote; ocorrências pontuais são exemplos e testes, não ciclos
individuais. Se o retorno previsto não justificar a investigação e implementação, selecionar outra prioridade.

Responder no encerramento: **quanto trabalho de tradução futura o programa passou a fazer sozinho?** Relacionar
operações automatizadas, alcance demonstrado com os dados entregues, intervenções manuais restantes e custo.
Uma correção local validada pode ter retorno de automação insuficiente; registrar ambas as conclusões honestamente.

Os registros históricos descrevem as decisões de cada execução; não os reescrever para simular verificações que
não ocorreram. Aplicar o protocolo atualizado às próximas fases e registrar explicitamente mudanças de decisão.

O loop é conduzido na sessão do agente. Estes documentos não instalam um serviço, agendamento ou processo autônomo.
