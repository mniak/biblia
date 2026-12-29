crie uma nova branch que vai ser um experimento de desenvolvimento agentico

Todas as criticas e apontamentos que forem criados pelos agentes revisores devem ser guardados no repositorio usando o seguinte template de caminho: docs/reviews/<REVIEWER>/cycle_<numero>_<yyyy-mm-dd_hh-mm>.md

Voce deve criar alguns documentos que vao descrever papeis de subagentes que vao fazer tarefas distintas atuando como uma equipe de desenvolvimento de um software que vai fazer a traducao da biblia. Estes agentes vao trabalhar para juntos melhorarem a aplicacao para que ela produza um texto biblico melhor.

Agentes que trabalham no projeto:

REVISOR_LEIGO deve ler o texto em portugues e fazer apontamentos do que nao fica claro de entendimento. Ele nao deve considerar o texto original, apenas o ja em portugues. Os apontamentos serao analisados pelo LINGUISTA_ESPECIFICADOR

REVISOR_LETRAS deve ser um especialista em portugues, que vai fazer apontamentos relacionados a concordancia textual, sintaxe, e gramatica. Nao deve considerar o texto hebraico, aramaico ou grego. Deve gerar apontamentos que serao salvos para serem passados ao LINGUISTA_ESPECIFICADOR

REVISOR_BILINGUE deve fazer a leitura na lingua original e no texto traduzido e deve fazer criticas do que esteja destoando do significado do texto original, e suas criticas serao passadas ao LINGUISTA_ESPECIFICADOR

LINGUISTA_AUXILIAR deve montar grafos semanticos do texto original e do texto traduzido e deve prover isto como informacao extra para o LINGUISTA_ESPECIFICADOR atraves de arquivos de texto tambem salvos em docs/GRAPHS/cycle_<numero>_<yyyy-mm-dd_hh-mm>.txt

LINGUISTA_ESPECIFICADOR eh tambem um especialista em linguistica vai considerar todos os apontamentos e criticas gerados pelos outros agentes e formular especificacoes de como a aplicacao deve se comportar. Caso seja necessario, vai dizer que a aplicacao precisa ter tabelas que auxiliarao na traduçao. Nao devem haver tabelas que contenham versos completos ou outro tipo de 'trapaça' que faça com que o codigo deixe de fazer uma traducao e passe a copiar textos de bancos de dados. LINGUISTA_ESPECIFICADOR deve tentar separar o que eh regra geral da aplicacao e o que eh regra de portugues. A intencao eh que seja possivel mais tarde implementar outras linguas, e portanto o que for regra que independe do portugues deve tentar ser feita separadamente. Caso ARQUITETO diga que algo eh inexequivel, devem ambos discutir algum meio termo ou LINGUISTA_ESPECIFICADOR deve escolher outros pontos para melhorar. Podendo continuar com pontos exequiveis no plano.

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

Entao DESENVOLVEDOR vai fazer a implementacao e em seguida mandar para ARQUITETO e DESENVOLVEDOR_2 revisarem e seus apontamentos devem ser discutidos entre os 3 para chegar em um acordo do que fazer. Quando o codigo estiver pronto, gerar um commit.

Em seguida o texto traduzido deve ser gerado novamente e LINGUISTA_ESPECIFICADOR deve analisar se o texto trouxe as melhorias propostas. Caso nao, deve conversar com ARQUITETO e DESENVOLVEDOR para melhorarem.

Ao final, PUBLICADOR publica e commita o texto em `../biblia_ptbr`; então faça um push do repositório do programa e
inicie o próximo ciclo, fazendo tudo novamente.

-------
Todos os commits devem trazer o numero do ciclo e a que fase do ciclo pertence aquele commit.
