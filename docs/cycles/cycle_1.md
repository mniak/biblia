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
imperativos), conforme `docs/specifications/cycle_1.md`. O ARQUITETO liberou o design e o DESENVOLVEDOR iniciou
a implementação após o commit da fase. Código e testes foram concluídos; ARQUITETO e DESENVOLVEDOR_2 aprovaram
as mudanças independentemente, sem bloqueadores ou correções obrigatórias.
A implementação foi commitada e o texto regenerado. A validação técnica confirmou o manifesto completo; a avaliação
linguística final aprovou localmente as duas regras, sem correções adicionais. Push concluído para
`origin/experiment/agentic-development` até `e823ed4`; ciclo 2 iniciado em seguida.

## Commits

- Revisão: `c224c27` — papéis, plano, pareceres e grafos.
- Design: `cebd82c` — especificação linguística, arquitetura e decisões negociadas.
- Implementação: `ba61bd2` — regras, testes, documentação e revisões aprovadas.
- Validação: `e823ed4` — comparação de corpus e aceitação linguística local.
- Publicação do texto em `../biblia_ptbr`: `338a487197e7452a15de9043945f60534709bc0c`.

## Publicação pelo novo papel PUBLICADOR

Após a solicitação do usuário durante o ciclo 2, o resultado validado do ciclo 1 foi publicado no repositório local
`../biblia_ptbr`, branch `main`. `plaintext/RUT.txt` e `usfm/RUT.usfm` foram conferidos byte a byte contra a saída
validada. Proveniência e hashes estão em `../biblia_ptbr/publications/cycle_1.md`; licença e aviso acompanham o texto.

O hook `post-commit` usa `/Users/andrsilv/go/bin/git-utils hooks run time-shift --offset=-12h0m0s`.
A execução real ocorreu em 29/12/2026, 10:25:22–23 UTC; autor e committer ficaram em 28/12/2026, 22:25:22 UTC,
confirmando o deslocamento de 43.200 segundos. O hash acima é o hash final após o hook. Repositório limpo, um commit;
nenhum remoto de publicação foi definido.

## Identificação reprodutível da linha de base

Código-base: `424185f`. SHA-256 antes da implementação:

| Arquivo | SHA-256 |
|---|---|
| `assets/macula-hebrew/macula-hebrew.tsv` | `965cb0599beed2fe31283b615bcc369178141c0e718a66d97518d94309cfc124` |
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `7064fade3eb938655a5ee85e294bdfa091ed5ec4879505d27cab8a19d6208957` |
| `gen/output/debug/RUT.md` | `2f8dad476f4ac5962c2aca178efb5ea79f7ec78583c568d82fff11cc08fe0ec0` |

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
imperativos locais. O ARQUITETO incorporou essa decisão no design e liberou a implementação.

## Verificação da implementação

- DESENVOLVEDOR: testes dos quatro pacotes afetados e `go test ./tools/biblia/...` aprovados.
- Coordenação: `go vet ./tools/biblia/...` aprovado.
- Coordenação: todos os hashes dos dados `.tsv` e `.yaml` em `tables/` conferem com a baseline.
- A comparação de corpus após o commit confirmou exatamente 35 alterações em 25 versículos; os outros 60
  versículos e todos os campos não elegíveis foram preservados. Detalhes em `cycle_1_validation.md`.
- DESENVOLVEDOR_2 executou os testes novos dos quatro pacotes sem cache: aprovados.
- Revisões arquitetural e de código: aprovadas; pareceres completos em `docs/reviews/`.
