# Equipe de desenvolvimento agêntico

Este experimento executa o [plano de desenvolvimento](../plan_automated_development.md) em ciclos numerados.

## Protocolo comum

- Ler `AGENTS.md` e o documento do próprio papel antes de atuar.
- Escrever documentos em português; código, identificadores e commits em inglês.
- Não editar `gen/`: regenerar resultados com `go run ./tools/biblia build`.
- Criar, preencher e corrigir tabelas linguísticas conforme as especificações e revisões do ciclo; avaliar as
  ocorrências afetadas por entradas compartilhadas. Preenchimento existente não é proteção contra revisão.
- Não copiar versos ou frases traduzidas prontas do código ou de tabelas. Dados lexicais, formas verbais e regras
  de construção devem ser reutilizáveis e auxiliar a tradução a partir da fonte.
- Separar fatos observados, hipóteses e limitações. Citar referências e trechos curtos quando houver evidência.
- Priorizar poucos problemas relevantes de compreensão ou fidelidade, incluindo as mudanças relacionadas
  necessárias ao resultado. Não selecionar melhorias apenas por facilidade nem fragmentá-las artificialmente.
- Definir benefício esperado, exemplos de avaliação, escopo, pendências e controles antes de implementar.
  Contagens e cobertura lexical não substituem avaliação da qualidade do texto.
- Otimizar ganho por esforço: escolher poucas famílias recorrentes com alcance substancial, não ciclos textuais
  para uma expressão em um ou dois versículos. Antes do design, estimar alcance efetivo e custo; rejeitar ou
  reagrupar pacotes pontuais demais. Frequência do lema e generalidade futura não são alcance entregue.
- A unidade do ciclo é uma capacidade linguística ampla, não uma expressão: poucas capacidades, não poucos lemas.
  Entregar regras e dados suficientes para usá-la no conjunto inventariado; infraestrutura com uma única entrada
  não basta. Casos pontuais servem de testes ou exemplos da capacidade, e a equipe revisa o conjunto em lote.
- Seleção e encerramento devem responder quanto trabalho de tradução futura o programa passou a fazer sozinho,
  com contextos demonstrados, intervenções manuais restantes e custo, sem confundir potencial com entrega.
- Reutilizar evidências válidas, manter documentos concisos e evitar rodadas preparatórias ou auditorias repetidas
  sem necessidade. Revisão humana final independente pode usar amostra representativa e casos de risco, com
  cobertura declarada e comparação automática integral; não confundir ambas as verificações.
- Cada revisor registra todos os apontamentos em `docs/reviews/<REVIEWER>/cycle_<numero>_<yyyy-mm-dd_hh-mm>.md`.
- Subagentes não fazem commits nem push no repositório do programa. O coordenador integra, verifica e versiona cada
  fase. O PUBLICADOR pode commitar no repositório irmão de publicação, conforme seu papel.

## Fases

1. Revisão: três revisores independentes e o linguista auxiliar produzem seus registros; commit.
2. Especificação e design: o linguista escolhe poucas melhorias e o arquiteto define uma implementação viável; commit.
3. Implementação: desenvolvedor implementa e testa; arquiteto e segundo desenvolvedor revisam; divergências e correções ficam registradas; commit.
4. Validação: regenerar; LEIGO, LETRAS e BILINGUE avaliam independentemente antes/depois e controles, incluindo
   ocorrências afetadas por tabelas compartilhadas. O especificador consolida as evidências de compreensão,
   português e fidelidade; resolver divergências e regressões antes de registrar e versionar a conclusão.
5. Publicação: o [PUBLICADOR](publisher.md) copia o texto validado para `../biblia_ptbr` e commita com hook `time-shift`
   de `-12h`; o coordenador registra o hash e faz push da branch de experimento, sem force. Iniciar o próximo ciclo
   somente após sucesso dessas etapas.

Uma correção meramente formal não basta: demonstrar ganho no problema escolhido e verificar se alguma leitura
incorreta ficou mais provável. Não aprovar uma regressão apenas acrescentando ressalvas. Infraestrutura pode ser
entrega preparatória verificada, sem ser anunciada como melhora textual antes de demonstrá-la.

Os commits identificam ciclo e fase, por exemplo: `cycle 1 / review: record translation findings`.
O registro em `docs/cycles/` informa escopo, comandos, commits, resultados e impedimentos. Um candidato bloqueado
deve ser registrado e substituído por recorte viável ou outra prioridade devidamente analisada. Só interromper o
loop por impedimento da execução como um todo ou decisão indispensável do usuário; explicitar o que falta, sem
declarar sucesso ou continuidade em segundo plano.
