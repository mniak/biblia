# Design — retomada C9: C9-DESCENT

## 1. Decisão, evidência e liberação

Implementar [C9-DESCENT](../specifications/cycle_9_resumption.md), sob o protocolo revisado, como um problema
integrado de **ação descendente e destino**. **Design viável e liberado para implementação.** O transporte de
sintaxe foi confirmado; não há necessidade de parser geral, motor de regras ou inferência de adjacência.

Não alterar 3381/qal no glossário global. Os dados novos selecionam um sentido contextual de descer, uma relação
de destino e sua realização portuguesa. Não criar uma entrada contendo descer para a eira. Nascimento e a regra
geral de relativas continuam adiados separadamente.

### Conferência oficial independente

Reconsultado por GET o arquivo oficial:

`https://raw.githubusercontent.com/Clear-Bible/macula-hebrew/47db250bd55d0d8577f2a94fba114ef16c35b23c/WLC/lowfat/08-Rut-003-lowfat.xml`

341.079 bytes; SHA-256:
`587de0cdcfd3f20c95411d37e6b700370be4081922cb1f492af1892433a63833`.
É idêntico à cópia da auditoria anterior, mas essa cópia temporária não será dependência de produção.

Ambas as orações têm exatamente estes filhos XML de conteúdo:

| Verbo (WordID) | Morph | Pai | Segundo filho | Folhas diretas do DetNP |
|---|---|---|---|---|
| `o080030030082` | Vqq2fs | wg class=cl rule=V-ADV | wg role=adv class=np rule=DetNP | `o080030030091` 1886a/Td; `o080030030092` 1637/Ncbsa |
| `o080030060012` | Vqw3fs | wg class=cl rule=V-ADV | wg role=adv class=np rule=DetNP | `o080030060021` 1886a/Td; `o080030060022` 1637/Ncbsa |

O primeiro filho é w diretamente com role=v. Todos H; texto, lema e morfologia das folhas coincidem com tokens.
As conjunções `o080030030081` e `o080030060011`, 2050b/C, são irmãs externas dos cl, não filhas desses cl.
As folhas verbo/artigo/nome são contíguas no vetor. Em 3:3 há salto de palavra antes da conjunção/verbo, fora
do domínio; não impor continuidade de todo o versículo. As palavras nominais têm atnah no nome.

Conferidos **todos os 400 tokens do capítulo 3**, com conjunto de WordID igual às 400 folhas w únicas do XML,
e igualdade de idioma, lema, morph e texto sob as transformações do importador descritas abaixo.

### Consumidores recontados

TSV integral fixado: 3381 verbal hebraico tem **307 qal, 67 hiphil, seis hophal**; 1637 nominal hebraico tem
**32 registros**. Somente **RUT 3:3 e RUT 3:6** contêm simultaneamente as duas chaves 3381/qal e 1637/noun.
A premissa 307/32/duas coocorrências está confirmada. Coocorrência é somente filtro superior para obter recurso;
o reconhecimento dos dois candidatos depende dos vínculos XML acima.

Inventário técnico de 412 linhas (380 verbos + 32 nomes), com IDs/ref/lema/morph e coocorrências, congelado em
arquivo temporário de auditoria:
`/private/var/folders/4m/py3dcxkn7nj2389xswjxp0j00000gp/T/opencode/c9-syntax-audit/descent-consumers.json`.
SHA-256 `403da0da53c614baa5330ee020e3c85512f9cbe894da0c035f6899dc43640a4b`.
O relatório de implementação/validação deverá registrar novamente esse conjunto ou um resumo verificável;
não colocar referências desse inventário na regra executável.

## 2. Fonte versionada: obtenção, cache e erro

### Manifesto pequeno de recursos auditados

Adicionar ao pacote `macula` um manifesto de distribuição versionado, por exemplo
`tools/biblia/macula/lowfat_manifest.tsv`, embutido com go:embed, com cabeçalho:

```text
revision	book	chapter	path	sha256
```

Linha inicial: revisão MACULA acima, book RUT, chapter 3, path `WLC/lowfat/08-Rut-003-lowfat.xml`, hash acima.
Isso é **índice de recurso e integridade**, não condição linguística: o reconhecedor não lê RUT/3 nem o path.
É suficiente porque o levantamento integral demonstrou somente esse capítulo como necessário ao domínio atual.
Outro capítulo solicitado por candidatos de dados futuros, sem entrada auditada, deve gerar erro claro de recurso
não catalogado; nunca inferir hash ou cair para adjacência. Expandir manifesto exige auditar o recurso adicional.

Não baixar todos os capítulos nem consultar main/API Git durante um build para descobrir versão. Centralizar a
constante de revisão hebraica hoje presente na URL TSV em `macula/download.go`, sem mudar seu valor ou checksum;
manifesto lowfat deve usar essa mesma revisão, com validação de unicidade de book/chapter e campos obrigatórios.

### Seleção de capítulos necessários

Depois de importar tokens e ler os dados de construção, enumerar capítulos do livro solicitado que possuam
no mesmo versículo pelo menos um verbo da chave lexical fonte e um nome da chave de complemento. Usar as chaves
dos dados, sem filtrar por tradução portuguesa, forma finita ou adjacência. Esse filtro só evita downloads
irrelevantes; não realiza nem aprova a construção. Não buscar recurso por uma referência de exemplo codificada.

Livro sem esse limite superior não requer lowfat. Capítulo candidato requer o recurso mesmo se a matriz de
tradução depois se abstiver; fonte ausente não pode ser encoberta por uma guarda editorial contingente.

### Loader `macula`

Adicionar loader dedicado de lowfat, usando `download.File` para transferência e verificação de arquivos novos.
Cache sugerido:
`assets/macula-hebrew/lowfat/<revision>/<basename-of-catalogued-path>`.

**Verificar SHA-256 dos bytes também quando o arquivo já existe**, em toda leitura usada para a execução.
`download.File` retorna cedo para cache existente e sozinho não garante isso. O wrapper lowfat deve validar
o cache e versão do manifesto antes do parse; não é necessário alterar indiscriminadamente o comportamento
compartilhado de download para os demais recursos.

- Cache presente e correto: nenhuma rede necessária; parse offline permitido.
- Cache presente e incorreto: erro diagnóstico, sem sobrescrever silenciosamente ou usar como fallback.
- Cache ausente: baixar URL oficial de revisão fixa pelo helper existente; verificar novamente os bytes lidos
  pelo loader e analisar exatamente esses bytes. HTTP/IO/hash/XML inválido retorna erro.
- Path do manifesto deve ser relativo seguro sob `WLC/lowfat/`, sem travessia, e hash válido com 64 dígitos hex.
- Registrar URL/revisão/path/hash/book/chapter efetivamente usados no diagnóstico/progresso e relatório de validação.
  Não registrar conteúdo lexical desnecessário ou transformar logs em decisões de tradução.

Carregar de modo preguiçoso no fluxo `glossBook` de build/serve, que já conhece tokens e tabelas. Passar um
writer de progresso do comando ou pequeno carregador injetável para testes; não acoplar rede ao reconhecedor.
`SetupSources` continua preparando TSV/submódulos; não deve baixar XML para comandos de glossário sem necessidade.

### Fronteira de persistência negociada e resolvida

Conforme confirmação do linguista: proteção **por livro, a partir da nova glosa**. `importBook` pode já ter
gravado 1-tokens. Falha de dados/fonte/alinhamento/reconhecimento inválido impede escrever o novo 2-glossed e
gerar as saídas desse livro nessa execução. Intermediários/saídas antigos podem permanecer, mas não são usados
como fallback nem reportados como nova validação. Não executar renderBook após erro de glossBook.

O build não é transação: não prometer rollback de tokens, cache ou livros anteriores. O serve mantém seu
tratamento de build failed sem reload de sucesso; a existência de site antigo não atesta geração nova.
Propagar erro em inglês até o fluxo existente de cobra.CheckErr, sem ajuda de uso nem RunE.

## 3. Leitura XML e alinhamento mínimo

Usar `encoding/xml`, sem XQuery em produção. Ler uma representação pequena e ordenada dos elementos wg/w
com atributos necessários: class, rule, role, xml:id, ref, lang, strongnumberx, morph e texto da folha.
Não importar gloss, domínios UBS, frame, subjref, participantref ou decodificar IDs por posições.

Preservar a identidade e o tipo de **todos os filhos de elemento** nas estruturas examinadas. Comentários e
whitespace entre elementos não são filhos de conteúdo; um elemento extra, c, pc ou wrapper não reconhecido
não pode ser descartado para tornar cl/DetNP elegível. Documentos lowfat podem conter sentence/p/milestone:
esses wrappers não são nós de regra e seu texto não cria folha morfológica.

O adaptador MACULA conserva o conjunto global de folhas w por capítulo para validação e devolve evidência
tipada de relações candidatas V-ADV/DetNP com três IDs, além de proveniência. Não é necessário expor uma
árvore pública genérica ao restante da aplicação. A identificação da forma XML pertence a `macula`; o teste
de domínio morfológico/lexical e palavras pertence a `hebrew`.

### Alinhamento obrigatório

Mapear por xml:id igual a WordID, sem proximidade, conteúdo parecido ou índice presumido. No capítulo carregado,
exigir IDs únicos em folhas e tokens e cobertura bijetiva entre ambos. Validar em todas as folhas do capítulo:

- `lang` e `morph`: igualdade após apenas TrimSpace dos valores da fonte, como o importador TSV;
- `strongnumberx`: TrimSpace e remoção de zeros iniciais exatamente como o importador; comparar a Lemma;
- texto da folha: concatenar somente seu conteúdo textual e aplicar `strings.TrimSpace`, como o TSV;
- `ref`: validar correspondência de livro/capítulo/versículo/palavra com a Ref local. O índice local de morfema
  vem do token e WordID, não de decodificação do ID remoto. Conferir a origem do capítulo contra o pedido.

**Não normalizar Unicode, remover acentos, reparar IDs ou reordenar tokens.** Os 400 tokens atuais de RUT 3
passam pela comparação exata descrita. Divergência futura, inclusive equivalente Unicode mas não igual após
TrimSpace, é erro diagnosticado e exige auditoria; não ampliar a compatibilidade por heurística neste ciclo.
Compostos de outros capítulos podem requerer suporte adicional no futuro: o loader deve diagnosticá-los se
não alinharem, nunca transplantar atributos de ancestral sem decisão documentada.

A ordem global da árvore pode diferir da ordem fonte. Usar mapa de IDs para membros, não traversal para emitir
tokens. Para o DetNP do domínio, os dois filhos diretos precisam corresponder a artigo/nome nessa ordem fonte;
outra organização desse grupo é abstenção. Reordenação de subárvores não relacionadas não invalida alinhamento.

XML malformado, IDs duplicados/ausentes, capítulo errado, versão/hash incompatível e folha desalinhada são erros.
Uma árvore íntegra com estrutura O/S/PP, outro verbo/nome ou qualquer condição linguística fora do domínio é
abstenção. Não confundir incompatibilidade de recurso com construção válida que simplesmente não se aplica.

## 4. Dados reutilizáveis: esquemas e validação

Adicionar arquivos editáveis sem frases ou referências de versículo. Nomes abaixo são o contrato proposto:

### `tables/hebrew/motion_constructions.tsv`

```text
language	verb_lemma	verb_class	verb_stem	complement_lemma	complement_class	sense	relation
H	3381	verb	qal	1637	noun	descend	destination
```

A linha seleciona valência/sentido sob a estrutura fechada auditada, não casa uma sequência de frase. O código
estrutural deste incremento é exclusivamente V-ADV/DetNP; não expor uma linguagem de padrões configurável.
Os traços finitos e as referências continuam sendo validados a partir da fonte.

### `tables/portuguese/verb_senses.tsv`

```text
sense	infinitive	accepted_base
descend	descer	cair
```

O infinitivo selecionado também é base de entrada aceita para estabilidade, além de accepted_base. Não guardar
formas flexionadas ou complemento nominal nessa linha.

### `tables/portuguese/relations.tsv`

```text
relation	preposition
destination	para
```

### `tables/portuguese/nouns.tsv`

```text
lexeme	gender	number	singular
eira	f	s	eira
```

### `tables/portuguese/articles.tsv`

```text
gender	number	definite
f	s	a
```

A guarda do nome consulta o lexema português exato da glosa, exige a linha nominal aprovada e singular idêntico
ao lexema. O dado não fornece gênero a nomes vizinhos ou inferido pelo b de Ncbsa. O artigo efetivo deve ser
exatamente o, o artigo definido calculado (a), ou a realização composta calculada (para a). O valor o é a
entrada editorial protegida pela especificação, não condição de análise hebraica. A composição concatena
preposição de relation, espaço e definite; não armazena para a ou eira junto ao verbo.

Leitores pequenos com cabeçalho/quantidade de colunas exatos e erro contextual por arquivo/linha. Podem usar
os padrões TSV existentes; não é necessário unificar todos os leitores do projeto. Dados portugueses ficam
no pacote portuguese; seleção fonte fica em hebrew. Não colocar português em pipeline ou macula.

Exigir arquivos presentes no build configurado para este recurso, campos obrigatórios não vazios e sem
whitespace nas extremidades, chaves únicas, referências de sense/relation resolvidas e validação do domínio
suportado. Duplicata, mesmo idêntica, é erro para impedir precedência por ordem. Não admitir duas linhas que
possam selecionar a mesma ocorrência. Valores morfológicos incompatíveis ou infinitivo não reconhecido são
erros de dados, não fallback silencioso. O recorte não precisa implementar outros gêneros/números ou padrões.

Essas tabelas novas têm hashes autorizados e devem ser revisadas. Preservar glossários existentes, verbos,
reflexivos e dados C1–C8. Não criar descer.yaml vazio: verificar descerás, desceu e desça por regra.

## 5. Reconhecimento e decisão conjunta

Em `hebrew`, função específica recebe tokens projetados, evidência de três IDs já alinhados e linhas de
construção. Retorna índices de verbo/artigo/nome e identificador de sentido/relação, sem português.

Exigir cumulativamente:

- cl class=cl/rule=V-ADV com exatamente dois filhos de conteúdo: w role=v e wg role=adv/class=np/rule=DetNP;
  DetNP com exatamente duas w diretas. Nenhuma oração, S/O/PP, coordenação ou elemento extra dentro desse cl.
- Verbo H/3381/qal: seis bytes `Vq` + p/q/i/w + uma de 1cs/1cp/2ms/2fs/2mp/2fp/3ms/3fs/3cs/3mp/3fp/3cp.
- Artigo H/1886a/Td e nome H/1637/Ncbsa exatos, com classes compatíveis com os dados de construção.
- Folhas mapeadas a posições contíguas verbo, artigo, nome no vetor original. A relação XML é pré-condição;
  essa contiguidade nunca substitui a árvore.
- Palavra do verbo inteira: somente verbo ou 2050b/C + verbo; conjunção fora do cl. Palavra nominal inteira:
  artigo + nome, sem mais registros. Helpers privados de palavras válidas/únicas podem ser reutilizados sem
  modificar os contratos antigos. Não tratar blocos filtrados consecutivos como adjacência original.
- Mesma referência de versículo; diferença numérica de palavra nominal/verbal igual a um. Não exigir que a
  palavra anterior ao verbo seja numericamente consecutiva. Prefixo permitido é preservado literalmente.

Pausas não restringem reconhecimento e permanecem em cada segmento. Índices repetidos/descontínuos ou palavra
malformada invalidam o candidato; evidência desalinhada, diferentemente disso, já gerou erro no loader.

### Realização portuguesa atômica

A função portuguesa recebe a base verbal **antes de conjugar**, a tradução efetiva do artigo/nome e os dados
aprovados. Exige base cair ou descer, nome eira com dado nominal válido e artigo o/a/para a, todos exatos.
Locução personalizada, vazio ou omissão em qualquer componente causa abstenção do conjunto. Não reconhecer
base procurando caiu/cairás na saída. Não alterar nome ou preencher lacuna.

Quando todas as guardas passam, selecionar descer e realizar destino+artigo como para a. A conjugação do verbo
usa a morfologia original e o mesmo conjugador normal, com prioridade de formas explícitas de descer se fornecidas
em teste. Não modificar tense, participante ou ordem. A seleção é por ocorrência; não substitui o mapa global
do qal e não altera derivação de hophal/niphal/pual em outra ocorrência.

## 6. Transporte mínimo da base antes da conjugação

Evitar lookup paralelo ou reconstrução de glosas portuguesas. Acrescentar ao pipeline uma variante estreita do
fluxo existente, preservando Gloss e GlossWithConjugator como wrappers do mesmo corpo:

```go
func GlossWithBaseSelection(tokens []Token, glossaries map[string][]GlossaryEntry,
    selectConjugator func(int, Glossed) Conjugator,
    selectBases func([]string) ([]string, error)) ([]Glossed, error)
```

O pipeline prepara os mapas como hoje e um vetor das traduções brutas por token, usando o mesmo lookup uma vez.
Passa uma cópia desse vetor à função de seleção, antes de conjugar qualquer token. Exige vetor retornado com
o mesmo tamanho; erro interrompe a glosa. O pipeline não conhece sentido descendente, gênero, preposição ou
treebank. Wrappers antigos usam seleção identidade e mantêm assinatura/comportamento; a variante com erro
é usada pela composição nova. Fatorar o corpo, não duplicar a lógica de passivas/nomes/relativos.

No laço, usar o valor selecionado por ocorrência como base, mas **consultar o qal global original** para
fallback passivo. Nunca atualizar o mapa compartilhado com descer. Esse detalhe protege consumidores indiretos.

Em `translate`, uma closure de seleção valida todas as guardas conjuntas com o vetor bruto, decide as
construções e devolve uma cópia com somente as bases verbais autorizadas alteradas. Guarda também os índices
de artigo e sua realização calculada para aplicação posterior. Antes de devolver, validar duplicação de
alvos dentro das construções. Não alterar a base de um candidato cuja guarda de artigo/nome falhou.

Esse arranjo é seleção lexical, não escrita prematura de uma glosa persistida. A glosa é inteiramente local;
as guardas do par foram aprovadas antes da seleção. Se Conjugate da base selecionada não puder realizar a forma
reconhecida, isso deve ser erro diagnóstico, não perda silenciosa do verbo. A composição pode verificar a
realização pelo mesmo conjugador para a forma finita aprovada antes de aceitar o plano; não repetir o lookup.
Não há mudança da interface Conjugator ou de sua prioridade de tabelas.

## 7. Escritas, conflitos e C1

Todos os planos de construção e C3–C8 são calculados de fonte estável e traduções anteriores às atribuições
contextuais. O domínio verbal finito não coincide com sufixos ou marcadores, mas validar essa propriedade,
em vez de confiar numa prioridade tácita.

Conservar o aplicador de lote com validação integral antes de atribuição. Para C9, reservar no lote **ambos
os índices** de verbo e Td, inclusive quando já estáveis; a tradução verbal calculada pelo pipeline pode ser
agendada com seu próprio valor para registrar propriedade do índice. Isso permite detectar escrita concorrente
mesmo quando a seleção da base já foi materializada na glosa temporária. Artigo recebe a forma composta; nome
não é alvo. Registrar somente diferenças reais no manifesto, não reservas de índice.

Fechar também a lacuna de sobreposição C1: ao agendar as omissões C1, incluí-las no mesmo lote final, reservando
os respectivos índices mesmo se já omitidos. **Não usar omissões C1 para decidir fonte/contexto.** O contexto C2
usa negação Tn, fora de C1; C3–C8 dependem dos tokens originais e suas guardas não usam tradução de marcador
omitido como hospedeiro elegível. Testar explicitamente a equivalência anterior dessas famílias após esse
ajuste mecânico. Assim, conflito C1/C9 seria erro detectado, não sobrescrita que passa fora do aplicador.

`glossTokens` pode receber uma opção/plano de construção privado da camada translate; evitar alterar dezenas
de APIs com árvore genérica. Usar helper privado adicional ou parâmetro opcional tipado para os testes antigos,
sempre com caminho sem construção equivalente ao comportamento atual. O build de produção não pode omitir
um plano obrigatório após falha de recurso: a ausência autorizada corresponde somente a não haver candidato
lexical no livro. Não tornar erro de loader um plano vazio.

Em qualquer erro, retornar nil/erro, antes de WriteGlossed e saídas do livro. A aplicação do lote pode trabalhar
sobre glosas provisórias; o contrato não requer rollback do cálculo em memória nem do arquivo 1-tokens.

## 8. Testes de fonte, dados, seleção e comportamento

### Recursos e XML

- Testar manifesto/revisão, hash correto/incorreto, cache existente validado sem rede, cache ausente, falha HTTP,
  recurso não catalogado e XML inválido. Usar servidor HTTP de teste/injeção local, não rede real na suíte.
- Fixture pequena com o padrão oficial e metadados auditados; pode conter fragmentos XML necessários à estrutura,
  não versículos traduzidos. Registrar origem/revisão. Casos sintéticos com outros livros/lemas/WordIDs evitam
  codificar RUT 3 na regra.
- IDs duplicados, folhas faltantes/extras, capítulo errado, WordID ausente, lema/morph/lang/text divergentes:
  erro antes de glosa persistível. Testar TrimSpace e zeros do lema aceitos exatamente como importador;
  diferenças Unicode além disso rejeitadas, não reparadas.
- Ordem de subárvores diferente da textual não muda tokens/emissão; DetNP invertido ou árvore mesma cadeia
  linear sob O/S/PP/oração extra não é elegível. Elementos desconhecidos/interpostos não podem desaparecer
  ao decodificar. Testar texto/nome/verbos iguais sem relação XML: abstenção, nunca fallback por adjacência.

### Dados e reconhecimento

- Validar esquemas, duplicatas, chaves cruzadas, gênero/número inválidos, missing sense/relation/artigo e infinitivo
  inválido. Erros de dados não se tornam abstenção silenciosa. Não inserir linhas por referência para passar testes.
- Domínio completo de modos finitos/terminações autorizado; excluir jussivo/coortativo/imperativo/infinitivo/
  particípio, outro tronco, outro lema, nome ou artigo divergente.
- Palavra verbal simples/prefixada, conjunção externa, nome imediatamente seguinte, salto anterior permitido;
  limites de versículo, índice, idioma, palavras descontínuas e interpostos/lacunas/omitidos bloqueiam candidato.

### Seleção lexical e atomicidade

- Pipeline com seleção identidade mantém glosa anterior; seletor recebe bases brutas consistentes e não muda
  mapas/entrada. Seleção de um qal não altera fallback passivo de outro token. Teste explícito de hophal vazio
  derivado ainda de cair; outros lemas que usam cair e outro lema que usa descer permanecem controles.
- Base cair/descer, artigo o/a/para a e nome eira: resultados consistentes, idempotência e preservação da conjunção.
  Variar isoladamente os três componentes com personalizado/vazio/-/locução/caixa/espaços: zero meia aplicação.
- Formas regulares descerás, desceu e desça em teste técnico; forma explícita de descer prevalece. Não armazenar
  formas dos versos. Não mudar dar/cair/portar/gerar ou dados de nascimento.
- Vetor misto C1–C9: índices verbais/artigos disjuntos; injetar conflitos com C1 e lote anterior e exigir erro antes
  de persistência. Reserva de alvo estável também conflita. Preservar os testes de atomicidade C7.
- Pausa em verbo, prefixo e nome, fim/início de versículo, TSV e formatos, metadados e cobertura. O atnah do nome
  permanece após eira; a inserção de para a não muda identidade do morfema Td ou texto-fonte.

### Persistência por livro

Testar fonte/alinhamento/dados com falha e sentinela de glosa antiga: nenhuma nova gravação de 2-glossed ou
saída do livro. 1-tokens pode existir após importação; não exigir rollback. Testar que o fluxo retorna erro e
não chama renderBook/site como se o livro houvesse sido atualizado. Arquivo antigo nunca é fallback da correção.

## 9. Manifesto, compartilhamento e validação independente

Baseline C8 publicada e preservada. Quatro campos esperados, somente como avaliação:

| Ref | Antes | Depois |
|---|---|---|
| RUT.3.3.8.2 | cairás | descerás |
| RUT.3.3.9.1 | o | para a |
| RUT.3.6.1.2 | caiu | desceu |
| RUT.3.6.2.1 | o | para a |

2.041 registros; 2.037 demais integralmente iguais e outros campos dos afetados intactos. Dois versículos mudam,
83 permanecem idênticos. Cobertura 1.883/2.041. Dados novos possuem hashes novos autorizados; arquivos existentes
não selecionados permanecem iguais. Não apresentar o aumento de vocábulos como aumento de cobertura.

Revalidar o inventário integral 307/67/6/32 e as duas coocorrências, com a árvore como classificador efetivo.
Não confundir preservação dos 305 qal fora da construção e passivos com aprovação lexical desses contextos.
Proteger JOS 18:16, ISA 15:3, PSA 7:17 e GEN 37:25 conforme especificação; 5307 em Rute conserva caiu, hiphil
de ילד conserva a genealogia, todos os outros 1637 fora do vínculo permanecem. Não trocar bases por string global.

Após testes e build coordenados, obter três avaliações independentes, antes da síntese:

- LEIGO: instrução/cumprimento em 3:1–8 agora permitem compreender deslocamento e destino, sem queda/acidente
  ou objeto derrubado?
- LETRAS: flexão, regência, determinante, ordem e pausa compõem o destino; continuação não reatribui ação à sogra?
- BILINGUE: direção, participante, instrução/narrativa e consumidores fora do domínio preservados?

Ganho exige ação **e** destino. Se houver regressão, corrigir ou rever escopo antes de publicar; uma ressalva
não substitui solução. O candidato relativo geral e nascimento continuam pendências próprias, sem paralisar
esta entrega nem receber aprovação indireta.

## 10. Escopo de implementação e comandos futuros

Pacotes: loader/adapter/manifesto em macula; reconhecimento/dados fonte em hebrew; dados/realização em portuguese;
pequena variante genérica de seleção de base em pipeline; orquestração/preflight e lote em translate. Preferir
funções e structs concretos; não criar linguagem de regras, grafo universal, parser português ou subsistema de cache.

Documentar dados, procedência e novas fronteiras em assets/README.md, tables/README.md e docs/implementation.md.
Comandos posteriores: testes focais desses pacotes, `go test ./tools/biblia/...`, depois build coordenado por
`go run ./tools/biblia build`. Nenhum desses comandos foi executado nesta fase de design.

Esta entrega documental consultou apenas recursos oficiais fixados e arquivos locais; reteve inventário em
temporário de auditoria. Não implementou código, não criou tabelas/fixtures no repositório, não alterou assets/gen,
não executou build, commit ou push.
