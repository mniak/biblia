# Ciclo 4

## Execução

- Início: 29/12/2026, 07:47 (horário local).
- Base: `b314e98`, publicada em `origin/experiment/agentic-development`.
- Implementação anterior: `c8b2b00`; validação: `96f975b`.
- Texto anterior publicado em `../biblia_ptbr`: `d87ed2f`.
- Cobertura inicial: 1.883/2.041 segmentos (92,3%).
- Identificador: `cycle_4_2026-12-29_07-47`.

## Andamento

Rodada de revisores e grafos iniciada. Os ganhos C1/C2/C3 são controles de preservação. A seleção do próximo
incremento depende dos pareceres, sem autorização para preencher glossário ou verbos. A publicação seletiva pelo
PUBLICADOR e a verificação do hook de menos 12 horas integram o encerramento.

## Revisões iniciais

LEIGO e LETRAS concluíram a leitura dos 85 versículos, confirmaram ganhos nominais e registraram complementos
pessoais, relativas e ambiguidades persistentes. BILINGUE, AUXILIAR e ARQUITETO examinam um próximo recorte
preposicional. LINGUISTA_ESPECIFICADOR aguarda essas entregas antes da decisão.

Cópias do debug e do intermediário preservadas como `biblia-cycle-4-baseline.md` e `biblia-cycle-4-baseline.tsv`
no diretório temporário aprovado, fora de `gen/` e do repositório. Manifestos SHA-256 de fontes, intermediários
e tabelas preservados no mesmo local com prefixo `biblia-cycle-4-`.

## Entregas completas

- AUXILIAR: seis pares de grafos, 96 referências e 22 pares sufixo–hospedeiro verificados.
- ARQUITETO: extensão mínima de reconhecimento hebraico e matriz portuguesa, preservando domínio nominal C3.
- BILINGUE: 30 pares de terceira pessoa após `para/com`, com nove mudanças potenciais em oito versículos e 21
  controles já adequados. Primeira pessoa registrada como candidato separado, com decisões adicionais necessárias.
- Todos os pareceres e grafos entregues; LINGUISTA_ESPECIFICADOR seleciona e fecha o próximo recorte.

## Especificação e implementação

- Revisão commitada em `bda29d3`.
- C4-PREP especificada: nove mudanças em oito versículos, com 30 pares elegíveis e 21 estáveis.
- Design aprovado e commitado em `349c73a`.
- DESENVOLVEDOR implementa; DESENVOLVEDOR_2 preparou revisão de reuso da validação de palavras, matrizes exatas
  e decisões C3/C4 calculadas sobre a mesma versão das glosas, antes de atribuições.

## Revisão do código

Implementação concluída; suíte completa aprovada pelo DESENVOLVEDOR. ARQUITETO e DESENVOLVEDOR_2 aprovaram
sem bloqueadores ou correções obrigatórias. D2 executou testes focais C4 e controles C1–C3 com sucesso.
Coordenação executou `go vet ./tools/biblia/...` e conferiu hashes de dados `.tsv`/`.yaml`: tudo aprovado.

## Implementação e validação

- Implementação commitada em `c8f1545`.
- Build e comparação técnica aprovados: nove traduções em oito versículos, 2.032 segmentos e 77 versículos
  preservados; tokens, dados e metadados intactos; formatos consistentes.
- Avaliação linguística local aprovada sem correções; 30 elegíveis e 56 nominais C3 confirmados.
  Detalhes em `cycle_4_validation.md`.
