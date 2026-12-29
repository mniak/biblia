# Validação — ciclo 6

## Estado

Implementação `a250f04` aprovada pelos revisores, regenerada e validada tecnicamente. Avaliação linguística aprovada
estritamente como realização pessoal local, após leitura dos contextos de existência, nomeação e pertencimento.

## Resultados técnicos

- Build aprovado, cobertura 1.883/2.041 (92,3%).
- Comparador em Go extraiu o manifesto da especificação e confirmou exatamente 16 traduções `meu → mim`.
- Os outros 2.025 segmentos e todos os metadados preservados.
- Somente os 12 versículos previstos mudaram; outros 73 idênticos em texto e debug.
- Texto simples, debug, USFM e todos os 85 versículos HTML correspondem à montagem compartilhada.
- Tokens iguais byte a byte; fonte e dados `.tsv`/`.yaml` com hashes preservados.
- Os três resultados C5/413 permanecem e os controles C1–C4 integram o conjunto inalterado.

Versículos alterados: 1:11,12,13,17,20,21; 2:11,21; 3:17; 4:4,6,10. As 16 referências do manifesto foram conferidas
individualmente. Exemplos locais: `deu para mim` em 3:17 e `conta para mim` em 4:4, sem reintroduzir o Sh omitido.
Em 2:21, os dois novos `que para mim` permanecem sem predicação de pertencimento; em 1:20–21, a regência de nomeação
continua problemática. A contagem técnica não substitui a avaliação desses limites pelo linguista.

## Hashes após geração

| Arquivo | SHA-256 |
|---|---|
| `gen/intermediate/1-tokens/RUT.tsv` | `984f300334f5878b189d52cf67bbefd32b0df020b6b611e32558d58359b77872` |
| `gen/intermediate/2-glossed/RUT.tsv` | `a164cb65aa003d872d6f65b8bf05b30066955d2193f688da4d4efec3be191d50` |
| `gen/output/debug/RUT.md` | `bdb72be424f7b3738bfc23d412f34f444f0f71079904ea6317d594d52f39bdeb` |

Baseline e comparador preservados no diretório temporário aprovado com prefixo `biblia-cycle-6-`.

## Aceitação linguística restrita

O especificador confirmou independentemente o manifesto, os controles C1–C5 e a pausa de 3:17. Os ganhos mais
claros são `deu para mim` e `conta para mim`. Em 1:11–12, 1:20–21 e 2:21 persistem dificuldades de existência,
nomeação e pertencimento; a leitura de destinação pode ficar mais saliente. Essas orações não foram aprovadas
semanticamente por inteiro. Nenhuma regressão foi demonstrada além dos riscos explicitamente aceitos na
especificação; não foram requeridas correções adicionais neste pacote.
