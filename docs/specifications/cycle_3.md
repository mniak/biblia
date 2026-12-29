# Especificação linguística — ciclo 3

- **Papel:** LINGUISTA_ESPECIFICADOR.
- **Registro:** 2026-12-29_07-35.
- **Estado:** aprovação linguística local após implementação `c8b2b00` e comparação independente com a baseline do ciclo 3. Confirmadas 28 mudanças em 21 versículos, com controles preservados; evidência e limites no [parecer de validação](../reviews/LINGUISTA_ESPECIFICADOR/cycle_3_2026-12-29_07-35.md#validação-linguística-independente-após-c8b2b00).
- **Pacote:** uma regra, **C3-NOM**, para dependência nominal pronominal de terceira pessoa.

## 1. Fundamentação e alcance

Lidos [LEIGO](../reviews/REVISOR_LEIGO/cycle_3_2026-12-29_07-35.md), [LETRAS](../reviews/REVISOR_LETRAS/cycle_3_2026-12-29_07-35.md), [BILINGUE](../reviews/REVISOR_BILINGUE/cycle_3_2026-12-29_07-35.md), [GRAFOS](../GRAPHS/cycle_3_2026-12-29_07-35.txt), [ARQUITETO](../reviews/ARQUITETO/cycle_3_2026-12-29_07-35.md) e as instruções do projeto/papel.

O candidato nominal tem função intrapalavra verificável e dispensa escolher tratamento pessoal, resolver valência verbal ou identificar antecedentes no discurso. Escolho realizar essa dependência como `dele/dela/deles/delas`, preservando o nome. “Posse” não significa necessariamente propriedade: inclui filiação, afinidade, voz, saciedade e associação.

Na baseline anterior à implementação, conferência independente somente de leitura confirmou **56 pares**, com **28 `dele` já adequados**, **26 `ela`** e **dois `eles` com Sp3fp**. Todos atendem ao recorte abaixo; os hospedeiros são palavras portuguesas únicas. A previsão de **28 alterações em 21 versículos** foi confirmada na validação posterior.

## 2. Reconhecimento hebraico: domínio fechado

Todos os requisitos são cumulativos, sobre a sequência original, antes de qualquer omissão C1:

1. Hospedeiro e sufixo são tokens adjacentes no vetor, ambos com idioma exatamente `H`. Não usar fallback de idioma.
2. Hospedeiro: código inteiro de **cinco bytes ASCII**, sensível a maiúsculas, na estrutura `Nc` + gênero **m/f/b** + número **s/p/d** + estado **c**. Aceitar as nove combinações desses gêneros/números estruturalmente, inclusive `Ncbdc` e `Ncbpc`; não restringir aos seis códigos encontrados em Rute. O estado construto é obrigatório. Estado absoluto, determinado, desconhecido, campos extras ou incompletos causam abstenção.
3. Sufixo: código inteiro de **cinco bytes ASCII**, terceira pessoa exclusivamente, e combinação exata de lema/código da tabela abaixo. Gênero comum, dual, primeira/segunda pessoa e combinações divergentes ficam excluídos.

| Código do sufixo | Lemas autorizados, sensíveis a caixa | Traços do referente |
|---|---|---|
| `Sp3ms` | `2050c`, `1930a` | masculino singular |
| `Sp3fs` | `1886d` | feminino singular |
| `Sp3mp` | `3963a` | masculino plural |
| `Sp3fp` | `4993c`, `2004` | feminino plural |

Esses identificadores são alomorfes de sufixos documentados na fonte local e no parecer bilíngue, não lemas dos substantivos nem uma lista de personagens. `2004/Sp3fp` e `3963a/Sp3mp` ocorrem fora do domínio nominal em Rute; sua aplicação nominal será controle sintético, não ganho observado. Lema vazio, desconhecido ou incompatível com o código causa abstenção, ainda que a tradução pareça um pronome.

4. Excluir nomes próprios, gentílicos, adjetivos, numerais, pronomes independentes, preposições, marcadores de objeto e **todos os verbos**, inclusive infinitivos e particípios. Nem aparência portuguesa de nome nem estado construto verbal autorizam recategorização.

### Palavra, prefixos, sequência e pausas

- Referências com exatamente cinco partes `book.chapter.verse.word.segment`; livro não vazio e sem espaços; quatro componentes apenas com dígitos ASCII, positivos, com conversão inteira sem erro. Comparar exatamente as quatro primeiras partes; exigir índice do sufixo igual ao do nome mais um. Sem trim ou reparação de referência.
- **Validar a palavra inteira que contém o par:** bloco contíguo no vetor, referências válidas com a mesma chave, índices consecutivos começando em 1; o sufixo deve ser o último segmento e o nome, o penúltimo. Segmento posterior na mesma palavra, índice duplicado, lacuna, inversão ou bloco de palavra reaparecendo de forma descontínua causa abstenção para essa palavra.
- Prefixos antes do nome são permitidos somente na sequência de códigos **vazia, `C`, `R` ou `C R`**; todos também devem ter idioma `H`. Não consultar sua tradução para formar o vínculo e não reescrevê-los. Outros prefixos, inclusive `Rd` e `Td`, ficam conservadoramente fora deste ciclo. O inventário nominal atual apresenta exatamente essas quatro sequências permitidas.
- Não saltar segmentos interpostos, ainda que estejam omitidos por C1 ou pelo glossário. Não buscar nome em outra palavra nem usar `WordID` como identidade da palavra.
- **Pausas não bloqueiam o vínculo intrapalavra.** Preservar `Pause` em todos os segmentos, inclusive nome, prefixo e sufixo. A montagem vigente reúne a pausa da palavra; não mover, apagar ou duplicar pontuação. Há pausas no hospedeiro em casos reais, por exemplo 1:8, 1:9 e 1:15. Maqaf não é critério de inclusão ou exclusão.

## 3. Guardas portuguesas e nova exceção de precedência

O reconhecimento linguístico e a elegibilidade da realização são separados. O arquivo de glossário não muda, mas a saída de alguns valores preenchidos mudará deliberadamente: esta é uma **nova exceção limitada**, não consequência automática das autorizações C1/C2.

### Hospedeiro

Aplicar a política somente quando a tradução efetiva do nome for **uma palavra formada exclusivamente por letras Unicode e marcas combinantes**, com primeiro caractere sendo letra. Maiúsculas são permitidas e preservadas. Não fazer trim, normalização Unicode, singularização, inferência por terminações ou análise do gênero português.

| Valor do nome | Decisão |
|---|---|
| Palavra única segundo a regra acima, como `filho`, `mãe`, `Deus`, `presença` | Pode habilitar a realização do sufixo; manter o nome literalmente. |
| Vazio, ausente ou `-` | Abster-se; preservar tanto o nome quanto o sufixo. |
| Locução, texto com espaços, hífen, pontuação, dígitos ou outro caractere | Abster-se; preservar ambos. Isso inclui `sogra dela`, `a mãe`, `mãe de família`, `guarda-chuva`, espaços iniciais/finais e texto personalizado extenso. |

Uma tradução arbitrária que satisfaça a guarda de palavra única **é permitida como hospedeiro**, sem validação semântica adicional; a informação de classe vem da fonte. A guarda não é um léxico nem garante adequação de cada escolha editorial. Ela impede incorporar nova dependência a locuções possivelmente já completas. Não detectar posse por busca de `de`, nem remover conteúdo já presente no nome.

### Sufixo

Com fonte e hospedeiro elegíveis, aplicar somente esta matriz de valores **exatos**, antes de capitalização/montagem:

| Código | Entradas autorizadas | Saída |
|---|---|---|
| `Sp3ms` | `ele`, `dele` | `dele` |
| `Sp3fs` | `ela`, `dela` | `dela` |
| `Sp3mp` | `eles`, `deles` | `deles` |
| `Sp3fp` | `elas`, `eles`, `delas` | `delas` |

- Valores já iguais à saída permanecem idênticos: não acrescentar outra camada de `de`.
- **Vazio/ausente, `-` e qualquer outro texto permanecem literalmente iguais**, sem preencher lacunas nem desfazer omissões. Isso inclui `seu`, `sua`, `de ela`, nomes próprios, locuções, valores com caixa/espaços diferentes e formas possessivas incompatíveis com a linha, como `dele` sob Sp3fs. Não corrigir essas escolhas por inferência.
- A autorização `Sp3fp: eles → delas` é explícita: ajusta a relação nominal **e o gênero do referente marcado no sufixo**, não apenas acrescenta `de`. É fundamentada nos dois casos de voz com sufixo feminino plural; não se aplica a pronomes livres, numerais, verbos ou preposições com o mesmo preenchimento.
- A seleção de `dele/dela/deles/delas` depende do sufixo, nunca do gênero/número do nome. Não identificar o antecedente por proximidade, nomear personagem ou resolver conflitos de gênero discursivo. `Mulher dele`, `filho dela`, `voz delas` e `rapariga dele` são compatíveis com nomes de traços diferentes dos referentes dos sufixos.

Somente `Translation` do sufixo autorizado pode mudar. Nome, prefixos, outros sufixos, todas as formas verbais e todos os metadados permanecem. Sem elegibilidade completa, manter o comportamento C1/C2 anterior. A saída contextual é idempotente.

## 4. Localização e generalidade

Autorizar as **quatro formas portuguesas e a matriz estreita de reconhecimento de valores na função de realização em `tools/biblia/portuguese`**, como política gramatical deste incremento. Não criar nem preencher tabelas; não restaurar colunas antigas de pronomes, `Agree`, concordância, contrações ou heurísticas de gênero. A análise de fonte pertence ao hebraico, sem palavras portuguesas; a composição deve manter tokens e traduções alinhados antes da persistência.

Não acrescentar forma ao nome nem criar/remover segmentos. C1 não pode fabricar adjacência por omissão e C2 mantém seu contexto verbal independente. Aplicar a política nominal com base na fonte original e nas realizações anteriores à própria C3, sem cascata sobre texto modificado. O design deve preservar os contratos C1/C2 e tornar verificável essa independência.

## 5. Exemplos, contraexemplos e limites semânticos

| Construção | Resultado/controle exigido |
|---|---|
| 1:3, `dois filho ela` | `dois filho dela`: restaurar filiação; não pluralizar `filho` nem resolver `foi ficada aquele`. |
| 1:7, `nora ela com ela` | `nora dela com ela`: preservar o segundo sufixo, diretamente ligado à preposição. |
| 1:9 e 1:14, `voz eles` | `voz delas`: nome permanece singular; não inferir composição exata do grupo. O `para eles` preposicional de 1:9 continua pendente. |
| 1:14, preposição + nome + sufixo | `para sogra dela`: prefixo não transforma sufixo nominal em complemento pessoal da preposição; regência de beijar continua pendente. |
| 2:18, `sogra ela`, `de fartura ela`, `para ela` | `sogra dela`, `de fartura dela`, `para ela`: duas dependências nominais e uma destinatária; não determinar referentes apenas por serem femininos. |
| 3:2, `rapariga dele` | Preservar integralmente; não derivar feminino/plural do sufixo a partir do nome. |
| 3:6, `comandou ela sogra ela` | Somente `sogra dela`; objeto verbal `ela` permanece. |
| 4:16, `colocou dele em braço ela` | Somente `em braço dela`; objeto verbal `dele` continua pendente. |
| 1:19, `Vqc + Sp3fp` | Preservar os dois `vir eles`: sufixo sujeito de infinitivo não vira `delas`. |
| 1:7 `Ncfpc` versus 3:3 `Vpc` | Noras admitem dependência nominal; terminar não é nome por terminar em `c`. |

Preservar também os numerais de 1:5, 1:19 e 4:11, pronomes livres, particípios e sufixos de primeira/segunda pessoa. Uma ligação nominal não resolve o construto nome–nome (`homem Noomí`), flexão do nome, acepção lexical ou identificação do referente. Em 2:18, `viu sogra dela que colheu` continuará permitindo leituras concorrentes entre objeto e conteúdo proposicional. Isso permanece pendência, não ganho completo nem regressão comprovada.

## 6. Manifesto fechado sobre a baseline C2 publicada

Usar os artefatos atuais identificados por hashes no parecer BILINGUE C3, iguais à validação C2, preservando cópia anterior à implementação. As referências abaixo são **evidência de aceitação**, nunca condições do código.

**26 alterações `ela → dela`:**

```text
RUT.1.3.8.2   RUT.1.5.9.2   RUT.1.5.10.4  RUT.1.6.3.3
RUT.1.7.8.2   RUT.1.8.4.2   RUT.1.8.9.2   RUT.1.9.8.2
RUT.1.14.7.3  RUT.1.15.6.2  RUT.1.15.8.2  RUT.1.22.5.2
RUT.2.1.4.3   RUT.2.3.8.2   RUT.2.10.3.2  RUT.2.18.5.2
RUT.2.18.15.3 RUT.2.19.3.2  RUT.2.19.13.3 RUT.2.20.3.3
RUT.2.22.5.2  RUT.2.23.13.2 RUT.3.1.4.2   RUT.3.6.7.2
RUT.3.16.3.2  RUT.4.16.6.3
```

**Duas alterações `eles → delas`:**

```text
RUT.1.9.12.2  RUT.1.14.2.2
```

Versículos previstos: **1:3,5,6,7,8,9,14,15,22; 2:1,3,10,18,19,20,22,23; 3:1,6,16; 4:16**. São 21, não 28 versículos. Os 28 pares nominais Sp3ms do manifesto BILINGUE são controles integralmente preservados. Os 49 Sp3 não nominais (37 preposicionais, cinco infinitivos, quatro verbos finitos e três numerais) são todos controles de exclusão.

## 7. Aceitação e verificação

### Controles sintéticos para a implementação

- Cobrir todos os nove códigos de nome, seis pares lema/código de sufixo e quatro formas de saída. Demonstrar generalidade com outros livros e substantivos; Sp3mp nominal exige teste específico. Isso valida a política, não atestação de cada combinação no corpus.
- Alterar isoladamente idioma, classe nominal, estado, gênero/número, lema/código do sufixo, índices, fronteiras e ordem. Rejeitar nomes próprios/gentílicos, numerais, particípios/infinitivos, código truncado ou extra, sufixo não final e prefixo não autorizado. Validar palavra inteira e bloco descontínuo, sem busca além do hospedeiro imediato.
- Contrastar prefixo `R + Nc + Sp` com `R + Sp`, prefixo `C R` permitido e segmento omitido interposto proibido. Preservar pausas em prefixo, nome e sufixo; manter a pontuação vigente da palavra/versículo.
- Cobrir matriz de realização: nome vazio/omitido/locução/já contendo posse/palavra arbitrária; sufixo vazio/omitido/arbitrário/já contextualizado/incompatível com o código; caixa, espaços e caracteres fora da guarda. Nenhuma lacuna vira preenchimento e nenhuma omissão é desfeita.
- Nome e sufixo com gêneros/números diferentes: `mulher dele`, `filho dela`, `voz delas`; não alterar o nome, artigo ou numeral. Incluir gênero `b` e dual do nome sem transferi-los ao pronome.
- Preservar todos os campos não autorizados, ordem, número de segmentos, formas verbais, reflexivos e idempotência. Manter as suítes e contratos C1/C2; não ampliar regras anteriores.

### Corpus após implementação e build pelo responsável

Comparar todos os 2.041 registros e exigir **exatamente 28 campos `translation` alterados conforme manifesto**, os **2.013 demais segmentos integralmente iguais** e os demais campos dos 28 afetados intactos. Tokens e dados linguísticos em disco devem permanecer iguais. Cobertura prevista **1.883/2.041**, inalterada.

No debug, exigir **21 versículos alterados e 64 idênticos**; toda mudança deve corresponder a `ela → dela` ou `eles → delas` no sufixo autorizado. Preservar nomes, pontuação e demais palavras; verificar consistência dos formatos compartilhados. Registrar o conjunto exato, não apenas contagens.

Conferir as 35 omissões C1, oito controles 854, dois Sd e preposição independente em 4:4; os três ganhos C2, quatro formas explícitas e cinco jussivos afirmativos; a genealogia e as relações já corretas `com ela`, `para ela` e `rapariga dele`.

A aprovação linguística dependerá de reler os 21 versículos e controles. Verificar que ficou explícita a relação nominal e que complemento preposicional, objeto verbal e sujeito de infinitivo não se converteram em posse. Não declarar concordância, resolução de antecedentes, léxico ou relativas solucionados.

## 8. Adiamentos e encaminhamento

Continuam adiados pronomes preposicionais/verbais, primeira/segunda pessoa, numerais, particípios, infinitivos, locuções nominais, outros lemas/prefixos e concordância geral. As quatro proibições explícitas permanecem protegidas: a recomendação de LETRAS para completá-las não revoga o contrato C2 nem autoriza preencher verbos. Relativas de 2:18 e delimitação de 3:11 permanecem problemas independentes.

Domínio, precedência, fronteiras e localização das formas estão decididos. Cabe ao ARQUITETO definir as funções e integração mínima, sem restaurar `Agree`, alterar persistência ou ampliar o pacote. Eventual inviabilidade concreta deve voltar ao especificador; não flexibilizar guardas silenciosamente.

## 9. Resultado da validação

C3-NOM aprovada localmente após leitura comparativa dos 21 versículos afetados e controles não nominais. Confirmados o manifesto exato, 56 pares elegíveis, 28 `dele` já corretos preservados e 49 Sp3 não nominais intactos. Permanecem idênticos os 2.013 demais segmentos, 64 versículos e todos os campos não autorizados; cobertura 1.883/2.041 inalterada. Não foi identificada regressão atribuível à regra na amostra. Não se solicita correção adicional para este pacote.

A aprovação é da relação nominal realizada: não certifica concordância do nome, antecedente discursivo, escolha lexical ou estrutura das relativas. Os controles sintéticos de domínio e precedência continuam pertencendo à verificação de implementação, não são demonstrados integralmente pelo corpus de Rute.
