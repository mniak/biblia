# Registro dos ciclos

O experimento segue o [plano de desenvolvimento automatizado](../plan_automated_development.md), com os
[papéis da equipe](../agents/README.md) e branch `experiment/agentic-development`.

Cada `cycle_<numero>.md` registra execução, verificações e resultado. As análises ficam em `docs/reviews/`, os grafos
em `docs/GRAPHS/`, as especificações linguísticas em `docs/specifications/` e os designs em `docs/designs/`.

## Como retomar

1. Conferir a branch, o estado de trabalho e o último registro; preservar alterações em andamento.
2. Identificar a última fase realmente concluída pelo registro e pelo histórico Git.
3. Continuar a fase pendente, sem repetir commits ou publicação já realizados.
4. Só iniciar outro número de ciclo depois de validar e publicar o anterior.

O PUBLICADOR mantém o texto aprovado em `../biblia_ptbr`, com um commit por ciclo e hook `time-shift` de `-12h`.
O registro do ciclo identifica tanto o commit de validação do programa quanto o commit final do texto publicado.

O loop é conduzido na sessão do agente. Estes documentos não instalam um serviço, agendamento ou processo autônomo.
