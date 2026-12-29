crie uma nova branch que vai ser um experimento de desenvolvimento agentico

Todas as criticas e apontamentos que forem criados pelos agentes revisores devem ser guardados no repositorio usando o seguinte template de caminho: docs/reviews/<REVIEWER>/cycle_<numero>_<yyyy-mm-dd_hh-mm>.md

Voce deve criar alguns documentos que vao descrever papeis de subagentes que vao fazer tarefas distintas atuando como uma equipe de desenvolvimento de um software que vai fazer a traducao da biblia. Estes agentes vao trabalhar para juntos melhorarem a aplicacao para que ela produza um texto biblico melhor.

Agentes que trabalham no projeto:

REVISOR_LEIGO deve ler o texto em portugues e fazer apontamentos do que nao fica claro de entendimento. Ele nao deve considerar o texto original, apenas o ja em portugues. Os apontamentos serao analisados pelo LINGUISTA_ESPECIFICADOR

REVISOR_LETRAS deve ser um especialista em portugues, que vai fazer apontamentos relacionados a concordancia textual, sintaxe, e gramatica. Nao deve considerar o texto hebraico, aramaico ou grego. Deve gerar apontamentos que serao salvos para serem passados ao LINGUISTA_ESPECIFICADOR

REVISOR_BILINGUE deve fazer a leitura na lingua original e no texto traduzido e deve fazer criticas do que esteja destoando do significado do texto original, e suas criticas serao passadas ao LINGUISTA_ESPECIFICADOR

LINGUISTA_AUXILIAR deve construir ou atualizar grafos do original e da tradução quando uma dúvida estrutural da capacidade selecionada exigir essa análise. Reutiliza grafos válidos e registra apenas a investigação necessária em docs/GRAPHS/cycle_<numero>_<yyyy-mm-dd_hh-mm>.txt; não produz uma nova amostra por obrigação a cada ciclo.

LINGUISTA_ESPECIFICADOR eh tambem um especialista em linguistica vai considerar todos os apontamentos e criticas gerados pelos outros agentes e formular especificacoes de como a aplicacao deve se comportar. Caso seja necessario, vai dizer que a aplicacao precisa ter tabelas que auxiliarao na traduçao. Nao devem haver tabelas que contenham versos completos ou outro tipo de 'trapaça' que faça com que o codigo deixe de fazer uma traducao e passe a copiar textos de bancos de dados. LINGUISTA_ESPECIFICADOR deve tentar separar o que eh regra geral da aplicacao e o que eh regra de portugues. A intencao eh que seja possivel mais tarde implementar outras linguas, e portanto o que for regra que independe do portugues deve tentar ser feita separadamente. Caso ARQUITETO diga que algo eh inexequivel, devem ambos discutir algum meio termo ou LINGUISTA_ESPECIFICADOR deve escolher outros pontos para melhorar. Podendo continuar com pontos exequiveis no plano.

As tabelas linguísticas podem ser criadas, preenchidas e corrigidas pela equipe, incluindo glossário, formas verbais,
sentidos lexicais e regras de construção reutilizáveis. Preenchimentos existentes não têm proteção absoluta: são
decisões revisáveis mediante justificativa linguística e avaliação das ocorrências afetadas.

Correções lexicais e verbais devem ser fundamentadas e revisadas pelo REVISOR_BILINGUE. Para palavras polissêmicas,
avaliar os diferentes contextos antes de trocar um equivalente global; quando necessário, representar sentidos e
condições de seleção reutilizáveis. Não presumir que uma mesma tradução sirva para todas as ocorrências.

A restrição é contra tabelas de versos ou frases traduzidas prontas que façam o programa copiar o resultado em vez
de traduzir, inclusive fragmentos selecionados por referência ou correspondência com a frase original. Os dados
devem auxiliar a análise e a composição do texto a partir da fonte, sem funcionar como banco de passagens prontas.

ARQUITETO vai produzir documentos de design indicando como implementar as especificacoes do LINGUISTA_ESPECIFICADOR e transformar em documentos de design que vao orientar como deve ser implementada a especificacao. Ele tambem vai revisar mudanças feitas pelo DESENVOLVEDOR para ver se a implementacao adere aos documentos de design. ARQUITETO pode acabar vendo que algumas coisas que o LINGUISTA_ESPECIFICADOR sao inexequiveise justificar por que.

DESENVOLVEDOR deve trabalhar para fazer a implementacao do codigo refletir os documentos de design conforme forem produzidos.

DESENVOLVEDOR_2 vai trabalhar revisando as mudanças que DESENVOLVEDOR propuser, principalmente focando em qualidade do codigo e aderindo as seguintes regras:
- Nao fazer hard code de versos
- Evitar hard coding de palavras, exceto se forem alguns casos em que uma ou outra palavra sao usadas para implementar alguma regra bem pontual como por exemplo a regra de voz passiva
- Portugues nao deve estar misturado com o codigo geral da aplicacao. Regras de portugues devem estar contidas um mesmo pacote (com possiveis subpacotes).
- O codigo nao pode conter bugs logicos
- Deve haver testes unitarios
- Linguagem apenas Go
- Estilo de codigo elegante.

PUBLICADOR deve criar e manter o repositório irmão `../biblia_ptbr`, com o git hook `time-shift` configurado com
offset de `-12h`. Ao final de cada ciclo aprovado, deve publicar o texto gerado naquele ciclo e fazer um commit no
repositório de publicação, identificando ciclo e fase. O papel e suas verificações estão em `docs/agents/publisher.md`.
----------

## Memória de trabalho e diagnóstico inicial

O [backlog consolidado](backlog.md) é a fonte do estado operacional: problemas, capacidades, evidências, decisões,
pendências e condições de retomada. Pareceres e grafos são evidências históricas vinculadas a esse registro, não uma
fila que precise ser relida integralmente para descobrir o que fazer. A coordenação mantém o backlog; o especificador
confirma as decisões linguísticas e os revisores fundamentam as baixas. Identificadores permanecem estáveis entre ciclos.

O diagnóstico amplo é feito ao iniciar um corpus ainda não revisado. Para o corpus atual, aproveitar as revisões
existentes: consolidar, não repetir a leitura do zero. Problemas não selecionados continuam abertos com sua evidência;
não somem nem exigem novo parecer para continuar na fila. Um recorte validado não encerra uma capacidade inteira.

Novos diagnósticos amplos só são acionados por expansão de corpus, marco de desenvolvimento, mudança transversal
ou sinais de regressão que justifiquem esse alcance. Registrar o motivo, a cobertura e o que a leitura acrescentará.
Não usar a passagem de um ciclo para outro como gatilho automático de releitura do livro.

### Validade e reaproveitamento de evidências

Cada entrada do backlog registra a base da evidência (commit, fonte e versão ou hashes no relatório vinculado),
o recorte coberto, as dependências relevantes e a lacuna ainda aberta. Separar observação, hipótese e decisão.
Reutilizar o que continua aplicável; marcar como precisa de revalidação apenas a parte afetada por:

- mudança na fonte, segmentação ou corpus que sustentava a análise;
- alteração em regra, tabela compartilhada, contrato ou recurso de que a conclusão dependia;
- mudança no contexto necessário à interpretação, mesmo que o trecho focal seja idêntico;
- contraexemplo ou evidência nova que contradiga a hipótese anterior.

Registrar qual gatilho ocorreu, quais conclusões perderam validade e qual verificação as recupera. Não invalidar
o relatório inteiro por uma edição sem relação com ele; tampouco assumir segurança contextual só porque a linha
não mudou. Revisão independente pode reutilizar fontes e inventários verificados sem adotar a conclusão alheia
como premissa. Arquivos temporários ausentes não são evidência disponível: reconstituir somente o necessário.

## Ciclo incremental

1. **Selecionar:** coordenação e especificador consultam o backlog e escolhem poucas capacidades por impacto,
   alcance e custo. Registrar IDs, benefício, evidências reaproveitadas e lacunas no documento do ciclo. Não iniciar
   uma rodada geral de todos os revisores para depois decidir o trabalho.
2. **Investigar lacunas:** acionar somente os papéis necessários para perguntas concretas da seleção. Usar o acervo
   existente; acrescentar resultados e novos contraexemplos ao backlog. Se a evidência já basta, passar à especificação.
   Commit da seleção e dos novos achados, sem produzir relatórios repetidos apenas para preencher uma fase.
3. **Especificar e desenhar:** definir regras linguísticas, dados, aceitação e controles para a capacidade selecionada;
   o arquiteto define a implementação necessária, reaproveitando decisões técnicas válidas. Commit dos documentos.
4. **Implementar e revisar:** executar em lote o escopo aprovado; revisar o delta técnico e as dependências afetadas.
   Corrigir os achados e commitar a implementação com as evidências de testes.
5. **Validar incrementalmente:** gerar o pacote de revisão descrito abaixo; os três revisores finais avaliam de forma
   independente suas dimensões, e o especificador consolida. Atualizar o backlog com baixas delimitadas, pendências
   e novas descobertas; commit da validação.
6. **Publicar e continuar:** PUBLICADOR publica o texto aprovado, coordenação registra o commit e faz push do programa.
   O ciclo seguinte começa pelo backlog atualizado, não por uma nova descoberta integral.

Descoberta identifica problemas desconhecidos; investigação fecha lacunas de uma seleção; validação verifica uma
mudança. Não converter automaticamente uma dessas tarefas nas outras. Achados incidentais fora do escopo entram
no backlog sem expandir o ciclo, salvo regressão impeditiva ou dependência indispensável à entrega.

### Acionamento proporcional dos papéis

Não há rodada obrigatória de preparação ou confirmação de leitura para cada papel. Cada delegação deve conter
uma pergunta ou entrega concreta, IDs do backlog, evidências aplicáveis, escopo e condição de conclusão. Um agente
que não tem trabalho independente a executar não precisa ser iniciado apenas para aguardar.

O auxiliar é acionado por dúvida estrutural; levantamento arquitetural preliminar só quando há decisão técnica
em aberto. O desenvolvedor pode receber diretamente a especificação aprovada, e os revisores técnicos recebem
o delta e as verificações realizadas. Não exigir novo parecer apenas para dizer que uma conclusão anterior permanece.
Manter as revisões técnica e narrativa necessárias, sem confundir independência com redescoberta de fatos estáveis.
Comunicar decisões, achados, bloqueios e resultados; não multiplicar encaminhamentos e mensagens de espera sem novidade.

“Algumas poucas melhorias” limita a quantidade de problemas abordados em cada ciclo, para que ele não fique gigante.
Não significa escolher somente alterações mínimas ou de baixo impacto. A equipe deve selecionar poucos problemas
relevantes e incluir as mudanças relacionadas necessárias para obter um ganho coerente e verificável no texto.
Não é necessário resolver todos os problemas de uma passagem ou do livro no mesmo ciclo. Também não se deve dividir
artificialmente uma mesma melhoria em microciclos apenas para reduzir o número de regras, arquivos ou segmentos alterados.

### Seleção e resultado esperado

Priorizar problemas que dificultem a compreensão ou alterem o significado. Considerar gravidade, recorrência e
benefício esperado ao leitor. A facilidade de implementação serve para avaliar viabilidade, não como principal
critério de escolha. Não escolher apenas o que é simples reconhecer nos dados atuais.

Cada melhoria selecionada deve registrar:

- a dificuldade concreta que o leitor enfrenta e o resultado que deve passar a compreender;
- trechos representativos antes da mudança e exemplos do efeito esperado, usados para avaliação, nunca como
  traduções prontas consultadas pelo programa;
- as mudanças relacionadas necessárias em código e dados, com escopo delimitado;
- as pendências que permanecerão fora do ciclo e os controles contra regressões;
- perguntas ou critérios verificáveis pelos revisores, como quem age, sobre o quê, para quem e com qual relação.

Não é necessário resolver a passagem inteira. O ganho escolhido deve ser coerente e perceptível nos contextos
afetados. Quantidade de substituições, cobertura lexical e testes aprovados são controles técnicos, não medidas
suficientes de qualidade da tradução.

### Escala e produtividade da automação

O objetivo do programa é acelerar a tradução em escala. A unidade de trabalho é uma **capacidade linguística com
alcance amplo**, não uma expressão. Exemplos de capacidades a delimitar e priorizar:

- realizar pronomes pessoais e possessivos conforme sua função;
- fazer concordância de grupos nominais;
- corrigir uma classe de realizações verbais;
- revisar um conjunto relevante de escolhas lexicais e seus efeitos compartilhados.

“Poucas melhorias” significa poucas dessas capacidades por ciclo, não poucos lemas ou ocorrências. Cada capacidade
deve cobrir famílias recorrentes de problemas, com alcance substancial no texto. Uma correção restrita a um ou dois
versículos não justifica um ciclo inteiro; esses casos podem ser testes ou exemplos de uma solução ampla. Agrupar
correções relacionadas, em vez de repetir o ciclo para cada lema, combinação lexical ou pequena lista de ocorrências.

Antes do design, fazer uma triagem curta dos candidatos e registrar:

- quantas ocorrências, versículos e construções distintas podem ser beneficiados no corpus efetivamente gerado;
- em quais contextos a capacidade funcionará e que decisões de tradução deixará de exigir individualmente;
- quais classes de casos a solução cobre e quais exigem abstenção, com exemplos representativos e contraexemplos;
- o ganho esperado de compreensão ou fidelidade e o esforço de código, dados, auditoria e revisão;
- por que automatizar esse conjunto compensa em relação a corrigir manualmente as poucas ocorrências conhecidas.

O especificador e o arquiteto devem rejeitar ou reagrupar candidatos de alcance ínfimo antes de investir em design
detalhado. Frequência bruta de um lema, crescimento de infraestrutura e possibilidade abstrata de uso futuro não
contam como alcance entregue. Uma regra restrita a uma combinação rara, mesmo sem referências de versículo no código,
pode ser pontual demais. Não ampliar regras sem fundamento nem alterar texto desnecessariamente para aumentar números.

Preferir regras aplicáveis a classes de construções e revisão em lote de dados linguísticos compartilhados, com
tratamento dos casos regulares e limites explícitos para os ambíguos. Não exigir resolver todos os sentidos de uma
palavra ou toda a sintaxe da língua para avançar, nem usar um caso difícil como motivo para reduzir o pacote inteiro
a duas ocorrências. A seleção deve combinar alcance efetivo, qualidade e custo, não apenas segurança local.

Entregar a capacidade **junto com os dados necessários para usá-la em escala**. Uma infraestrutura com uma única
entrada que só corrige os exemplos iniciais não satisfaz essa entrega. O escopo deve incluir regras, dados e
integração suficientes para o conjunto inventariado, com testes que demonstrem aplicação além dos exemplos de partida.
Se uma grande investigação produzir pouquíssimo avanço, registrar a conclusão e selecionar outra prioridade antes
de investir no ciclo inteiro. Não reduzir silenciosamente a meta até que reste apenas um caso fácil de demonstrar.

Manter a coordenação proporcional à entrega: reutilizar inventários e evidências válidos, paralelizar análises
independentes e produzir documentos concisos. Não repetir leitura integral, auditorias ou rodadas de preparação sem
mudança ou dúvida que as justifique. Os três pareceres finais continuam independentes, mas podem avaliar uma amostra
representativa das classes afetadas e dos casos de risco, apoiados por comparação automática de todas as ocorrências.
Registrar a cobertura dessa amostra; não alegar revisão humana de casos apenas verificados automaticamente.
Os agentes devem revisar o conjunto abrangente em lote, incluindo efeitos compartilhados e contraexemplos, sem
repetir todo o processo para cada pequeno ajuste pertencente à mesma capacidade.

Ao final, comparar alcance previsto e obtido e registrar se o ganho justificou o esforço. Um resultado correto mas
pontual demais não deve ser apresentado como sucesso de produtividade. Infraestrutura preparatória só justifica
ciclo próprio quando houver gargalo recorrente demonstrado e aplicações concretas inventariadas que a amortizem;
não usar essa categoria para justificar retrospectivamente uma entrega textual ínfima.

O critério central de produtividade é: **quanto trabalho de tradução futura o programa passou a fazer sozinho?**
Responder com operações e classes efetivamente cobertas pelos dados entregues, alcance demonstrado, intervenções
manuais ainda necessárias e custo da entrega. Não confundir potencial teórico da arquitetura com automação disponível.

**Lição do ciclo 9:** a equipe construiu e revisou infraestrutura considerável para uma expressão restrita a dois
versículos. Houve correção local validada, mas o retorno de automação foi insuficiente. A seleção deveria ter sido
rejeitada ou ampliada de forma fundamentada antes da execução. Essa avaliação de produtividade não apaga as
verificações históricas; muda o critério de seleção e de sucesso dos próximos ciclos.

### Informação linguística e infraestrutura

Quando os dados atuais forem insuficientes, a equipe pode propor e implementar o suporte linguístico mínimo
necessário ao objetivo escolhido: por exemplo, constituintes, relações sintáticas ou distinções de sentido.
Auditar a fonte, o significado dos campos, a cobertura, o alinhamento e as limitações antes de incorporá-los;
distinguir dados fornecidos pela fonte de inferências do programa. Definir testes de integridade, contraexemplos
e comportamento quando a evidência faltar. Não inventar dependências nem substituir informação ausente por listas
de versículos ou heurísticas sem fundamento.

Trabalho preparatório de infraestrutura deve ter entrega e verificação próprias, com o benefício esperado
explicitado. Pode ser concluído como preparação, mas não deve ser anunciado como melhora textual antes de
demonstrá-la no resultado gerado.

### Candidatos bloqueados

Se um candidato for inviável ou exigir investigação extensa, registrar o motivo, a evidência e as condições de
retomada. O especificador e o arquiteto devem negociar um recorte viável ou selecionar outra prioridade, submetida
à análise e especificação necessárias. Um candidato bloqueado não paralisa automaticamente o ciclo ou a equipe.

O loop só deve parar quando um impedimento afetar a execução como um todo ou depender de uma decisão indispensável
do usuário. A coordenação deve explicar o bloqueio e a decisão necessária. Não implementar atalhos sem evidência
nem publicar uma melhoria inexistente para encerrar um ciclo.

### Implementação e revisão técnica

DESENVOLVEDOR implementa a capacidade e prepara o delta de código/dados, dependências afetadas e resultados de testes
para ARQUITETO e DESENVOLVEDOR_2. Os três discutem divergências concretas. Revalidar correções e seus efeitos, sem
reiniciar a revisão de partes inalteradas e independentes. Quando o código estiver pronto, gerar um commit.

### Pacote de revisão

Coordenação e desenvolvedor organizam uma seção do registro de validação com links para artefatos reproduzíveis,
sem criar outro sistema paralelo de relatórios. O pacote contém:

- IDs do backlog, objetivo, critérios de aceitação e base exata antes/depois;
- diferenças de código/dados e inventário de ocorrências direta ou indiretamente afetadas, incluindo consumidores
  de tabelas compartilhadas, derivações e mudanças de contexto;
- comparação automática integral do corpus gerado, diferenças inesperadas e resultados dos testes pertinentes;
- trechos antes/depois com contexto suficiente, amostra por classe afetada, controles, casos de risco e motivo da seleção;
- evidências reaproveitadas, itens que exigem revalidação, limitações de cobertura e perguntas ainda abertas.

LEIGO e LETRAS recebem a parte portuguesa, perguntas e contextos; não recebem originais ou conclusões bilíngues
que contaminem a leitura. BILINGUE recebe também fonte, alinhamento e consumidores. Os três avaliam independentemente
antes da síntese, sem consultar os pareceres finais dos colegas como resposta esperada.

### Validação final independente

Gerar novamente o texto e submeter o pacote aos três revisores. Revisar os trechos alterados, as dependências e o
contexto afetado, com amostra representativa e casos de risco. Não reler automaticamente todos os trechos já
validados. Cada parecer informa o que foi examinado diretamente, o que foi reutilizado e o que ficou sem cobertura
humana; a comparação automática integral não é apresentada como revisão linguística integral.

- REVISOR_LEIGO verifica, apenas pelo português, se passou a compreender o resultado pretendido e quais leituras
  concorrentes surgiram ou permaneceram.
- REVISOR_LETRAS verifica gramática, regência, sintaxe e clareza das construções completas afetadas.
- REVISOR_BILINGUE verifica fidelidade, participantes, relações e possíveis perdas ou acréscimos em relação à fonte.

Os revisores registram conclusões independentes, antes da síntese do LINGUISTA_ESPECIFICADOR. O especificador
consolida os pareceres e verifica os critérios definidos. Divergências e regressões devem ser resolvidas com
ARQUITETO e DESENVOLVEDOR; mudanças de solução ou escopo exigem atualizar os documentos e repetir as verificações
afetadas.

Uma alteração não deve ser aprovada somente por regularizar a gramática ou soar mais fluente. Exigir ganho
demonstrável de compreensão ou fidelidade no problema escolhido e verificar se a mudança torna alguma leitura
incorreta mais provável. Se isso ocorrer, corrigir ou revisar o recorte antes da publicação; uma ressalva não
substitui a solução de uma regressão introduzida. Pendências fora do escopo podem permanecer, mas não devem ser
apresentadas como resolvidas. A aprovação final deve apontar as evidências dos três revisores, não apenas o
cumprimento da regra proposta pelo especificador.

### Publicação e continuidade

Ao final, atualizar o backlog, vinculando evidências de aceitação aos recortes resolvidos e preservando as pendências
não selecionadas. PUBLICADOR publica e commita o texto em `../biblia_ptbr`; então faça um push do repositório do programa
e inicie o próximo ciclo a partir desse estado acumulado. Se restar dúvida, registrar a investigação exata necessária;
não solicitar novamente todo o diagnóstico anterior.

-------
Todos os commits devem trazer o numero do ciclo e a que fase do ciclo pertence aquele commit.
