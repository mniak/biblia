# Implementação — retomada C9: C9-DESCENT

- **Papel:** DESENVOLVEDOR.
- **Data:** 2026-12-29.
- **Design autorizado:** `3da5057`; protocolo vigente `83cf50e`.
- **Estado:** conjunto implementado, testes aprovados e aprovações técnicas do ARQUITETO e DESENVOLVEDOR_2 aceitas,
  sem bloqueadores; ARQ-C9-01 encerrado após ambas as revalidações. Código pronto para o commit de implementação
  pelo coordenador. Pendentes apenas o build do corpus e as três revisões finais independentes, com síntese
  posterior do LINGUISTA_ESPECIFICADOR.

## Entrega integrada

Implementados dados, evidência sintática, seleção contextual pré-conjugação e realização conjunta do destino.
Os testes compõem `descerás/desceu` e `para a eira` a partir de base, morfologia, relação, artigo e nome separados.
Não há frase traduzida ou referência de versículo no reconhecedor, na seleção lexical ou nas tabelas linguísticas.
Não foi alterada a entrada global 3381/qal=cair nem criada tabela descer.yaml.

### Dados autorizados

Criados os cinco arquivos previstos, cada um com uma linha de dados:

- `tables/hebrew/motion_constructions.tsv`: H, 3381/verb/qal, 1637/noun, descend/destination.
- `tables/portuguese/verb_senses.tsv`: descend, descer, cair.
- `tables/portuguese/relations.tsv`: destination, para.
- `tables/portuguese/nouns.tsv`: eira, f, s, eira.
- `tables/portuguese/articles.tsv`: f, s, a.

Os leitores concretos ficam em hebrew/portuguese; um helper pequeno em `utils/strict_table.go` compartilha apenas
leitura TSV estrita entre os novos leitores e manifesto, sem linguagem de regras. Exigem cabeçalhos/colunas exatos,
campos presentes e sem espaços marginais, dados suportados, chaves únicas e referências de sentido/relação
resolvidas. Duplicatas idênticas também são erros. O gênero português vem do dado nominal, não de Ncbsa.

### Fonte e alinhamento

- `macula/lowfat_manifest.tsv` embutido cataloga revisão/path/hash de RUT 3. É distribuição/integridade, não regra
  linguística. A constante de revisão foi centralizada sem mudar URL efetiva/checksum do TSV.
- `macula.LowfatLoader` obtém recursos apenas para capítulos selecionados pela coocorrência lexical superior.
  Esse filtro é independente das traduções e não exige forma finita; só a árvore autoriza a construção.
- Cache em `assets/macula-hebrew/lowfat/<revision>/`, ignorado pelo git. Verifica hash em toda leitura, inclusive
  offline; cache errado causa erro e não é sobrescrito. Recurso novo passa pelo downloader existente e nova
  verificação dos bytes efetivamente analisados. Progresso informa URL, revisão, path, hash, livro e capítulo.
- Parser `encoding/xml` conserva tipos e todos os filhos de elemento, incluindo desconhecidos. Wrappers não
  são tratados como relações; elementos extras impedem o padrão exato. Não usa campos UBS, frames ou correferência.
- Todos os w do capítulo devem corresponder bijetivamente aos WordIDs. IDs não são decodificados nem reparados.
  Idioma/morfologia/texto usam apenas TrimSpace da fonte; lema usa também remoção de zeros iniciais. Referência
  externa deve coincidir com livro/capítulo/versículo/palavra do token. Diferença Unicode não é normalizada.
- Evidências tipadas retornam três IDs; a ordem de emissão permanece a dos tokens. `hebrew.MotionMatches`
  combina a ligação XML com domínio finito qal, artigo/nome, integridade das palavras e contiguidade do vetor.

### Seleção, conflitos e persistência

`pipeline.GlossWithBaseSelection` prepara o lookup bruto uma vez, fornece cópia ao seletor e valida tamanho/erro
antes da conjugação. Gloss e GlossWithConjugator são wrappers identidade do mesmo corpo. A base selecionada vale
somente para a ocorrência; fallback passivo continua consultando o mapa global original.

A composição aprova base verbal, artigo e nome conjuntamente; só então seleciona a base e agenda o artigo.
Verifica que o conjugador realiza a forma escolhida, conservando prioridade das formas explícitas. Reserva os
índices de verbo e artigo inclusive estáveis. As omissões C1 agora são agendadas no mesmo lote final, também
reservadas quando já omitidas. C2 e C3–C8 continuam usando fonte completa; nenhuma omissão fabrica adjacência.
O aplicador existente verifica conflitos antes de atribuir. Todos os erros retornam antes de WriteGlossed.

Os três pontos levantados na preparação foram fechados conforme design:

1. **Compatibilidade textual:** igualdade estrita sob as transformações acima; sem heurística Unicode/ID.
2. **Cache:** hash revalidado mesmo quando o downloader encontra arquivo existente; parse dos mesmos bytes.
3. **Persistência:** proteção da nova glosa e saídas do livro. 1-tokens pode ter sido importado; cache e livros
   anteriores não sofrem rollback. Erro interrompe antes de render/site e não usa artefatos antigos como fallback.

## Auditoria de consumidores e árvore completa

O inventário anterior à implementação já estava congelado pelo ARQUITETO. A recontagem independente nesta fase
comparou exatamente as mesmas 412 linhas por ID/ref/lema/morph com seu JSON e confirmou igualdade de conjunto:

| Grupo | Quantidade |
|---|---:|
| 3381 qal | 307 |
| 3381 hiphil | 67 |
| 3381 hophal | 6 |
| 1637 nominal | 32 |
| Coocorrências no mesmo versículo | somente RUT 3:3 e RUT 3:6 |

Inventário desta fase, TSV canônico sem cabeçalho:
`/private/var/folders/4m/py3dcxkn7nj2389xswjxp0j00000gp/T/opencode/c9-implementation-consumers.tsv`.
SHA-256: `02c7aa8a981fb07078526fe7ec72f66fd003075293f11d1392a1a0d1545afa46`.
Seu hash difere do JSON anterior porque o formato difere; o conjunto das 412 linhas foi comparado e é idêntico.

Uma verificação Go somente de leitura usou a cópia oficial já auditada em cache temporário isolado, depois removido.
Não criou cache em assets nem executou build do corpus. O loader de produção confirmou:

- Revisão `47db250bd55d0d8577f2a94fba114ef16c35b23c`.
- SHA-256 XML `587de0cdcfd3f20c95411d37e6b700370be4081922cb1f492af1892433a63833`.
- 400 tokens do capítulo alinhados; quatro evidências estruturais V-ADV/DetNP, duas reconhecidas lexicalmente.
- Triplas reconhecidas: `RUT.3.3.8.2 / RUT.3.3.9.1 / RUT.3.3.9.2` e
  `RUT.3.6.1.2 / RUT.3.6.2.1 / RUT.3.6.2.2`.

A cópia temporária é evidência de verificação, nunca dependência de produção ou teste permanente. Os testes
versionados usam fixture mínima documentada e servidor HTTP local. O catálogo de RUT 3 é o único recurso
auditado inicial; novos capítulos candidatos sem catálogo geram erro, exigindo auditoria antes de expansão.

## Testes e resultados

- **MACULA:** manifesto/revisão/path/hash, HTTP local, cache correto offline, cache corrompido sem sobrescrita,
  recurso não catalogado, XML inválido, capítulo incorreto, IDs duplicados/ausentes/extras, cobertura faltante,
  divergências de atributos/texto/ref, Unicode não equivalente por comparação e transformações exatas aceitas.
  Estruturas O/S/PP, elementos extras, DetNP invertido, subárvores reordenadas e IDs arbitrários em outro livro.
- **Hebraico/dados:** modos finitos e todas as terminações, outros lemas em dados sintéticos, palavras simples e
  prefixadas, salto anterior permitido, fronteiras, idioma, palavras repetidas, interpostos e morfologia inválida.
  Sem evidência XML não há candidato. Cabeçalho, duplicatas, campos e domínio das tabelas são verificados.
- **Português:** matriz de base/artigo/nome, abstenção conjunta, dados inválidos/ausentes/duplicados, referências
  de sentido/relação, idempotência, descerás/desceu/que desça e forma explícita prevalecendo sobre a regular.
- **Pipeline:** seleção identidade equivalente, bases brutas, entrada/mapa não mutados, erro/tamanho inválido;
  qal contextual selecionado não muda hophal vazio, outro lema cair ou outro lema descer.
- **Composição:** vetores completos, guards vazias/omitidas/literais, plano ausente autorizado sem candidato,
  recurso exigido mesmo com forma verbal fora do recorte, falha de conjugação, planos duplicados/índices inválidos,
  reserva estável e conflito injetado com C1. Vetor misto C1–C9 preserva resultados das famílias anteriores.
- **Montagem:** pausas em prefixo/verbo/nome, fim de versículo ou palavra seguinte, conjunção vazia/omitida/literal,
  serialização TSV, formatos e cobertura; nome e metadados permanecem independentes.
- **Persistência:** testes em diretórios temporários com dados sintéticos e sentinelas comprovam falhas de dados,
  recurso não catalogado e cache inválido antes de nova glosa/render/site. 1-tokens pode existir após a falha.
  O helper de persistência também testa falhas injetadas de fonte/alinhamento preservando a glosa antiga.

Comandos executados:

1. `gofmt -w` nos arquivos Go de produção e testes novos/alterados.
2. `go test ./tools/biblia/macula ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/pipeline ./tools/biblia/translate ./tools/biblia/utils`: aprovado.
3. `go test ./tools/biblia/...`: aprovado em todos os pacotes, incluindo C1–C8.
4. `go run /private/var/folders/4m/py3dcxkn7nj2389xswjxp0j00000gp/T/opencode/c9-implementation-audit.go`:
   recontagem/alinhamento somente de leitura, resultados acima; nenhum texto de corpus gerado.
5. `git diff --check`: aprovado.

Durante a implementação, um teste inicialmente esperava caído em um conjugador sem dados verbais; a baseline
desse helper produz caido. Corrigido o teste para comparar a baseline e preservar o comportamento, sem ampliar
o escopo. Houve também um erro transitório de compilação de teste por import ausente, corrigido antes da execução
final. Não há falhas pendentes.

## Limites, revisão e validação final

### Correção ARQ-C9-01 — envelope obrigatório de capítulo

Lido o achado do ARQUITETO no parecer 09-19. Confirmada a lacuna: a validação anterior conferia o ID somente
quando encontrava um elemento chapter, permitindo raiz arbitrária com folhas alinhadas. O DESENVOLVEDOR concorda
com o bloqueio e aplicou a correção focal, sem ampliar o domínio linguístico:

- `parseLowfat` exige raiz única `chapter`, sem namespace, conforme o envelope oficial auditado.
- Exige exatamente um atributo `id` sem namespace, igual a `<livro> <capítulo>` solicitado, sem reparação ou trim.
- Rejeita chapter aninhado, raiz desconhecida, wrapper externo, segunda raiz e namespace alternativo no envelope.
- A fixture mínima agora contém `<chapter lang="he" id="RUT 3">`; sua documentação foi ajustada. O teste de
  generalidade também altera o ID do envelope ao mudar livro/capítulo, mantendo IDs de folhas arbitrários.
- Negativos explícitos cobrem envelope ausente, raiz unrelated, ID ausente/incorreto/duplicado/com espaços,
  xml:id no lugar de id, namespaces padrão/prefixado, capítulo aninhado e múltiplas raízes. Todos exigem erro
  e ausência de evidência retornada. Os testes de alinhamento, ordem e estrutura adversa foram mantidos.

Verificações após a correção:

1. `gofmt -w tools/biblia/macula/lowfat.go tools/biblia/macula/lowfat_test.go`.
2. `go test ./tools/biblia/macula ./tools/biblia/translate ./tools/biblia/hebrew -run 'TestLowfat|TestMotion' -count=1`:
   aprovado nos três pacotes, sem cache de resultados, usando fixtures e HTTP local.

Conforme confirmação do coordenador, o ARQUITETO revalidou a correção, encerrou ARQ-C9-01 e aprovou tecnicamente
a implementação sem bloqueadores. O DESENVOLVEDOR registra concordância com esse encerramento e aprovação.
A coordenação também informou aprovação da suíte completa após o ajuste; essa execução é atribuída à coordenação.
Conforme confirmação do coordenador, o DESENVOLVEDOR_2 também revalidou ARQ-C9-01, atualizou seu parecer e
restabeleceu a aprovação técnica. O DESENVOLVEDOR concorda com ambos os pareceres. O achado está encerrado,
sem divergências técnicas ou correções pendentes; código e registro estão prontos para integração e commit
da implementação pelo coordenador.

Permanecem pendentes apenas o build do corpus e as avaliações finais independentes de LEIGO, LETRAS e BILINGUE,
seguidas da síntese do LINGUISTA_ESPECIFICADOR. A aprovação técnica não antecipa o ganho textual nem a aprovação
linguística do resultado regenerado.
Não houve build do corpus, commit ou push nesta correção.

Não foi necessário negociar alteração de domínio ou do plano aprovado. A infraestrutura adicional restringe-se
ao TSV estrito compartilhado, loader/adapter, dados concretos, variante de seleção e preflight por livro.
A produção mantém toda decisão portuguesa em portuguese/dados e toda seleção fonte independente de frases.

Revisar especialmente a classificação XML sem descarte de filhos, a bijeção completa, o filtro superior sem
guarda editorial, os consumidores indiretos do qal, o plano conjunto e a reserva C1 no lote final.

O manifesto textual de quatro campos/dois versículos ainda precisa do build coordenado e comparação integral.
Não se anuncia o corpus como validado. Após revisão técnica e commit, LEIGO, LETRAS e BILINGUE devem avaliar
independentemente ação e destino em 3:1–8 e controles globais, antes da síntese do especificador. Regressão deve
ser corrigida ou ter o recorte revisto; ressalvas não substituem esse trabalho.

Glossários e verbos existentes, dados de nascimento e documentos históricos das relativas permaneceram intactos.
Não houve edição de assets de terceiros, gen, build do corpus, commit ou push. A única execução do fluxo build
foi em testes com fontes sintéticas, dentro de diretórios temporários. Arquivos do usuário e repositório irmão
foram preservados. A alteração concorrente em `docs/cycles/cycle_9.md` não foi editada pelo desenvolvedor.
