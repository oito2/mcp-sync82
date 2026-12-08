🌐 [English](../../en/concepts/profile.md) | **Português** | 🏠 [Índice](../index.md)

---

# O perfil: seus padrões em todos os projetos

A memória de um projeto guarda o que vale para aquele projeto. Algumas coisas valem para você em qualquer projeto: o idioma em que quer as respostas, o quanto as prefere curtas, as ferramentas e convenções que você usa. Salvas na memória de um projeto, elas faltam no próximo. O perfil as guarda uma vez, para todos os projetos.

---

## Como funciona

- **Um perfil por vault.** Ele fica no vault padrão — `sync82 config set-vault`, senão `SYNC82_DB_PATH`, senão `~/.sync82/knowledge.db` —, nunca no vault para o qual o `.sync82.json` de um workspace aponta, então um projeto guardado em outro vault também o vê. Um argumento `path` ainda escolhe outro vault, para configurações próprias.
- **Carregado com todo projeto.** O [`load_project_context`](../reference/tools.md#load_project_context), o [resource de contexto](../reference/resources.md) e o `sync82 context` terminam com uma seção `## Profile (your defaults across projects)`. Ela começa com a ordem em que o agente a pondera: primeiro suas instruções atuais, depois os arquivos de regras do repositório (`AGENTS.md`, `CLAUDE.md` e afins), depois a memória do projeto, e por fim o perfil. `include_profile: false` o deixa de fora.
- **Escrito pelo agente, quando você pede.** O [`update_profile`](../reference/tools.md#update_profile) substitui o perfil inteiro (Markdown, até 8 KB) ou o apaga. As [instruções do servidor](../reference/mcp-prompts.md) dizem ao agente para usá-lo só para uma preferência que você declara como geral — "sempre responda em português", "uso pnpm, nunca npm" — e para manter os fatos de um projeto na memória do projeto.
- **Separado dos seus projetos.** Ele é guardado como um projeto reservado, `_profile`, que nenhuma tool aceita como nome de projeto. Ele nunca aparece no `list_projects`, no `check_project_health` com `all_projects`, na lista de resources nem no `sync82 export --all`. Uma chamada do [`search_memory`](../reference/tools.md#search_memory) sem `project` também busca nele e rotula os resultados como `profile`.

## Exemplo

> "De agora em diante, em todo projeto, me responda em português do Brasil, mas escreva código, comentários e commits em inglês."

O agente lê o perfil atual no contexto carregado, acrescenta a linha e chama o `update_profile` com o texto inteiro. Na próxima sessão, em qualquer projeto, o contexto termina com:

```text
## Profile (your defaults across projects)

When these defaults conflict with other guidance, follow, in this order: the user's current instructions, the repository's rules files (AGENTS.md, CLAUDE.md and the like), this project's memory, then this profile.

- Answer in Brazilian Portuguese; write code, comments and commits in English.
```

## O que não colocar nele

Segredos, credenciais e dados pessoais ficam de fora, como em qualquer memória. Fatos de um projeto também: eles pertencem ao `memory` ou ao `decisions` daquele projeto, onde não vazam para trabalhos que nada têm a ver.

---

## Próximos passos

- [Referência das Tools — `update_profile`](../reference/tools.md#update_profile)
- [Como o sync82 funciona](./how-sync82-works.md)

---

[🏠 Voltar ao Índice](../index.md)
