# Transliteração fonética

É a que aparece no texto quando uma palavra ainda não foi traduzida.

## Intenção

Fazer com que um falante de português, lendo naturalmente, pronuncie algo o mais parecido possível com o original,
**sem precisar estudar regras de transliteração**.

Ela **não** pretende ser fiel à gramática nem permitir reconstruir o texto hebraico. Quando a fidelidade à escrita e
o som natural entram em conflito, vale o som.

## Por que não uma transliteração "neutra"

Uma grafia que preserva as letras deixa a pronúncia por conta das regras de cada idioma, e o resultado pode se
afastar muito do original. Em inglês, *Michael* e *Rachel* mantêm um *ch* que representava um som próximo do nosso
*rr*, mas hoje são lidos como "máikol" e "rêitchel".

## Escolhas

A referência de leitura é o português do interior paulista, em que o *r* brando e o aspirado são sons bem distintos.

| Som | Grafia | Exemplo |
|---|---|---|
| ה | h | *haárets*, *ahavá* |
| aspirado, como em *rato* (ח, כ sem daguesh), no início ou no meio | h | *héssed*, *mahlon* |
| o mesmo, quando é o último som da palavra | rr | *mêlerr* |
| *r* brando, como em *arara* (ר), onde o português já o lê assim | r | *berechít* |
| *r* brando no início ou depois de *n*, *l*, *s*, *z*, *ch*, *h* | ṙ | *ṙut*, *yisṙaêl* |
| י com som de consoante ou semivogal | y | *yehudá*, *máyim* |
| ש com som de *x* | ch | *chefot* |
| ה ou aspirado depois de *n* ou *l*, para não formar *nh* e *lh* | -h | *min-hág* |
| *s* entre vogais | ss | *yossêf* |
| *g* antes de *e* ou *i* | gu | |
| E tônico, sempre fechado | ê | *bêt* |
| O tônico, só quando o português leria a tônica em outra sílaba | ô | *amô*, mas *chefot* |
| outras vogais tônicas | acento agudo | *elohím* |
| sheva sonoro | e | *berechít* |
| sheva mudo | não se escreve | *mahlon* |

As consoantes seguem o som do hebraico moderno (ו como *v*, ת como *t*), e o sheva segue a gramática tradicional
(*chofetím*, e não *choftím*).

O ponto do **ṙ** é o único sinal que não existe em português. Quem o ignorar ainda lê um *r*, apenas mais forte.

## Limites

O objetivo é chegar o mais perto que o português permite, não reproduzir cada som. Por exemplo, o *-im* final sai
anasalado, e isso é aceito: criar um sinal para evitar só tornaria a leitura menos natural.

A tônica vem dos acentos do texto massorético. Palavras sem acento, ligadas à seguinte por hífen no hebraico, podem
sair sem marca ou com a tônica secundária.

Quando só parte de uma palavra está traduzida, o resto aparece separado e pode soar incompleto: um sufixo sem vogal
própria, como o ךְ de לָךְ, sai como um *rr* solto.

## Outras transliterações

Têm outro propósito e ficam em `tools/biblia/hebrew`:

| Nome | Uso | Exemplo |
|---|---|---|
| `simple` | coluna `simple` de `tables/booknames.tsv` | *bereshit* |
| `academic` | coluna `academic` do glossário; escrita rigorosa, no estilo da SBL (Society of Biblical Literature) | *bərēʾšîṯ* |
