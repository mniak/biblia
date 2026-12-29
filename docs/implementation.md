# Implementação

## Componentes (`tools/biblia/`)

| Pacote | Responsabilidade |
|---|---|
| `translate` | Comandos `build`, `serve`, `glossary`, seleção contextual do conjugador e composição dos marcadores |
| `site` | Gerador do site estático (modelos embutidos) |
| `serve` | Servidor local com recarga automática |
| `macula` | Baixa a tabela do MACULA e a divide em tokens |
| `strong` | Lê o dicionário de Strong |
| `wordnet` | Sugere palavras para as glosas, cruzando dois wordnets |
| `download` | Baixa dados de terceiros em versão fixa |
| `pipeline` | Tokens, glossário, glosa, texto e USFM |
| `hebrew` | Análise e transliteração hebraica; reconhecimento de C1-OBJ, C1-PAR, C2-NEG e sufixos nominais C3-NOM |
| `portuguese` | Tudo o que depende do português: conjugação, transliteração fonética e política de omissão dos marcadores |

## Uso

Tudo roda a partir da raiz do repositório. Com [direnv](https://direnv.net), rode `direnv allow` uma vez, e o
`.envrc` coloca o atalho `biblia` (um `go run`) no `PATH`. Sem direnv, use `go run ./tools/biblia`.

```
biblia build            # gera texto, USFM e site dos livros de booknames.tsv
biblia glossary         # atualiza o glossário de cada língua com todos os livros
go test ./tools/biblia/{download,wordnet,macula,strong,pipeline,portuguese,hebrew,serve,sources/byzantine}/
```

Os submódulos e a tabela do MACULA (84 MB) que faltarem são baixados pelo `build`. O `build` não atualiza o glossário: rode
`glossary` depois de atualizar as fontes. O uso das tabelas está em
[`tables/README.md`](../tables/README.md).

## Site e publicação

Para ver o site, rode `biblia serve` e abra <http://localhost:8080> (`--address` muda o endereço). Ele observa
`tables/`, gera de novo a cada mudança e recarrega o navegador. Mudanças no código ou nos modelos do site exigem
reiniciar o comando.

Na Vercel, o `vercel.json` roda `tools/vercel-build.sh`, que instala o Go se preciso e executa o `build`, e publica
`gen/output/site`. Os submódulos precisam ser públicos.

## Regras de importação

- A referência `RUT 1:1!2` dá o livro, o capítulo, o versículo e a palavra; os segmentos são numerados na ordem.
- Só são lidas as colunas `xml:id`, `ref`, `text`, `strongnumberx`, `stronglemma`, `english`, `morph` e `lang`.
- A tabela vem de uma versão fixa, conferida por SHA-256.
- A definição de Strong só é usada quando as consoantes do verbete batem com as do lema, porque os números de prefixos e
  sufixos coincidem com números de Strong de outras palavras.

## Realização dos marcadores

Na glosa, `translate.glossTokens` aplica a política portuguesa sobre o resultado da glosa contextual, antes de gravar
o TSV. `hebrew.MarkerOf` reconhece a função com idioma, lema, morfologia e contexto da fonte;
`portuguese.OmitMarker` decide sua omissão. Somente `Translation` dos marcadores reconhecidos recebe `-`.
O [design do ciclo 1](designs/cycle_1.md) define os limites e os controles de preservação.

## Conjugação contextual

`pipeline.GlossWithConjugator` seleciona um conjugador uma vez por token, recebendo o índice e a glosa anterior
efetiva. `Gloss` mantém sua assinatura e delega com seleção constante. O pipeline transporta contexto sem conhecer
as regras hebraicas ou a política portuguesa.

Para C2-NEG, `translate.glossTokens` consulta `hebrew.NegativeJussive` com os antecessores imediatos e a pausa da
negação. Quando a fonte é elegível, a adaptação de `WithNegativeJussive` fornece uma visão imutável do conjugador:
somente a tradução negativa exatamente `não` ativa a política. Essa visão impede apenas a inserção automática da
partícula no jussivo regular, inclusive no auxiliar passivo regular; formas preenchidas diretas, equivalentes ou
herdadas continuam retornando antes desse caminho. Os mapas são compartilhados somente para leitura.

As omissões C1 são aplicadas depois dessa glosa. Formatos, metadados e esquema TSV permanecem os mesmos. O
[design do ciclo 2](designs/cycle_2.md) prevê três alterações no corpus atual e preserva quatro construções com
formas explícitas de `ir`, `vir` e do auxiliar `ser`; a confirmação depende da validação após o build.

## Dependência nominal de terceira pessoa

`hebrew.NominalSuffixes` analisa o vetor original inteiro em duas passagens: agrupa blocos pelas chaves textuais
das palavras e conta reaparecimentos, depois valida cada palavra única e reconhece nome construto e sufixo final.
Registros malformados com a mesma chave invalidam o bloco; não são descartados para criar adjacência artificial.
A infraestrutura privada em `hebrew/word.go` é compartilhada por C3/C4/C5: `uniqueWordBlocks` agrupa e elimina chaves
reaparecidas; `validHebrewWord` verifica idioma, referências, chave comum e índices consecutivos. A restrição de
espaços no livro se aplica a essas palavras, sem alterar o parser compartilhado de C1/C2.

`portuguese.NominalPossessive` recebe os traços reconhecidos e as traduções efetivas. Exige hospedeiro de palavra
única Unicode e aplica somente a matriz autorizada de `dele/dela/deles/delas`; demais valores, lacunas e omissões
permanecem literais. As formas não dependem do gênero/número do nome nem resolvem antecedentes.

Depois de C1/C2, `translate.glossTokens` calcula todas as decisões nominais e preposicionais antes de atribuir os resultados aos
sufixos. Somente `Translation` pode mudar, sem cascata entre guardas. Pipeline genérico, conjugador, montador,
formatos e esquema TSV permanecem intactos. O [design do ciclo 3](designs/cycle_3.md) prevê 28 alterações em
21 versículos, ainda sujeitas à comparação coordenada com a baseline C2.

## Complemento preposicional de terceira pessoa

`hebrew.PrepositionalSuffixes` reutiliza a validação privada de palavra inteira, mas exige exatamente dois segmentos
`R + Sp3`, quatro lemas preposicionais e quatro pares de lema/código de sufixo. Os alomorfes `1930a` e `4993c`
continuam aceitos apenas no domínio nominal C3. Nenhum prefixo é admitido em C4.

`portuguese.PrepositionalPronoun` aplica as duas matrizes exatas: lema/tradução do hospedeiro (`3807a/413` com `para`,
`5973/854` com `com`) e valor do sufixo por referente. Retorna o sufixo intacto quando qualquer guarda falha, sem
contração, preenchimento de lacuna ou remoção textual de prefixo. A preposição nunca é reescrita.

Na composição, C3, C4, primeira pessoa C5/C6, fusão C7 e oblíquos C8 consultam a mesma visão de glosas anterior às realizações.
As diferenças ficam em uma lista privada, validada antes de qualquer atribuição e aplicada após todos os cálculos.
Os domínios são disjuntos por hospedeiro, lema e pessoa do sufixo, com teste de todos os índices escritos,
inclusive hospedeiros C7. O [design do ciclo 4](designs/cycle_4.md) prevê nove mudanças em oito
versículos sobre a baseline C3; a validação do corpus cabe à fase coordenada posterior.

## Primeira pessoa singular após 413 e 3807a

`hebrew.FirstPersonPrepositionalSuffixes` reconhece exclusivamente palavras de dois segmentos: `H/413/R` ou
`H/3807a/R`, seguido de `H/2967a/Sp1cs`, usando os helpers privados de palavra inteira sem alterá-los. Retorna índices, sem ampliar
`Referent` ou o reconhecedor C4. Não exige verbo de fala nem resolve função discursiva.

`portuguese.FirstPersonPrepositionalPronoun` realiza `meu → mim` somente quando a preposição efetiva é exatamente
`para`; `mim` já preenchido permanece estável. Todas as demais combinações são literais, incluindo `Mim`, lacunas
e omissões. A composição acrescenta diferenças à mesma lista diferida de C3/C4 antes do único laço de aplicação.

O [ciclo 5](designs/cycle_5.md) autorizou apenas 413. O [ciclo 6](designs/cycle_6.md) revoga exclusivamente a
exclusão lexical de 3807a sob a mesma estrutura e matriz, sem segundo reconhecedor ou mudança da função portuguesa
e da composição. Os registros históricos C5 permanecem como decisões daquele ciclo; seus três resultados 413
continuam estáveis. C4 mantém terceira pessoa, inclusive para ambos os lemas.

C6 prevê 16 alterações em 12 versículos sobre a baseline C5, ainda sujeitas à validação coordenada. A política
formal aceita a forma pessoal local também em existência, pertencimento e nomeação; não detecta função semântica
nem resolve a predicação. Não há contração, fusão, inserção de `ter`, paradigma pronominal geral ou mudança do montador.

## Fusão com primeira pessoa

`hebrew.ComitativeSuffixes` reconhece palavra inteira `5973/5978 + 2967a/Sp1cs`, com R exato e conjunção inicial
`2050b/C` opcional, usando os helpers existentes sem ampliá-los. `portuguese.Comitative` autoriza a forma conjunta
somente para `com/meu`; qualquer outro par provoca abstenção sem escrita em nenhum componente.

A composição agenda conjuntamente preposição `pipeline.Omit` e sufixo `comigo`, preservando prefixo e metadados.
`applyTranslationChanges` valida faixa e unicidade de todos os índices antes de atribuir qualquer tradução;
duplicata, mesmo com texto igual, é erro. `glossTokens` retorna `nil, err` em falha, e `glossBook` verifica esse
erro antes de persistir. O fluxo existente encaminha erros de execução a `cobra.CheckErr`, sem ajuda de uso.
Essa atomicidade é do lote contextual em memória, não uma transação ou rollback do build inteiro.

O [design do ciclo 7](designs/cycle_7.md) prevê dois pares, quatro campos e dois versículos alterados. Ambos os
registros continuam traduzidos para cobertura; `comigo` representa preposição e pessoa conjuntamente, embora
armazenado no sufixo. A pausa da preposição omitida permanece e pontua a palavra inteira pelo montador vigente.
Nomeação, pertencimento e demais riscos C6 continuam pendentes, sem revisão dessa política dentro de C7.

## Primeira pessoa após em/entre

`hebrew.ObliqueSuffixes` reconhece exclusivamente palavras de dois segmentos `H/871a/R` ou `H/996/R` seguidas de
`H/2967a/Sp1cs`, reutilizando os helpers intactos de palavra inteira. Nenhum prefixo ou filtro de regente é admitido.
`portuguese.ObliquePronoun` exige o par exato lema/tradução: 871a com `em`, 996 com `entre`. Só `meu/mim` passam
a `mim`; qualquer outra combinação conserva o sufixo literalmente. O lema explícito impede cruzamentos entre as linhas.

O cálculo C8 acumula somente diferenças do sufixo no lote contextual antes da aplicação única. O contrato vigente
de conflitos, retorno de erro e verificação antes de persistir permanece intacto. C5/C6 continuam somente sob
`para`, C7 mantém a matriz conjunta `com/meu` e 4480/de permanece excluído, inclusive sob traduções em/entre.

O [design do ciclo 8](designs/cycle_8.md) prevê quatro campos em quatro versículos. A validação deve separar o
ganho local de separação em `entre mim` da autorização apenas formal dos três `em mim`, cujas preposições e
verbos ainda podem sugerir relações concorrentes. Não há nova análise de comparação, valor adverso ou regência.

## Seleção construcional de movimento — retomada C9

O pacote `macula` carrega lowfat por catálogo embutido de revisão/path/SHA-256, validando o hash inclusive do
cache existente. A seleção de capítulos usa apenas coocorrência das chaves lexicais dos dados no mesmo versículo;
não decide tradução. Um capítulo necessário sem recurso auditado é erro. Com cache correto, nenhuma rede é usada.

O adaptador XML preserva todos os filhos de elemento, inclusive desconhecidos, e retorna somente evidências
V-ADV/DetNP com três IDs. Todos os w do capítulo são alinhados bijetivamente a WordID, com comparação exata após
TrimSpace dos campos fonte e remoção de zeros iniciais do lema. Não há normalização Unicode ou reparação de ID.
Capítulo, referência, idioma, morfologia e texto divergentes impedem a glosa. Ordem de emissão vem dos tokens.

`hebrew.MotionMatches` valida domínio finito qal, artigo/nome, palavras inteiras e posições contíguas ligadas
pela evidência XML. Os dados fonte selecionam sentido/relação; `portuguese.MotionTables` valida e realiza base,
preposição e artigo a partir das cinco tabelas novas. As guardas dos três componentes são aprovadas em conjunto.

`pipeline.GlossWithBaseSelection` faz o lookup bruto uma vez e permite selecionar bases por ocorrência antes
de conjugar. Gloss e GlossWithConjugator delegam com seleção identidade. O fallback de passivas consulta o mapa
global original: um sentido contextual não modifica o qal de outras ocorrências. Não há parser de português
nem duplicação do lookup na composição.

`translate.prepareMotion` lê/valida dados e recursos necessários antes da nova glosa. O plano seleciona a base
e guarda o artigo calculado; a conjugação usa o mesmo mecanismo e suas formas explícitas. O lote reserva verbo
e artigo mesmo estáveis. As omissões C1 foram movidas para esse mesmo lote final, incluindo índices já omitidos,
para que sobreposições não escapem da validação. Todos os reconhecimentos continuam usando os tokens completos.

Falhas retornam antes de WriteGlossed e do render do livro. A importação de 1-tokens pode já ter ocorrido;
não existe transação global ou rollback do cache e de livros anteriores. Build/serve preservam o fluxo de erro
existente, sem apresentar saída antiga como atualização bem-sucedida. A validação textual e os três pareceres
independentes permanecem posteriores ao commit/build coordenados.

## Testes

Cobrem a leitura do MACULA e de todo o AT, o download, o dicionário, preservação do glossário, classes e troncos, conjugação,
passivos, exceções, transliteração, marcadores gramaticais, suas omissões e pausas, contexto negativo com preservação
de formas preenchidas e isolamento entre ocorrências, e o servidor local.
