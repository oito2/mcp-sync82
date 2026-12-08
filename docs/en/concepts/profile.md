🌐 [Português](../../pt-br/concepts/profile.md) | **English** | 🏠 [Index](../index.md)

---

# The profile: your defaults across projects

Project memory holds what is true of one project. Some things are true of you in every project: the language you want answers in, how terse you like them, the tools and conventions you reach for. Saved in one project's memory, they are missing from the next. The profile holds them once, for every project.

---

## How it works

- **One profile per vault.** It lives in the default vault — `sync82 config set-vault`, else `SYNC82_DB_PATH`, else `~/.sync82/knowledge.db` — never in the vault a workspace's `.sync82.json` points to, so a project kept in another vault still sees it. A `path` argument still picks another vault, for custom setups.
- **Loaded with every project.** [`load_project_context`](../reference/tools.md#load_project_context), the [context resource](../reference/resources.md) and `sync82 context` end with a `## Profile (your defaults across projects)` section. It opens with the order in which the agent weighs it: your current instructions first, then the repository's rules files (`AGENTS.md`, `CLAUDE.md` and the like), then the project's memory, then the profile. `include_profile: false` leaves it out.
- **Written by the agent, when you ask.** [`update_profile`](../reference/tools.md#update_profile) replaces the whole profile (Markdown, at most 8 KB) or clears it. The [server instructions](../reference/mcp-prompts.md) tell the agent to use it only for a preference you state as general — "always answer in Portuguese", "I use pnpm, never npm" — and to keep project facts in the project memory.
- **Kept apart from your projects.** It is stored as a reserved project, `_profile`, that no tool accepts as a project name. It never shows in `list_projects`, `check_project_health` with `all_projects`, the resource list or `sync82 export --all`. A [`search_memory`](../reference/tools.md#search_memory) call without `project` searches it too and labels its matches `profile`.

## Example

> "From now on, in every project, answer me in Brazilian Portuguese but write code, comments and commits in English."

The agent reads the current profile from the loaded context, adds the line, and calls `update_profile` with the whole text. The next session, in any project, ends its context with:

```text
## Profile (your defaults across projects)

When these defaults conflict with other guidance, follow, in this order: the user's current instructions, the repository's rules files (AGENTS.md, CLAUDE.md and the like), this project's memory, then this profile.

- Answer in Brazilian Portuguese; write code, comments and commits in English.
```

## What not to put in it

Secrets, credentials and personal data stay out, as in any memory. So do facts about one project: they belong in that project's `memory` or `decisions`, where they don't leak into unrelated work.

---

## Next steps

- [Tools Reference — `update_profile`](../reference/tools.md#update_profile)
- [How sync82 works](./how-sync82-works.md)

---

[🏠 Back to Index](../index.md)
