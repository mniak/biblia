# Preferências do projeto

## Idioma

Português somente no conteúdo escrito para ler:

- READMEs, documentos e arquivos de licença e aviso (`LICENSE.md`, `NOTICE`). `LICENSE.md` e `NOTICE` trazem primeiro
  o texto inteiro em inglês, depois um separador e o texto inteiro em português, sem misturar as línguas;
- a tradução: palavras e textos preenchidos em `tables/` e o que é gerado em `gen/output/`.

Todo o resto é em inglês: nomes de pastas e arquivos, colunas e chaves das tabelas, comandos, ajuda e mensagens do
programa, código, identificadores, comentários e mensagens de commit. O programa deve poder servir a traduções em
qualquer língua; o que depender do português fica isolado em `tools/biblia/portuguese`.

## Arquivos editáveis e gerados

- `tables/` é para editar. O programa cria e acrescenta, mas nunca apaga o que foi preenchido.
- `gen/` é gerado. Nunca edite; pode apagar. Nada dele vai para o git.
- O agente nunca altera arquivos em `gen/` diretamente. Para mudar um resultado, altera o código-fonte ou as tabelas
  e gera de novo, para que a mudança se reflita em todas as partes de forma reproduzível.

## Tradução

Há uma única tradução, em português. O agente não preenche o glossário nem as tabelas de verbos, a menos que isso
seja pedido.

Nos ciclos de `docs/plan_automated_development.md`, está autorizado criar, preencher e corrigir glossário, tabelas
verbais e outros dados linguísticos reutilizáveis, conforme as especificações e revisões da equipe. Preenchimentos
existentes são decisões revisáveis, não traduções intocáveis. A preservação automática pelos comandos não impede
correções deliberadas e revisadas nas tabelas.

É proibido usar tabelas de versos ou frases traduzidas prontas, inclusive trechos selecionados por referência ou
por correspondência com a frase original, para substituir a tradução pela cópia. As tabelas devem fornecer dados
lexicais, morfológicos, sintáticos ou regras de construção reutilizáveis; o programa deve compor o texto a partir
da fonte e desses dados. Corrigir uma entrada compartilhada exige avaliar as ocorrências afetadas.

## Linha de comando (cobra)

A ajuda do comando só deve aparecer em erro de uso, como um erro 400 do HTTP: argumento ou flag inválidos. Os demais
erros, que são a maioria, mostram apenas a mensagem.

- Use `Run`, nunca `RunE`, e trate os erros com `cobra.CheckErr`.
- Valide argumentos e flags antes do `Run`, em `Args` ou `PreRunE`: os erros retornados ali mostram a ajuda.
- `cobra.CheckErr` encerra o processo sem executar os `defer`. Quando houver `defer` ou vários passos, ponha a lógica
  em uma função que retorna `error` e chame `cobra.CheckErr` sobre ela no `Run`.
