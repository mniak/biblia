# Ciclo 8

## Execução

- Início: 29/12/2026, 08:39 (horário local).
- Base: `a38c518`, publicada em `origin/experiment/agentic-development`.
- Implementação anterior: `e3e637f`; validação: `3fbe0ae`.
- Texto anterior em `../biblia_ptbr`: `fb47b3c`.
- Cobertura inicial: 1.883/2.041 segmentos (92,3%).
- Identificador: `cycle_8_2026-12-29_08-39`.

## Andamento

Nova rodada de revisores e grafos. C1–C7 e suas limitações permanecem controles. A escolha do próximo incremento
depende dos pareceres; dados e verbos não serão preenchidos sem solicitação. Publicação seletiva com verificação
do hook de menos 12 horas integra o encerramento.

## Revisões iniciais concluídas

- LEIGO e LETRAS releram 85 versículos e confirmaram ganhos de `comigo`, mantendo pendências anteriores.
- AUXILIAR entregou cinco grafos, 69 referências e 11 pares conferidos; distinguiu afetação, separação e comparação.
- ARQUITETO apontou reuso seguro para em/entre mediante guardas conjuntas de lema e tradução efetiva.
- BILINGUE submeteu um `entre mim` e três `em mim`, mantendo de comparativo em 3:12 separado por exigir outra
  construção. Controles C1–C7 preservados.
- Especificador recebeu todas as entregas. Baselines e manifestos de hashes preservados no diretório temporário
  aprovado com prefixo `biblia-cycle-8-`.

## Especificação e desenvolvimento

- Revisão commitada em `b5a35a3`.
- C8-OBLIQUE especificada: três `em mim` e um `entre mim`, com 4480/de comparativo excluído.
- Design aprovado e commitado em `3b192db`; implementação em andamento.
- DESENVOLVEDOR_2 preparou critérios de guardas inseparáveis, helpers intactos, baseline conjunta e conflitos
  globais C7, com preservação dos demais domínios.

## Revisão e verificações

Implementação e suíte completa aprovadas. ARQUITETO e DESENVOLVEDOR_2 aprovaram sem bloqueadores ou correções.
D2 executou testes focais C8, conflitos e regressões C1–C7; coordenação executou `go vet ./tools/biblia/...`:
tudo aprovado. Ajustes de expectativas anteriores limitados às combinações agora autorizadas.

## Implementação e validação

- Implementação commitada em `5618ed9`.
- Build e comparação técnica aprovados: quatro traduções em quatro versículos, 2.037 segmentos e 81 versículos
  preservados; dados, tokens e metadados intactos; formatos consistentes.
- Avaliação linguística local aprovada: ganho relacional em `entre mim` e somente formal nos três `em mim`,
  com ressalvas semânticas explícitas e comparativo 4480 preservado.
  Detalhes em `cycle_8_validation.md`.
