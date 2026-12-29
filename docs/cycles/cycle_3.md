# Ciclo 3

## Execução

- Início: 29/12/2026, 07:35 (horário local).
- Base: `b00a084`, publicada em `origin/experiment/agentic-development`.
- Texto de entrada: implementação `ad14a61`, validação `913abb5`, publicado em `../biblia_ptbr` no commit `ccafca6`.
- Cobertura inicial: 1.883/2.041 segmentos (92,3%).
- Identificador dos registros: `cycle_3_2026-12-29_07-35`.

## Andamento

Iniciada a rodada de três revisores e linguista auxiliar. C1-OBJ, C1-PAR e C2-NEG são controles de preservação.
O próximo escopo será selecionado após os pareceres. PUBLICADOR participa do encerramento, com commit seletivo
do texto aprovado e verificação do hook de menos 12 horas.

## Revisões recebidas

- REVISOR_LEIGO: leitura dos 85 versículos; confirmou três ganhos C2 e preservação da genealogia. Ambiguidades
  de 2:18 e delimitação de 3:11 continuam registradas, sem regressão nova comprovada.
- REVISOR_LETRAS: leitura dos 85 versículos; confirmou os ganhos, manteve quatro proibições preenchidas como
  pendências e priorizou relações pronominais e relativas.
- AUXILIAR concluiu seis pares de grafos, com 77 referências verificadas. Registrou contrastes entre posse,
  associação nominal, complemento pessoal e sujeito de infinitivo, além de estruturas preposição + nome + sufixo.
- BILINGUE e ARQUITETO concluíram o inventário: 105 sufixos de terceira pessoa, 56 ligados a hospedeiros nominais.
  Desses, 28 já têm `dele`, 26 apresentam `ela` e dois apresentam `eles` para `Sp3fp`. Ganho potencial em 21
  versículos, condicionado às guardas e à precedência que o linguista está especificando.
- Baselines de debug e intermediário preservadas como `biblia-cycle-3-baseline.md` e
  `biblia-cycle-3-baseline.tsv` no diretório temporário aprovado, fora do repositório.
- Manifestos de hashes preservados em `biblia-cycle-3-baseline.sha256` e `biblia-cycle-3-tables.sha256` no mesmo local.

Todos os pareceres iniciais e grafos foram entregues; o LINGUISTA_ESPECIFICADOR prepara um recorte de realização
nominal contextual. Nenhuma alteração de dados ou preenchimento do glossário foi autorizada.

## Especificação

- Revisão commitada em `e22bbae`.
- LINGUISTA_ESPECIFICADOR definiu C3-NOM em `docs/specifications/cycle_3.md`: reconhecimento intrapalavra,
  domínio morfológico fechado e matriz portuguesa exata, com 28 mudanças previstas em 21 versículos.
- Design aprovado e commitado em `1c91f10`. DESENVOLVEDOR concluiu C3-NOM e a suíte completa passou.
- DESENVOLVEDOR_2 preparou critérios de revisão, incluindo palavras descontínuas, guardas Unicode, precedência,
  ausência de cascata e preservação C1/C2.
- Comparador temporário `biblia-cycle-3-compare.go` preparado para conferir o manifesto exato, metadados,
  cobertura e conjunto de versículos após a regeneração.

## Revisão da implementação

ARQUITETO e DESENVOLVEDOR_2 aprovaram o código sem bloqueadores ou correções obrigatórias. O segundo revisor
executou testes focais C3 e controles C1/C2 com sucesso. Coordenação executou `go vet ./tools/biblia/...` com sucesso e
conferiu os hashes de todos os dados `.tsv` e `.yaml` contra a baseline, sem alterações.

## Implementação e validação

- Implementação commitada em `c8b2b00` após aceite dos dois revisores.
- Texto regenerado e comparação técnica aprovada: 28 traduções em 21 versículos, 2.013 segmentos e 64 versículos
  preservados; todos os metadados, tokens e dados de tabelas intactos. Formatos consistentes.
- Avaliação linguística local aprovada, incluindo 56 elegíveis e 49 sufixos não nominais preservados;
  detalhes em `cycle_3_validation.md`.

## Publicação

- Validação commitada em `96f975b`.
- Texto publicado em `../biblia_ptbr`: `d87ed2f176ad54711517f89d7d777fe8acc8836d`.
- Commit seletivo contém somente texto simples, USFM e `publications/cycle_3.md`; arquivos alheios preservados.
- Cópias e blobs commitados iguais byte a byte à saída validada.
- Hook confirmado: execução real em 29/12/2026, 10:47:04 UTC; autor e committer em 28/12/2026, 22:47:04 UTC.
- SHA-256 do texto: `69441dcef58510c6317cda16c648830ffaee11b211b7f6c10572f4275a226255`.
- SHA-256 do USFM: `b60286ff2cb942b39686c839a6a647a3de06cd104e0b060b040957c3611d3da4`.
- Destino e índice limpos após publicação.
