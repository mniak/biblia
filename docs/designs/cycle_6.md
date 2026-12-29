# Design — ciclo 6: C6-LAMED

## 1. Decisão e viabilidade

Implementar a [especificação C6-LAMED](../specifications/cycle_6.md), conforme o
[parecer linguístico](../reviews/LINGUISTA_ESPECIFICADOR/cycle_6_2026-12-29_08-13.md).
**Design mínimo viável e liberado para implementação, sem bloqueadores.**

A única extensão de comportamento é autorizar o lema `3807a` no reconhecedor existente de primeira pessoa,
sob todas as guardas atuais. C5/413 continua intacto em resultado. Reutilizar a função portuguesa e o fluxo
de composição, sem segundo reconhecedor, nova tabela, tipo, API ou filtro semântico.

A autorização é formal: `para meu → para mim` também nos contextos de existência, pertencimento e nomeação.
Não representa descoberta de função semântica nem correção integral da oração. As ressalvas linguísticas
acompanham a validação; não devem ser convertidas em exceções por verso ou verbo.

## 2. Alteração de produção

Em `tools/biblia/hebrew/first_person.go`, dentro de `FirstPersonPrepositionalSuffixes`, substituir exclusivamente
a exigência de lema `413` pelo conjunto exato `{413, 3807a}`. A conjunção restante permanece:

- bloco único retornado por `uniqueWordBlocks`;
- palavra com exatamente dois registros e `validHebrewWord` verdadeiro;
- hospedeiro com morfologia exatamente `R`;
- sufixo com lema exatamente `2967a` e código exatamente `Sp1cs`.

A comparação lexical ampliada deve estar agrupada como uma condição antes das demais conjunções, de modo que
nenhum dos dois lemas dispense as guardas. O retorno continua sendo a lista de índices originais dos sufixos,
em ordem, sem duplicação. Não alterar nome ou assinatura da função.

Manter os helpers de palavra e o parser compartilhado literalmente intactos: H explícito, referência de cinco
partes, livro sem espaços, números ASCII positivos convertíveis, chave textual comum e índices numéricos 1/2.
Blocos descontínuos e referências inválidas continuam provocando abstenção; não descartar registros para formar
par. Nenhum prefixo, interposto ou segmento posterior é admitido. Pausas e maqaf continuam neutros para o
reconhecimento e preservados nos registros.

Não aceitar outros lemas, `Rd/To`, nomes, numerais, verbos/infinitivos/particípios, 5204a, plural, Sp1ms/Sp1fs
ou outras pessoas. Não consultar verbo regente, texto de outra palavra, glosa inglesa, relativo, personagem
ou referência bíblica. C5 e C6 são distinguíveis pelo lema fonte no relatório, sem novo campo persistido.

## 3. Política portuguesa e composição: reuso sem alteração

`portuguese.FirstPersonPrepositionalPronoun` permanece intacta:

| Preposição efetiva | Sufixo efetivo | Resultado do sufixo |
|---|---|---|
| `para` | `meu` | `mim` |
| `para` | `mim` | `mim` |
| Demais combinações | Qualquer valor | Valor original |

A nova autorização lexical ocorre na fonte. Não ampliar a matriz para `entre/com/de/em`, nem normalizar
`Para/Meu/Mim`, espaços ou locuções. Não preencher lacunas, desfazer omissões, criar preposição, fundir
segmentos ou acrescentar `mesmo`. O hospedeiro e todas as formas verbais permanecem iguais.

`translate.glossTokens` também permanece intacta. Seu cálculo atual de primeira pessoa passa a receber tanto
413 quanto 3807a da mesma função. C3, C4 e primeira pessoa C5/C6 continuam lendo a mesma glosa anterior às
realizações de sufixo, após C1 e com C2 realizado; um único laço aplica diferenças ao final.

Não executar etapa C6 adicional. Os índices continuam disjuntos por hospedeiro/pessoa entre C3, C4 e primeira
pessoa; 413 e 3807a são dois ramos lexicais da mesma análise, não regras concorrentes. Somente Translation do
sufixo autorizado muda. Pipeline, conjugador, `Referent`, persistência, montador e pontuação não precisam de edição.

## 4. Ajustes de testes autorizados e proteção histórica

Os testes C5 que exigem exclusão irrestrita de 3807a devem refletir a nova autorização somente onde todas as
outras guardas passam. Não removê-los em bloco nem mudar suas expectativas de tradução alternativa, referência
inválida, prefixo, idioma, morfologia ou pessoa. Registros históricos de C5, seu design e sua especificação
permanecem como documentos daquele ciclo; a decisão nova é registrada em C6 e na documentação corrente.

### Reconhecimento de fonte

Em `hebrew/first_person_test.go`:

- Cobrir 413 e 3807a como positivos, sob outros livros e contextos sem verbo anterior. Cada lema deve satisfazer
  independentemente as mesmas condições estruturais.
- Retirar somente 3807a da lista de lemas proibidos, mantendo outros lemas conhecidos e desconhecidos como
  controles. Acrescentar variantes inválidas `3807A`, espaços e prefixo numérico para demonstrar igualdade exata.
- Executar os controles de idioma, R/Rd/To, 2967a/5204a, Sp1cs versus outros códigos e pessoas, palavra inteira,
  referências e blocos descontínuos para **ambos os lemas**, evitando assimetria acidental na condição ampliada.
- Testar C R Sp, R Nc Sp, R V Sp, preposições encadeadas, sufixo não final, índices repetidos/invertidos/com
  lacuna, malformados com chave e barreiras sem chave; nenhum registro é saltado.
- Atualizar o teste de índices disjuntos: 3807a/Sp1cs agora pertence à lista de primeira pessoa, junto com 413;
  incluir outro lema realmente excluído. C3 nominal e C4 terceira pessoa continuam com seus índices próprios.

### Guarda portuguesa

Manter as expectativas existentes sem alteração. Complementar a matriz, caso ainda ausente, com preposições
`de/em` e demais abstenções da especificação; todas continuam retornando o sufixo original. Verificar vazio,
omissão, locução, texto personalizado, `eu/me/minha/meus/nós/de mim`, `Meu/Mim`, caixa/espaços e forma já composta.
Reaplicação em `para/mim` permanece estável. Não é necessário modificar código português para ampliar a cobertura.

### Composição e regressões

Em `translate/first_person_test.go` ou arquivo de testes C6 restrito:

- A matriz de integração que já compara 413 e 3807a passa a esperar `mim` para ambos somente com `para/meu`.
  Manter entradas ausentes, vazias, omitidas, arbitrárias, `Mim`, locuções e outras preposições intactas para ambos.
- Atualizar a expectativa do vetor misto que tratava 3807a como excluído, preservando as decisões C1/C2/C3/C4
  e os candidatos 413 existentes. Usar baseline sintética explícita; não inserir uma flag de produção para
  desabilitar C6.
- Cobrir 3807a com regentes diversos e sem verbo anterior; não criar detector de fala, posse ou benefício.
- Testar pausa em preposição e em sufixo, início e fim de versículo, palavra seguida por outra palavra, com/sem
  maqaf. O ponto e vírgula, quando aplicável, deve aparecer após a palavra inteira, nunca entre `para` e `mim`;
  a política de ponto final continua vigente.
- Confirmar round-trip TSV, todos os metadados, tokens/glossários de entrada, ordem/cardinalidade, cobertura,
  texto/debug/USFM, repetição e forma já `mim`. Os testes de palavra inválida e interpostos omitidos/vazios
  devem exercitar 3807a também.
- Preservar sete outros preposicionais Sp1cs, nominais de primeira pessoa, verbais/5204a, plural e outras pessoas;
  C4 continua terceira pessoa. Nenhum resultado C1–C5 previamente aprovado deve regredir.

Testes novos ou ampliados usam dados sintéticos, sem `gen/`, downloads ou versículos completos copiados.
O alvo dos ajustes é a única exclusão lexical revogada; não enfraquecer critérios para atingir contagens.

## 5. Manifesto incremental: 16 campos em 12 versículos

Baseline: resultado publicado após C5, base `0133431`, com hashes do parecer BILINGUE C6. Preservar cópia antes
da regeneração e manter a baseline histórica C5. As referências abaixo são apenas dados de aceitação; todas
devem mudar exclusivamente `translation: meu → mim`:

```text
RUT.1.11.9.2
RUT.1.12.11.2
RUT.1.13.15.2
RUT.1.17.9.2
RUT.1.20.5.2
RUT.1.20.8.2
RUT.1.20.13.2
RUT.1.21.9.2
RUT.1.21.16.2
RUT.2.11.7.2
RUT.2.21.11.2
RUT.2.21.20.2
RUT.3.17.6.2
RUT.4.4.19.2
RUT.4.6.7.2
RUT.4.10.8.2
```

Exigir conjunto exato de 16 mudanças nos 2.041 registros: 2.025 registros integralmente iguais e todos os
outros campos dos 16 intactos. Tokens e tabelas linguísticas permanecem iguais; cobertura 1.883/2.041.

O reconhecedor ampliado deve identificar os 16 pares 3807a e os três 413 existentes. Os 413 continuam `mim`
sem nova diferença: `RUT.2.21.7.2`, `RUT.3.5.6.2`, `RUT.3.17.9.2`. Não exigir igualdade dos 16 antigos
controles de exclusão ao mesmo tempo que sua mudança autorizada. Não existe novo controle real já `mim` em
3807a; sua estabilidade é coberta sinteticamente.

Debug: exatamente 12 versículos alterados, `1:11,12,13,17,20,21; 2:11,21; 3:17; 4:4,6,10`, e 73 idênticos.
1:20 contém três mudanças; 1:21 e 2:21, duas cada. Preposições, verbos, nomes, espaços e pontuação permanecem.
Conferir consistência dos formatos compartilhados, distinguindo metadados de versão do site do texto bíblico.

Registrar por ocorrência referência, lema/código de ambos os segmentos, traduções antes/depois e pausa;
não adicionar proveniência ao TSV. Em `RUT.3.17.6.1`, a pausa do hospedeiro deve permanecer e pontuar a palavra
inteira; `disse para mim` de C5 no mesmo versículo continua igual. Em 4:4, conservar Sh omitido e o hospedeiro
`para`, alterando somente seu sufixo.

### Controles de regressão

- Sete Sp1cs preposicionais de outros lemas: dois com, três em, um entre e um de; preservar sem gerar `com mim`.
- Vinte nominais/2967a, três verbais/5204a e o plural `para nós`; não gerar `filha mim` ou `reconhecer mim`.
- C1: 35 omissões, sete 854/R, um 854/To e dois Sd. C2: três ganhos automáticos, quatro explícitos e cinco
  afirmativos. Preservar `não chameis/chamai` em 1:20 e `não que venhas` em 3:17.
- C3: todos os 56 nominais; C4: todos os 30 preposicionais de terceira pessoa; C5: três 413 estáveis.
- 2:18 e 3:11 integralmente iguais, além da genealogia. Nenhuma análise nova de relativas ou pontuação.

## 6. Validação linguística e limites aceitos

Reler os 12 versículos; contagem não substitui avaliação. Separar no relatório:

1. Ganho de forma pessoal local sob a preposição preservada.
2. Leitura concorrente ou risco de interpretação ainda presente.
3. Dívida de construção que este ciclo não resolve.

Aplicar especialmente a existência/posse de 1:11–12, nomeação em 1:20–21 e pertencimento/citação em 2:21.
Não acrescentar `ter`, identificar beneficiário universal, interpretar `que para mim` como recuperação integral
de posse ou declarar regência de chamar corrigida. Em 2:21, os novos `mim` não são automaticamente correferentes
ao `mim` C5 do enquadramento. Esses limites não autorizam exceções no algoritmo.

Se a releitura demonstrar nova troca de participante, polaridade ou vínculo além da dívida explicitamente
aceita, registrar regressão e devolver a decisão ao linguista antes da aprovação final. Não resolver essa
eventual divergência por filtro ad hoc de referência, relativo ou verbo.

## 7. Arquivos e execução futura

Produção prevista: apenas extensão lexical em `hebrew/first_person.go`. Testes: ajustes restritos em
`hebrew/first_person_test.go`, `translate/first_person_test.go` e complementos da matriz portuguesa quando
necessários. Documentação corrente: `tables/README.md` e `docs/implementation.md`, distinguindo C5/413 e
C6/3807a, a nova autorização sobre preenchimento e os limites semânticos. Preservar documentos históricos C5.

Após implementação, aplicar `gofmt` e executar:

```sh
go test ./tools/biblia/hebrew ./tools/biblia/portuguese ./tools/biblia/translate ./tools/biblia/pipeline
go test ./tools/biblia/...
```

Na fase coordenada de validação, regenerar por `go run ./tools/biblia build` e comparar a baseline preservada;
nunca editar `gen/` diretamente. Neste design não houve código, dados, testes, build, commit ou push.
