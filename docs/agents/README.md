# Equipe de desenvolvimento agêntico

Este experimento executa o [plano de desenvolvimento](../plan_automated_development.md) em ciclos numerados.

## Protocolo comum

- Ler `AGENTS.md` e o documento do próprio papel antes de atuar.
- Escrever documentos em português; código, identificadores e commits em inglês.
- Não editar `gen/`: regenerar resultados com `go run ./tools/biblia build`.
- Não preencher glossário nem tabelas de verbos sem solicitação específica do usuário.
- Não copiar versículos prontos para o código ou para tabelas. Propor regras reutilizáveis.
- Separar fatos observados, hipóteses e limitações. Citar referências e trechos curtos quando houver evidência.
- Cada revisor registra todos os apontamentos em `docs/reviews/<REVIEWER>/cycle_<numero>_<yyyy-mm-dd_hh-mm>.md`.
- Subagentes não fazem commits nem push no repositório do programa. O coordenador integra, verifica e versiona cada
  fase. O PUBLICADOR pode commitar no repositório irmão de publicação, conforme seu papel.

## Fases

1. Revisão: três revisores independentes e o linguista auxiliar produzem seus registros; commit.
2. Especificação e design: o linguista escolhe poucas melhorias e o arquiteto define uma implementação viável; commit.
3. Implementação: desenvolvedor implementa e testa; arquiteto e segundo desenvolvedor revisam; divergências e correções ficam registradas; commit.
4. Validação: regenerar o texto, comparar com os critérios linguísticos e corrigir regressões antes de prosseguir; registrar e versionar a conclusão.
5. Publicação: o [PUBLICADOR](publisher.md) copia o texto validado para `../biblia_ptbr` e commita com hook `time-shift`
   de `-12h`; o coordenador registra o hash e faz push da branch de experimento, sem force. Iniciar o próximo ciclo
   somente após sucesso dessas etapas.

Os commits identificam ciclo e fase, por exemplo: `cycle 1 / review: record translation findings`.
O registro em `docs/cycles/` informa escopo, comandos, commits, resultados e impedimentos. Um impedimento real de acesso,
validação ou decisão interrompe a execução e fica explícito, sem declarar sucesso ou continuidade em segundo plano.
