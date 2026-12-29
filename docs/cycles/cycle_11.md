# Ciclo 11 — triagem de revisão lexical verbal em lote

## Pedido e limite

- Início: 29/12/2026, 12:01 (horário local).
- Base: `4724beb`; texto vigente de C9 (`d56cdf4`, validado em `95ce65f`).
- Usuário autorizou a triagem de correções lexicais em lote usando os mecanismos existentes.
- CAP-004 selecionada para triagem, com dependências em CAP-003. CAP-002 permanece aberta após aborto C10.
- Não abrir outro subsistema sintático, série de microciclos ou leitura integral dos três revisores.

## Trabalho focal

Uma auditoria BILINGUE reutiliza diagnósticos e inventários anteriores e separa correções por lema/tronco já
suportadas de casos que exigem seleção contextual. Deve conferir ocorrências diretas, passivas derivadas, formas
portuguesas e controles. A quantidade de ocorrências não substitui ganho de significado.

Antes de editar dados, exigir lote fundamentado em múltiplas entradas com benefícios narrativos claros e efeitos
compartilhados controlados. O escopo não exige resolver toda polissemia bíblica nem toda oração; também não autoriza
esconder regressão conhecida. Se só restarem casos ambíguos ou investigação desproporcional, interromper e preservar
o inventário no backlog. O pedido anterior de aborto por ineficiência continua valendo.

Nenhuma implementação, publicação ou novo ganho textual foi realizado nesta abertura.

## Inventário mecânico inicial

Leitura dos tokens/glosas e glossário existentes: 412 segmentos verbais distribuídos por 122 chaves lema/tronco em
Rute. Não são 412 erros. Inventário compartilhado com BILINGUE para descontar casos adequados e priorizar apenas
entradas com evidência suficiente. O programa e os dados permanecem intactos; a análise não requer novo build.

## Decisão, especificação e implementação previstas

Parecer focal: [BILINGUE 12-01](../reviews/REVISOR_BILINGUE/cycle_11_2026-12-29_12-01.md). A coordenação seleciona
o lote A como uma edição conjunta de seis campos `translated` em `tables/hebrew/glossary.tsv`. O alcance é modesto:
oito segmentos em oito versículos. O custo é proporcional porque lookup por lema/classe/tronco, conjugação e
override de tronco já existem. Não há código, esquema novo, nova tabela verbal ou infraestrutura a projetar.
Esta seção concentra a especificação e o design de dados; reutiliza a arquitetura auditada em C9, sem outro documento.

| Lema/classe/tronco | Antes | Depois | Efeito esperado em Rute |
|---|---|---|---|
| 7604/verb/niphal | vazio | restar | `foi ficada → restou`, 1:3 e 1:5 |
| 3615/verb/qal | falhar | acabar | `falhar → acabar`, 2:23 |
| 3205/verb/pual | vazio | nascer | `foi portado → nasceu`, 4:17 |
| 1058/verb/qal | choramingar | chorar | `choramingaram → choraram`, 1:9 e 1:14 |
| 1431/verb/qal | mudar | crescer | `mudarão → crescerão`, 1:13 |
| 3950/verb/qal | reunir | recolher | `reunir → recolher`, 2:8 |

Benefício esperado: recuperar permanência após mortes, nascimento, término da colheita, crescimento, choro e coleta,
sem alterar participantes ou converter o mesmo equivalente português de outros lemas indiscriminadamente.
O preenchimento explícito de niphal/pual evita a derivação inadequada da base qal; outras entradas permanecem iguais.
Aceitação restrita ao corpus gerado Rute. Os controles externos do parecer limitam a generalização; não são
certificação de todas as ocorrências bíblicas. Nenhuma frase pronta ou condição por referência será usada.

### Verificação conjunta e critério de parada

- Guardar baseline; editar exclusivamente os seis campos e verificar todas as outras células do glossário.
- Executar testes existentes pertinentes e um build normal. Conferir exatamente oito traduções e oito versículos
  alterados, os demais 2.033 segmentos e 77 versículos preservados, metadados e cobertura intactos.
- Conferir consumidores derivados e controles: 3615/piel, 3950/piel, 3205/qal/hiphil, outros lemas que usam portar,
  demais passivas e os resultados C1–C9. As tabelas verbais não mudam.
- Os três revisores finais recebem o mesmo lote focal em paralelo, sem preparação: LEIGO e LETRAS somente português,
  BILINGUE fonte e dados. Não solicitar nova leitura integral ou repetir inventário. A coordenação consolida critérios.
- Perguntas decisivas: o filho nasce em 4:17? A colheita acaba em vez de falhar em 2:23? A permanência em 1:3/5
  fica mais recuperável? Crescimento em 1:13 preserva o caráter da argumentação sem agravar leitura factual?
  As correções de choro/coleta preservam o evento? Não exigir sanar as pendências de concordância/regência fora do lote.
- Regressão ou necessidade de infraestrutura/investigação extensa interrompe este pacote; não acrescentar novos
  mecanismos para salvar oito alterações. Não anunciar capacidade geral de tradução verbal concluída.
