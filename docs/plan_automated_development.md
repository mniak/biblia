crie uma nova branch que vai ser um experimento de desenvolvimento agentico

Todas as criticas e apontamentos que forem criados pelos agentes revisores devem ser guardados no repositorio usando o seguinte template de caminho: docs/reviews/<REVIEWER>/cycle_<numero>_<yyyy-mm-dd_hh-mm>.md

Voce deve criar alguns documentos que vao descrever papeis de subagentes que vao fazer tarefas distintas atuando como uma equipe de desenvolvimento de um software que vai fazer a traducao da biblia. Estes agentes vao trabalhar para juntos melhorarem a aplicacao para que ela produza um texto biblico melhor.

Agentes que trabalham no projeto:

REVISOR_LEIGO deve ler o texto em portugues e fazer apontamentos do que nao fica claro de entendimento. Ele nao deve considerar o texto original, apenas o ja em portugues. Os apontamentos serao analisados pelo LINGUISTA_ESPECIFICADOR

REVISOR_LETRAS deve ser um especialista em portugues, que vai fazer apontamentos relacionados a concordancia textual, sintaxe, e gramatica. Nao deve considerar o texto hebraico, aramaico ou grego. Deve gerar apontamentos que serao salvos para serem passados ao LINGUISTA_ESPECIFICADOR

REVISOR_BILINGUE deve fazer a leitura na lingua original e no texto traduzido e deve fazer criticas do que esteja destoando do significado do texto original, e suas criticas serao passadas ao LINGUISTA_ESPECIFICADOR

LINGUISTA_AUXILIAR deve montar grafos semanticos do texto original e do texto traduzido e deve prover isto como informacao extra para o LINGUISTA_ESPECIFICADOR atraves de arquivos de texto tambem salvos em docs/GRAPHS/cycle_<numero>_<yyyy-mm-dd_hh-mm>.txt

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

O desenvolvimento deve ser feito em ciclos. primeiro os revisores fazem suas leituras e analises e criticas e apontamentos e passam para o LINGUISTA_ESPECIFICADOR. LINGUISTA_AUXILIAR tambem passa sua analise. Entao deve ser feito um commit.

Entao LINGUISTA_ESPECIFICADOR vai escolher algumas poucas melhorias as serem feitas e atualizar os documentos de design e inclusive criar novos se necessario. Estes documentos devem detalhar sob o ponto de vista linguistico como a aplicacao deve funcionar para resultar em melhorias. ARQUITETO entao vai atualizar seus documentos de especificacao, criando novos se necessario. Seus documentos devem detalhar do ponto de vista de codigo como fazer a aplicacao se comportar da maneira descrita pelas especificacaoes. Apos isto, faça um commit.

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

Entao DESENVOLVEDOR vai fazer a implementacao e em seguida mandar para ARQUITETO e DESENVOLVEDOR_2 revisarem e seus apontamentos devem ser discutidos entre os 3 para chegar em um acordo do que fazer. Quando o codigo estiver pronto, gerar um commit.

### Validação final independente

Em seguida, gerar novamente o texto e submetê-lo aos três revisores, com comparação antes/depois nos trechos
afetados e nos controles. Incluir as demais ocorrências afetadas por entradas compartilhadas de tabelas.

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

Ao final, PUBLICADOR publica e commita o texto em `../biblia_ptbr`; então faça um push do repositório do programa e
inicie o próximo ciclo, fazendo tudo novamente.

-------
Todos os commits devem trazer o numero do ciclo e a que fase do ciclo pertence aquele commit.
