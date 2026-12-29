# Assets

Entradas do projeto, somente leitura. Por enquanto tudo aqui é de terceiros, e cada item mantém a sua própria
licença.

| Pasta | Conteúdo | Licença |
|---|---|---|
| `macula-hebrew/` | Texto hebraico, morfologia, números de Strong e glosas do [MACULA](https://github.com/Clear-Bible/macula-hebrew). A tabela é baixada pelo programa, em versão fixa, e não vai para o git | CC BY 4.0; o programa não lê as colunas derivadas do dicionário da UBS |
| `macula-greek/` | Texto grego de Nestle de 1904, lemas, morfologia e glosas do [MACULA](https://github.com/Clear-Bible/macula-greek). A tabela é baixada pelo programa, em versão fixa, e não vai para o git | CC BY 4.0; o texto de Nestle é domínio público; o programa não lê as colunas derivadas do dicionário da UBS |
| `wordnet/` | [OpenWordnet-PT](https://github.com/own-pt/openWordnet-PT) e WordNet de Princeton, baixados pelo comando `glossary fill` e fora do git | CC BY 4.0 e licença do WordNet |
| `hebrew-lexicon/` | Dicionário de Strong (submódulo de [openscriptures/HebrewLexicon](https://github.com/openscriptures/HebrewLexicon)) | CC BY 4.0; o texto de Strong é domínio público |
| `byzantine-majority-text/` | Novo Testamento grego bizantino de Robinson-Pierpont (submódulo de [byztxt/byzantine-majority-text](https://github.com/byztxt/byzantine-majority-text)) | Domínio público |
| `wlc-uxlc/` | Westminster Leningrad Codex (tanach.us) | Cópia livre, citação apreciada |
| `world-english-bible/` | World English Bible | Domínio público; o nome é marca da eBible.org |
| `fonts/noto-sans-hebrew/` | Noto Sans Hebrew | SIL Open Font License |
| `fonts/sbl-hebrew/` | SBL Hebrew | Somente uso não comercial (veja o `readme.txt`) |

## Árvores MACULA lowfat

C9 consulta árvores da mesma revisão hebraica do TSV: `47db250bd55d0d8577f2a94fba114ef16c35b23c`.
O catálogo de integridade versionado está em `tools/biblia/macula/lowfat_manifest.tsv`; sua primeira entrada
é `WLC/lowfat/08-Rut-003-lowfat.xml`, SHA-256
`587de0cdcfd3f20c95411d37e6b700370be4081922cb1f492af1892433a63833`.
Livro/capítulo nesse catálogo identificam recursos auditados, não selecionam traduções.

O programa obtém somente capítulos necessários ao limite superior lexical definido pelos dados de construção,
na URL oficial fixada, e guarda o cache em `macula-hebrew/lowfat/<revisão>/`. Arquivos existentes também têm o
hash verificado em toda leitura; cache correto permite execução offline. Cache divergente provoca erro, sem
sobrescrita ou fallback. Recurso necessário não catalogado exige auditoria e atualização explícita do catálogo.

São lidos apenas estrutura, papéis e atributos de alinhamento das folhas. Não se usam domínios/sentidos UBS,
frames, subjref ou participantref. Todos os IDs do capítulo devem corresponder bijetivamente aos WordIDs do TSV,
com texto, idioma, lema, morfologia e referência compatíveis pelas transformações estritas do importador.
URL, revisão, path e hash são registrados no progresso. O loader, não uma edição manual de assets, produz o cache.
