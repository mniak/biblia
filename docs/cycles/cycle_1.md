# Ciclo 1

## Execução

- Início: 29/12/2026, 07:07 (horário local).
- Branch: `experiment/agentic-development`.
- Base: `424185f`; os cinco commits locais anteriores foram preservados.
- Plano do usuário: `docs/plan_automated_development.md`.
- Identidade Git: Andre Soares, `andregsilv@gmail.com`; credenciais do remoto configuradas para `mniak`.
- Estado inicial: apenas o plano estava fora do controle de versão.

## Linha de base

- `go test ./tools/biblia/...`: aprovado em todos os pacotes.
- `go run ./tools/biblia build`: aprovado; Rute com 1.883 de 2.041 segmentos traduzidos (92,3%).
- `go vet ./tools/biblia/...`: aprovado.
- `git push --dry-run origin HEAD:refs/heads/experiment/agentic-development`: acesso confirmado, sem publicar a branch.
- A cobertura lexical não mede qualidade linguística.
- Os oito papéis estão descritos em `docs/agents/`; quatro análises independentes iniciam o ciclo.
- Cópias temporárias da saída e do intermediário inicial foram guardadas fora do repositório, em
  `/private/var/folders/4m/py3dcxkn7nj2389xswjxp0j00000gp/T/opencode/biblia-cycle-1-*`, para comparação
  depois da implementação. Não são entradas da tradução nem arquivos versionados.
- O mesmo diretório contém os manifestos `biblia-cycle-1-baseline.sha256` (fonte e intermediários) e
  `biblia-cycle-1-tables.sha256` (todos os arquivos de tabelas), além de cópia dos tokens originais.

## Andamento

Revisão inicial concluída: REVISOR_LEIGO e REVISOR_LETRAS leram os 85 versículos; REVISOR_BILINGUE examinou
os 513 segmentos do capítulo 1 e uma amostra dos demais capítulos; LINGUISTA_AUXILIAR construiu cinco pares de
grafos. Os registros usam o identificador `cycle_1_2026-12-29_07-07`.

O LINGUISTA_ESPECIFICADOR selecionou C1-OBJ (32 marcadores de objeto) e C1-PAR (3 extensões paragógicas de
imperativos), conforme `docs/specifications/cycle_1.md`. O ARQUITETO prepara o design.

## Commits

- Revisão: `c224c27` — papéis, plano, pareceres e grafos.

## Restrições observadas na base

O commit-base removeu heurísticas de concordância e contração para preservar escolhas do glossário. Qualquer regra
nova deve justificar o contexto em que atua, preservar formas explícitas fora desse contexto e ter contraexemplos
testados. O levantamento do ARQUITETO fica em `docs/reviews/ARQUITETO/cycle_1_2026-12-29_07-07.md`.

## Discussão entre papéis

Antes da implementação, o DESENVOLVEDOR solicitou critérios exatos para códigos imperativos válidos e esclarecimento
da pausa de um marcador omitido sem texto precedente. As dúvidas foram encaminhadas ao ARQUITETO e ao
LINGUISTA_ESPECIFICADOR, respectivamente. Também destacou que o idioma vazio não deve herdar a suposição de hebraico
do método atual `Token.Language()` e que `WordID` identifica morfema, não palavra. O design deve resolver esses pontos
antes da fase de código.

O linguista esclareceu a preservação de pausas: manter o campo `Pause` e o comportamento atual do montador; sem texto
precedente, não emitir pontuação isolada nem deslocar a pausa para texto futuro. A decisão está na especificação.

Também definiu reconhecimento imperativo estrutural: seis bytes, tronco hebraico conhecido, modo `v`, segunda pessoa,
gênero `m/f` e número `s/p`. Gênero comum fica fora do recorte conservador, apoiado na inspeção de 4.273 registros
imperativos locais. O ARQUITETO incorpora essa decisão no design antes de liberá-lo.
