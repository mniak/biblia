# Ciclo 2

## Execução

- Início: 29/12/2026, 07:21 (horário local).
- Branch: `experiment/agentic-development`, acompanhando o remoto de mesmo nome.
- Base: `e823ed4`, publicada ao concluir o ciclo 1.
- Texto de entrada: resultado gerado com implementação `ba61bd2`, validado no ciclo anterior.
- Cobertura: 1.883/2.041 segmentos (92,3%).

## Andamento

Rodada de revisões independentes e grafos concluída. O ciclo anterior resolveu somente C1-OBJ e C1-PAR.
O LINGUISTA_ESPECIFICADOR prepara o próximo recorte com os três pareceres, os grafos e o levantamento arquitetural.

O identificador dos registros desta rodada é `cycle_2_2026-12-29_07-21`.

## Commits e escopo

- Revisão: `cb511fa` — pareceres, grafos e adição do PUBLICADOR ao plano.
- Especificação entregue: C2-NEG, supressão apenas de partícula automática em contexto negativo estritamente
  reconhecido. Três mudanças previstas; quatro formas explícitas e todas as melhorias do ciclo 1 preservadas.
- Design: `5fd4c43` — especificação C2-NEG e seleção de conjugador por ocorrência aprovadas.
- Implementação: `ad14a61` — código, testes e revisões aprovadas.
- Validação: `913abb5` — aceitação técnica e linguística local.
- Publicação em `../biblia_ptbr`: `ccafca65af718b75625dc92ba685e27379b29178`.
- DESENVOLVEDOR concluiu o pacote e os testes. ARQUITETO e DESENVOLVEDOR_2 aprovaram sem bloqueadores ou correções.

## Verificações da implementação

- DESENVOLVEDOR executou testes dos quatro pacotes afetados e a suíte completa: aprovados.
- Coordenação executou `go vet ./tools/biblia/...`: aprovado.
- Hashes de todos os arquivos de dados `.tsv` e `.yaml` conferem com a baseline do ciclo 2.
- DESENVOLVEDOR_2 executou testes focais C2 e controles C1 nos quatro pacotes: aprovados.
- O novo arquivo local `docs/biblia.code-workspace` é trabalho do usuário e permanece fora dos commits do ciclo.
- Build e comparação técnica concluídos: somente as três traduções previstas e seus versículos mudaram;
  2.038 segmentos e 82 versículos preservados. Avaliação linguística local aprovada sem correções adicionais.

## Evidência inicial e preservação

- REVISOR_LEIGO releu os 85 versículos: confirmou melhora na genealogia e registrou nova possibilidade de leitura
  ambígua em 2:18, sem qualificá-la como regressão comprovada.
- REVISOR_BILINGUE e LINGUISTA_AUXILIAR examinam especialmente proibições e desejos afirmativos; o escopo final
  depende da síntese do LINGUISTA_ESPECIFICADOR.
- ARQUITETO levanta como distinguir partículas acrescentadas automaticamente de formas verbais preenchidas.
- BILINGUE e ARQUITETO identificaram sete construções negativas candidatas: três com partícula automática e quatro
  com texto preenchido em formas verbais. A distinção deve orientar o contrato de preservação do próximo incremento.
- Baselines de debug e intermediário preservadas fora do repositório como `biblia-cycle-2-baseline.md` e
  `biblia-cycle-2-baseline.tsv` no diretório temporário aprovado. Manifestos de hashes em
  `biblia-cycle-2-baseline.sha256` e `biblia-cycle-2-tables.sha256`.

## Atualização solicitada pelo usuário

Adicionado o papel PUBLICADOR ao plano e à equipe. O repositório irmão `../biblia_ptbr` receberá texto simples e USFM
validados, com commit por ciclo e hook `time-shift` de `-12h`. A primeira execução publica o ciclo 1 já aprovado;
os próximos encerramentos passam a exigir essa etapa antes de iniciar nova rodada.

Publicação inicial concluída: ciclo 1 em `../biblia_ptbr`, commit
`338a487197e7452a15de9043945f60534709bc0c`. Hook de menos 12 horas verificado nas duas datas do commit;
cópias de texto simples e USFM conferidas byte a byte. Detalhes no registro do ciclo 1.

## Publicação do ciclo 2

A primeira tentativa encontrou alterações do usuário em `LICENSE.md`, `NOTICE`, `README.md` e
`publications/cycle_1.md` no destino. Nada foi copiado ou commitado nessa tentativa. O usuário autorizou continuar
com publicação seletiva apenas do texto e do registro do ciclo 2, preservando esses arquivos fora do commit.
PUBLICADOR retomou com essa restrição e verificação de integridade antes/depois.

Publicação seletiva concluída com `--only`: `plaintext/RUT.txt`, `usfm/RUT.usfm` e `publications/cycle_2.md`.
As alterações anteriores do usuário já estavam commitadas em `d6f34d32e3acc3b88b4ecde173c47f6026361c89` quando
PUBLICADOR retomou. Os quatro arquivos foram preservados byte a byte. Destino limpo após publicação.

Hook confirmado: execução real em 29/12/2026, 10:34:22 UTC; autor e committer em 28/12/2026, 22:34:22 UTC.
Texto simples publicado: SHA-256 `b5a1037b6089e2925143725ae0ec0cf59b662a1c82ee660baefd5c1f212d5c5e`.
USFM publicado: SHA-256 `ab765115b789dde7746344fa1f1c6e1988b141847192ab7f7390bfe6ee53077c`.
