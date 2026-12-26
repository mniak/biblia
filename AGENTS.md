# Preferências do projeto

## Idioma

Português somente no conteúdo escrito para ler:

- READMEs, documentos e arquivos de licença e aviso (`LICENSE.md`, `NOTICE`);
- a tradução: palavras e textos preenchidos em `tables/` e o que é gerado em `gen/output/`.

Todo o resto é em inglês: nomes de pastas e arquivos, colunas e chaves das tabelas, comandos, ajuda e mensagens do
programa, código, identificadores, comentários e mensagens de commit. O programa deve poder servir a traduções em
qualquer língua; o que depender do português fica isolado em `tools/biblia/portuguese`.

## Arquivos editáveis e gerados

- `tables/` é para editar. O programa cria e acrescenta, mas nunca apaga o que foi preenchido.
- `gen/` é gerado. Nunca edite; pode apagar. Nada dele vai para o git.

## Tradução

Há uma única tradução, em português. O agente não preenche o glossário nem as tabelas de verbos, a menos que isso
seja pedido.
