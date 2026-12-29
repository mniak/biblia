# Implementação — ciclo 3: C3-NOM

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `1c91f10`, conforme confirmação do coordenador.
- **Estado:** implementação concluída, testes aprovados e pareceres do ARQUITETO e DESENVOLVEDOR_2 aceitos;
  código pronto para o commit de implementação pelo coordenador. Pendente apenas a validação coordenada do corpus,
  incluindo a avaliação linguística do resultado regenerado.

## Implementação e decisões

- `tools/biblia/hebrew/nominal.go`: tipos `Referent` e `NominalSuffix`, reconhecedor `NominalSuffixes` e validação
  privada de palavra. A primeira passagem agrupa pelas quatro primeiras partes textuais e conta blocos; a segunda
  reconhece somente palavras de bloco único. Uma chave que reaparece invalida também seu primeiro bloco.
- Referências com chave extraível e índice inválido, ausente ou partes extras integram o bloco e o invalidam.
  Referências sem chave são barreiras. O parser compartilhado C1/C2 permanece intacto; a restrição de espaços Unicode
  no livro é aplicada somente em C3. Índices são validados numericamente desde 1, sem normalizar as chaves.
- A palavra inteira exige idioma explícito `H`, tamanho de dois a quatro registros, prefixos exatamente vazios,
  `C`, `R` ou `C R`, nome construto penúltimo e sufixo final. O domínio cobre os nove códigos nominais e seis pares
  lema/código autorizados, sem lista de lemas dos nomes ou referências de Rute.
- `tools/biblia/portuguese/nominal.go`: `NominalPossessive` valida UTF-8, letra inicial e apenas letras/marcas no
  hospedeiro. Aplica a matriz exata de valores do sufixo; qualquer abstenção retorna a entrada literalmente.
  Não infere gênero ou número pelo nome, nem identifica antecedentes.
- `tools/biblia/translate/gloss.go`: depois de C1/C2, projeta todos os tokens originais, calcula as decisões em lista
  privada e somente depois aplica as traduções. Todas as guardas consultam o estado anterior à própria C3.
  Somente `Translation` dos sufixos autorizados recebe atribuição.
- `tables/README.md` e `docs/implementation.md`: documentadas a nova exceção estreita, matriz, validação integral,
  preservação de lacunas/omissões e ausência de concordância geral.

Seguido o design mínimo, sem mudanças no pipeline genérico, conjugador, formatos, montador, esquema TSV ou dados.
Não houve nova decisão linguística nem ampliação dos contratos C1/C2. O código é Go e não recebeu comentários novos.

## Testes novos

### Fonte — `hebrew/nominal_test.go`

- Produto dos nove códigos nominais, seis pares de sufixo e quatro sequências de prefixos, sob referências de
  Gênesis e Êxodo e diferentes lemas de hospedeiro; inclui os casos sintéticos Sp3mp e `2004/Sp3fp`.
- Idioma de cada posição, estados e classes excluídas, códigos inválidos/truncados/estendidos/não ASCII,
  combinações de lema/código divergentes, primeira/segunda pessoa e gênero/número não autorizados.
- Prefixos proibidos, segmento interposto, sufixo não final, limites de palavra e sequência de índices.
- Referências inválidas em todas as posições, livro com espaços ASCII/Unicode, números com sinais/espaços,
  zero, caracteres não ASCII e estouro. Zeros à esquerda permitidos nos índices/chaves coerentes.
- Blocos descontínuos após outra palavra ou barreira sem chave, invalidando todos os reaparecimentos;
  registro malformado com mesma chave antes/depois do par; outras palavras válidas permanecem reconhecidas.
- Ordem dos candidatos, ausência de duplicação e preservação da entrada.

### Português — `portuguese/nominal_test.go`

- Matriz completa, referentes zero/desconhecido, formas prontas, entradas incompatíveis, vazias, omitidas,
  arbitrárias e com caixa/espaços diferentes. Repetição sobre a saída confirma idempotência.
- Hospedeiros arbitrários, maiúsculas, letras de outros sistemas de escrita, acentos compostos/decompostos e
  marcas posteriores à primeira letra. Rejeição de marca inicial, UTF-8 inválido, locuções, posse incorporada,
  hífen, dígitos, pontuação, controles e espaços Unicode.

### Composição — `translate/nominal_test.go`

- Guardas de tradução efetiva de nome e sufixo, incluindo entradas ausentes, comparação integral de segmentos,
  tokens e glossários não mutados, gerações repetidas e formas já contextualizadas.
- Quatro referentes, nomes com gênero/número diferentes dos sufixos, hospedeiros de gênero `b` e dual;
  prefixos vazios, omitidos e preenchidos arbitrariamente, sem usar tradução do prefixo para elegibilidade.
- Contraste entre nome prefixado e preposição diretamente hospedeira, além de numerais, nomes próprios, verbos,
  infinitivos e particípios; sufixo não final, prefixos inválidos e omissão interposta por glossário/C1.
- Bloco reaparecido na integração, preservando ambos os blocos repetidos e alterando apenas outra palavra válida.
- Mesmo vetor com C1-OBJ, C1-PAR, jussivo C2 regular reflexivo, forma explícita protegida e jussivo afirmativo.
  A baseline desse teste incorpora explicitamente as decisões anteriores de C1/C2 antes de comparar as duas
  mudanças nominais. A produção separa cálculo e atribuição em dois laços, sem atualização de guardas durante
  o cálculo; os domínios de nome e sufixo também são disjuntos.
- Pausa em cada posição da palavra prefixada, maqaf presente/ausente, round-trip TSV, cobertura e pontuação
  compartilhadas em texto, debug, texto simples e USFM.

Os testes anteriores C1/C2 mantiveram suas expectativas sem alterações. Os novos testes são sintéticos e não
dependem de `gen/`, downloads ou versículos completos copiados do corpus.

## Comandos e resultados

1. `gofmt -w tools/biblia/hebrew/nominal.go tools/biblia/hebrew/nominal_test.go tools/biblia/portuguese/nominal.go tools/biblia/portuguese/nominal_test.go tools/biblia/translate/gloss.go tools/biblia/translate/nominal_test.go`.
2. `go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline`: aprovado
   na primeira execução, incluindo as suítes C1/C2.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes; MACULA executou em aproximadamente dez segundos.
4. `git diff --check`: aprovado.

## Aceite dos pareceres e conclusão da implementação

Conforme confirmação do coordenador, o ARQUITETO e o DESENVOLVEDOR_2 aprovaram C3 sem bloqueadores ou correções
obrigatórias, com seus pareceres concluídos. O DESENVOLVEDOR registra concordância com ambos. As duas revisões
estão encerradas, sem divergências técnicas ou ajustes pendentes.

O código e este registro estão prontos para integração e commit da fase de implementação pelo coordenador.
A aprovação é de implementação e testes; não antecipa a aceitação do corpus ou sua aprovação linguística.

## Validação do corpus pendente

Cabe à validação coordenada posterior ao commit confirmar os 56 candidatos, as 28 alterações exatas do manifesto,
os 2.013 registros integralmente iguais, a cobertura 1.883/2.041 e os 21 versículos modificados/64 idênticos.
Esses números são critérios, não medições realizadas nesta implementação. Conferir os controles nominais já
corretos, os 49 sufixos não nominais e os ganhos/controles de C1/C2. A aprovação linguística exige releitura do corpus;
não se declara resolução de concordância, referentes, léxico ou relativas.

Não houve build, commit/push, edição de `gen/` ou de dados de tabelas, glossários e verbos. O arquivo de workspace
do usuário e o repositório irmão foram preservados sem acesso. A alteração concorrente observada em
`docs/cycles/cycle_3.md` não pertence a este trabalho e não foi editada pelo desenvolvedor.
