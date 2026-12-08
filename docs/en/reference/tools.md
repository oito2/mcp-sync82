🌐 [Português](../../pt-br/reference/tools.md) | **English** | 🏠 [Index](../index.md)

---

# Tools Reference

sync82 exposes 20 tools over MCP. Every tool that operates on a specific project accepts the same context arguments — `project`, `subproject`, `workspace_root`, `search_parent_dirs` — resolved through the same [4-tier context resolution](../architecture/context-resolution.md) model, so they're documented once here instead of repeated in every table below.

**Common context arguments** (all optional, present on every project-scoped tool):

| Argument | Type | Description |
|---|---|---|
| `project` | string | Project name. If omitted, auto-discovered from `workspace_root` or the last used project. |
| `subproject` | string | Subproject name, for a component of an existing project. |
| `workspace_root` | string | Path to your project folder, used to auto-discover the project via `.sync82.json`. |
| `search_parent_dirs` | boolean | If true, also look for `.sync82.json` in parent directories above `workspace_root` (useful in monorepos, where the marker file lives at the repo root). Defaults to `false` — only `workspace_root` itself is checked, since a `.sync82.json` found in an ancestor directory you don't control could otherwise silently redirect where memory is stored. |
| `path` | string | Base path where the memory is stored. If left blank, uses the default vault path. A leading `~`, `HOME` or `$HOME` (e.g. `"~/vaults/work.db"`, `"HOME/custom-vault"`, and on Windows also `"~\\vaults\\work.db"`) is expanded to the user's home directory. |

If none of `project`, `subproject`, `workspace_root` resolve to a project and no last-used project is on record, the tool returns a message asking the calling agent for a project name or `workspace_root` instead of failing.

Project and subproject names — whether passed, read from `.sync82.json` or remembered — must start with a letter or digit, contain only letters, digits, hyphens and underscores, and be at most 128 characters long — the same rule as kind (`filename`) names; any other name is refused with an error result. Names are case-insensitive: project, subproject and kind (`filename`) names are trimmed and lower-cased everywhere, so `Acme` and `acme` are the same project and `Memory` and `memory` the same file, and they are always shown lower-cased (existing vaults are migrated — see [Storage — Names](../architecture/storage.md#names)). Only `create_project`, `init_project_memory`, `import_memory` (except on a dry run) and `update_profile` (except when clearing) create a vault file; every other tool reports a `path` (or `.sync82.json`/`set-vault` path) where no vault exists instead of creating an empty one there.

Every tool rejects arguments it doesn't define — e.g. `keepDays` instead of `keep_days` — with an error result, and its input schema sets `additionalProperties: false`.

The server identifies itself to clients as `sync82` with its version and a 64×64 PNG icon (embedded as a `data:` URI in `serverInfo`), so clients that show server icons can display it.

Whenever a project is auto-discovered rather than passed explicitly, the tool response's text includes a `[project: ..., from ..., vault: ...]` suffix reporting the resolved vault path — so a custom `path` picked up along the way (e.g. from `.sync82.json`) is never silently invisible.

---

## Project management

### `list_projects`

List every project and subproject currently in the vault.

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | no | Vault path override. |
| `format` | string (`text` \| `json`) | no | `text` (default) for readable text; `json` for a JSON document with the same information, returned as the text and as structured content — see [JSON output](#json-output). |

---

### `create_project`

Create a new project (or subproject of an existing project) in the vault. Safe to call again — an existing project is reported, not duplicated.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project` | string | ✅ | Project name (letters, digits, hyphens, underscores — must start with a letter or digit). |
| `subproject` | string | ❌ | Subproject name. When provided, creates it under `project` instead of at the vault root. Same format rule as `project`. |
| `path` | string | ❌ | Vault path override. |

---

### `delete_project`

Permanently delete a project or subproject from the vault. **Requires `confirm: true`** — the calling agent is instructed to ask the user before setting this.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project` | string | ✅ | Project name to delete. |
| `subproject` | string | ❌ | Subproject name. When provided, only that subproject is deleted. |
| `confirm` | boolean | ✅ | Must be `true` to confirm permanent deletion. |
| `subproject_action` | string | conditionally | One of `cancel`, `promote`, `delete_all`. Required only when deleting a top-level project that has subprojects. |
| `expected_subprojects` | integer (≥ 0) | with `delete_all` | The number of subprojects shown to the user. Only accepted with `subproject_action: "delete_all"`. |
| `path` | string | ❌ | Vault path override. |

If a top-level project has subprojects and `subproject_action` isn't given, the tool doesn't delete anything — it returns the list of subprojects and asks which action to take: `cancel` (abort), `promote` (move each subproject to the vault root as its own project), or `delete_all` (delete everything, also passing `expected_subprojects` with the count it gives).

`delete_all` deletes only when the project has exactly `expected_subprojects` subprojects, counted in the same transaction as the deletion, so a subproject the user never saw is never deleted. Without `expected_subprojects`, it answers with the list, as above; with another number, it is an error result that lists the current subprojects, and nothing is deleted. A project without subprojects and no `subproject_action` is deleted only while it still has none.

---

### `rename_project`

Rename a project or subproject in place.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project` | string | ✅ | The project to rename. When `subproject` is also given, renames that subproject instead. |
| `subproject` | string | ❌ | The subproject to rename, if renaming a subproject rather than the top-level project. |
| `new_name` | string | ✅ | The new name (letters, digits, hyphens, underscores — must start with a letter or digit, at most 128 characters). The current name is refused. |
| `path` | string | ❌ | Vault path override. |

Doesn't touch any `.sync82.json` elsewhere on disk that already points at the old name — those keep referring to it until re-initialized (`init_project_memory`) or edited by hand.

---

### `get_vault_config`

Report the current effective vault configuration: active vault path, global config, and (if `workspace_root` is given) the local `.sync82.json` config for that workspace.

The JSON report also gives `last_vault_path`, the vault the last used project was remembered in (where a call that relies on the last session opens it), and, under `local_config`, `vault`, the vault that workspace resolves to.

| Argument | Type | Required | Description |
|---|---|---|---|
| `workspace_root` | string | ❌ | If provided, the report also includes the local `.sync82.json` for that workspace, if one exists. |
| `search_parent_dirs` | boolean | ❌ | See [Common context arguments](#tools-reference) above — affects whether an ancestor `.sync82.json` is included in the report. |
| `path` | string | ❌ | Vault path override. |

---

## Reading and writing memory

### `list_files`

List every memory file (document or entries kind) recorded for a project.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `metadata` | boolean | ❌ | When `true`, include size, estimated tokens, and last-modified date per file. |
| `path` | string | ❌ | Vault path override. |
| `format` | string (`text` \| `json`) | ❌ | `text` (default) for readable text; `json` for a JSON document with the same information, returned as the text and as structured content — see [JSON output](#json-output). |

---

### `read_memory`

Read a memory file's content. For an append-only kind (`progress`, `decisions`, or a custom append kind), returns every non-archived entry concatenated in date order.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string | ✅ | The file/kind to read (e.g. `"memory"`, `"progress"`, or a custom name). |
| `with_ids` | boolean | ❌ | Put a `<!-- entry:N -->` line before each entry of an append-only kind, with the id [`edit_entry`](#edit_entry) takes — `<!-- entry:N author="claude-code" -->` when the MCP client that wrote the entry is known (see [Attribution](../architecture/storage.md#attribution)). No effect on overwrite-style files. |
| `archived` | boolean | ❌ | Read only the entries [`archive_memory`](#archive_memory) archived, instead of the active ones; with `with_ids`, each comes with its id, so `edit_entry` can replace or delete it. `(no archived entries)` when there are none. An overwrite-style file has no archived entries: the call is an error result. |
| `max_bytes` | integer | ❌ | Size cap of the response in bytes (1024 to 52428800, default 1048576 — 1 MB). Longer content is cut at a line break and ends with `[cut: N of M bytes shown; …]`; [`load_project_context`](#load_project_context) with `since` or `max_entries` reads part of a long log. |
| `path` | string | ❌ | Vault path override. |

The `<!-- entry:N -->` lines, with or without `author`, are never stored: `write_memory`, `append_memory`, `update_project_memory`, `edit_entry` and `import_memory` remove whole lines of that form from the content they receive, so content read with ids can be written back as is.

---

### `write_memory`

Overwrite a memory file's entire content. **Destructive**: for append-only kinds (`progress`, `decisions`, or a custom kind created with `append_memory`), this replaces every non-archived entry, not just the latest one — use `append_memory` to add without losing prior entries. Archived entries are kept. The project must come from `project` or `workspace_root`: a project taken only from the last session is refused. A kind keeps the storage it already has: a custom kind created with `append_memory` stays a log of dated entries. For such a kind, the content is split into entries at its date headers (see [Date headers](#date-headers) below).

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string | ✅ | The file/kind to overwrite. |
| `content` | string | ✅ | The new full content. |
| `path` | string | ❌ | Vault path override. |

---

### `append_memory`

Append a new dated entry to an append-only memory file (`progress`, `decisions`, or a custom kind). `progress` and `decisions` **require** a `## YYYY-MM-DD` date header somewhere in `content`. Overwrite-style files (`memory`, `architecture`, `stack`, `next_steps`, or a custom kind created with `write_memory`) are rejected with an error result — use `write_memory` for those.

<a id="date-headers"></a>**Date headers:** a date header is `##`, spaces or tabs, then the date on the **same line** (`## 2026-10-06`). Headers inside fenced code blocks (```` ``` ```` or `~~~`) are ignored. If the first header has an invalid date (e.g. `## 2026-13-01`), the first valid header after it is used. A block opened by ```` ``` ```` closes only at the next ```` ``` ````, and one opened by `~~~` only at the next `~~~`. The dates sync82 writes or compares itself — the `archive_memory` cutoff and summary header, the `edit_entry` supersede mark, `check_project_health`'s ages — use the UTC calendar day, which in the evening (west of UTC) can already be tomorrow.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string | ✅ | The file/kind to append to. |
| `content` | string | ✅ | The content to append. For `progress`/`decisions`, must contain a `## YYYY-MM-DD` header. |
| `path` | string | ❌ | Vault path override. |

---

### `delete_memory`

Permanently delete a custom memory file. The six standard files (`memory`, `architecture`, `stack`, `decisions`, `progress`, `next_steps`) **cannot** be deleted this way — use `write_memory` to clear their content instead. The project must come from `project` or `workspace_root`: a project taken only from the last session is refused.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string | ✅ | The custom file/kind to delete. |
| `confirm` | boolean | ✅ | Must be `true` to confirm permanent deletion. Ask the user before setting it. |
| `path` | string | ❌ | Vault path override. |

---

### `edit_entry`

Change one entry of an append-only memory file (`progress`, `decisions`, or a custom append kind) without rewriting the rest of it. The entry is identified by its id: read it with [`read_memory`](#read_memory) and `with_ids: true`, or take `entry_id` from [`search_memory`](#search_memory)'s JSON output. The project must come from `project` or `workspace_root`: a project taken only from the last session is refused.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string | ✅ | The append-only file/kind the entry belongs to. Overwrite-style files are rejected — use `write_memory` for them. |
| `entry_id` | integer | ✅ | The entry's id (≥ 1). It must belong to this project, subproject and file; any other id is reported as not found. |
| `action` | string (`replace` \| `supersede` \| `delete`) | ✅ | What to do with the entry — see below. |
| `content` | string | for `replace` and `supersede` | The new entry text. For `progress`/`decisions`, must contain a `## YYYY-MM-DD` header, as in `append_memory`. Not accepted with `delete`. |
| `confirm` | boolean | for `delete` | Must be `true` to delete. Ask the user before setting it. |
| `path` | string | ❌ | Vault path override. |

| Action | Effect |
|---|---|
| `replace` | Rewrites the entry in place, keeping its position among entries with the same date. For `progress`/`decisions`, the entry's date becomes the date in the new header, so fixing a wrong date moves the entry; for a custom kind the date is kept. |
| `supersede` | Appends `content` as a new entry and adds a `> Superseded by entry N on YYYY-MM-DD.` line to the old one, in one transaction. The old text stays in the history, marked. Prefer it when a decision changed rather than was recorded wrong. |
| `delete` | Removes the entry permanently. |

Entry ids are unique within a vault and stay the same while the entry exists. Rewriting a whole file (`write_memory`, `update_project_memory`) or importing it (`import_memory`) creates new entries with new ids, so read the ids again after one of those. An id is never given to another entry, even after its entry is deleted, so an old id is reported as not found instead of changing a different entry. Archived entries can be replaced or deleted too; `read_memory` with `archived: true` and `with_ids: true` lists them with their ids. An archived entry can't be superseded: the call is an error result that changes nothing and points to `replace`, or to `append_memory` for a new entry.

---

### `archive_memory`

Archive old dated entries from `progress` or `decisions`, keeping only the last N days active. Entries without a date header are **never** archived. The project must come from `project` or `workspace_root`: a project taken only from the last session is refused.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `filename` | string (`progress` \| `decisions`) | ✅ | Which append-only file to archive. |
| `keep_days` | integer | ❌ | Entries older than this many days are archived (default 90, from 1 to 36500). |
| `summary` | string | ❌ | A summary of the entries being archived, written by the agent. It is added as one new active entry in the same transaction that archives them. |
| `dry_run` | boolean | ❌ | When `true`, list the entries that would be archived — date, entry id and first line, up to 200 — and the facts they mention, without changing anything. |
| `path` | string | ❌ | Vault path override. |

Archived entries leave `read_memory` and `load_project_context`, so what they said is no longer in the agent's context. sync82 never writes a summary itself (it makes no LLM calls), but it can keep one written by the agent:

1. Call with `dry_run: true` to see which entries would go. The report ends with `Facts mentioned in these entries (keep them in the summary): …` — the exact details the entries mention that a summary tends to lose: code spans, URLs, file names and paths, versions, commit SHAs, issue references (`#12`) and code identifiers (`snake_case`, `camelCase`, `PascalCase`, `pkg.Func`), in the order they first appear, each once, up to 100 of them (4 KB); `…` marks that more were found. The list is advice for writing the summary: sync82 doesn't check the summary against it.
2. Read them (`read_memory`) and write a summary.
3. Call again with the same `keep_days` and `summary`.

The summary is stored as given when it has its own `## YYYY-MM-DD` header, which must not be older than the cutoff (today minus `keep_days`) — otherwise the next archive would archive it too. Without a header it gets one dated today that names what it covers: `## 2026-10-07 — Summary of 42 archived entries (from 2026-01-02 to 2026-07-08)`. Being dated today, it stays active for another `keep_days` days, and it reads among the recent entries. When nothing is old enough to archive, the summary isn't written and the result says so.

---

### `search_memory`

Search memory files. By default it finds the documents and entries that hold every word of the query, in any order, ignoring case and accents (`decisao` finds `Decisão`), with the best matches first. No `project` given searches the whole vault; `project` only searches that project and all its subprojects; `project`+`subproject` searches just that subproject.

| Argument | Type | Required | Description |
|---|---|---|---|
| `query` | string | ✅ | What to search for: words, a phrase or a literal substring, depending on `match`. Must be a single line. |
| `match` | string (`words` \| `phrase` \| `exact`) | ❌ | How the query matches — see the table below (default `words`). |
| `kinds` | array of strings | ❌ | Only search these files/kinds (e.g. `["decisions"]`). |
| `since` | string (`YYYY-MM-DD`) | ❌ | Only search dated entries on or after this date. Documents and undated entries are left out. |
| `until` | string (`YYYY-MM-DD`) | ❌ | Only search dated entries on or before this date. Documents and undated entries are left out. |
| `project` | string | ❌ | Limit the search to this project (and its subprojects, unless `subproject` is also given). |
| `subproject` | string | ❌ | Limit the search to this specific subproject. Requires `project`, or a `workspace_root` whose `.sync82.json` names the project — otherwise the call is an error result, not a search of the whole vault. |
| `workspace_root` | string | ❌ | Used to auto-discover the project **only if** `project` isn't given directly — see the note below. |
| `search_parent_dirs` | boolean | ❌ | See [Common context arguments](#tools-reference) above. |
| `limit` | integer | ❌ | Maximum number of results to return (1–1000, default 100). |
| `offset` | integer | ❌ | Number of results to skip, for pagination (default 0). |
| `context_lines` | integer | ❌ | Number of surrounding lines to include per match (0–20, default 0). |
| `path` | string | ❌ | Vault path override. |
| `format` | string (`text` \| `json`) | ❌ | `text` (default) for readable text; `json` for a JSON document with the same information, returned as the text and as structured content — see [JSON output](#json-output). |

| `match` | Finds | Order |
|---|---|---|
| `words` (default) | Documents and entries holding **every** word of the query, anywhere in them and in any order. Case and the accents of Latin letters are ignored (`sessao` finds `Sessão`). A word ending in `*` matches as a prefix (`instal*` finds `instalador`). Punctuation only separates words: `edit_entry` searches `edit` and `entry`, and `"`, `NEAR`, `OR`, `:` or `-` have no special meaning. Words follow the SQLite `unicode61` tokenizer; when it finds nothing for a query holding characters outside the Latin, Greek and Cyrillic scripts (`100₽`, Cherokee, recent letters), the words are matched inside the text instead — see below. | Relevance (best first) |
| `phrase` | Documents and entries holding the words **in that order**, with the same rules as `words` (`sobre o instal*` works). | Relevance (best first) |
| `exact` | Lines holding the query as a literal substring, case-insensitive but accent-sensitive (`decisão` finds `DECISÃO`, not `decisao`). Use it for paths, identifiers or punctuation (`100%`, `foo_bar`, `v1.0`). | File order |

In `words` mode, each line holding one of the words is reported, so a document where the words sit on different lines shows each of those lines. A phrase that continues onto the next line is reported by the lines holding its words. A query with no letter or number is rejected in `words` and `phrase` modes — use `exact` for it.

**Substring fallback.** The full-text index can split or fold some text differently from sync82: characters newer than the SQLite build's Unicode tables (`₽`, letters added since), or scripts whose case it doesn't know (Cherokee). When a `words` or `phrase` search finds nothing and the query holds a character outside ASCII and the Latin, Greek and Cyrillic blocks, sync82 searches again with each word as a substring of the folded text, then keeps the same rules: whole words for `words` (`100₽` doesn't find `1000₽`), the words in order for `phrase`. These results come in reading order, not by relevance, and the text ends with a note saying so (`substring_fallback: true` in the JSON report). The fallback reads every row in scope, so it is slower than the index. A query of only Latin, Greek or Cyrillic characters never falls back: `100` doesn't find `100₽`, which the index holds as one word — use `exact` for it. Words in scripts written without spaces (Chinese, Japanese) are whole runs of text, in the index and in the fallback alike, so a part of one needs `exact`.

Each match is labeled `project/file:line`, or `project/file[YYYY-MM-DD]:line` for an entry of a dated log (the line is counted within that entry), or `profile:line` for the [profile](../concepts/profile.md), which only a search without `project` covers (`"project": "_profile"` in JSON); when the MCP client that wrote the entry, or last wrote the file, is known, `, by <client>` is added inside the brackets: `acme/progress[2026-12-08, by claude-code]:2`, `acme/memory[by cursor]:5`. Results come in a stable order — by relevance in `words`/`phrase` mode (reading order after the substring fallback), ties broken by project, file and reading order; by project, file and reading order in `exact` mode — so `offset` pages are consistent. In text format, a search with no match answers `No results for "<query>"`, and an `offset` past the last result `No more results for "<query>" at offset N`. Each matching or context line is cut at 4 KB, ending in `…`. The response is capped at about 1 MB as sent, its text and its structured content together (JSON escaping included); past that it ends with a note telling you to continue with `offset`. On a very large vault the scan stops after 5000 rows (per table in `exact` mode) or 64 MB of content, and the result says so.

> `search_memory` deliberately never falls back to "the last used project" on its own the way other tools do — an unscoped search should search the whole vault, not silently guess a project. With `workspace_root` and no `project`, a workspace without `.sync82.json` also searches the whole vault, while a `.sync82.json` that can't be read or names an invalid project gives an error result instead of a search.

---

## Session workflow

### `load_project_context`

Load a project's memory (every non-blank file) concatenated into one context block, ready to paste into a new session. By default it loads the current state in full plus only the recent history, sized to fit the tool-output limits of MCP clients.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `files` | array of strings | ❌ | Only load these specific files/kinds, instead of everything. A name with no file is listed as `[no file named: …]`, or counted (`[N requested files not found]`) when that note would take more than a quarter of `max_bytes`. |
| `mode` | string (`summary` \| `full`) | ❌ | `summary` (default): the 10 most recent dated entries per append-only kind in full, then a one-line digest of older entries while they fit, response cut at 40 KB. `full`: every entry, response cut at 200 KB. `since`, `max_entries` and `max_bytes` override these defaults. |
| `since` | string (`YYYY-MM-DD`) | ❌ | Only include dated entries (`progress`, `decisions`, or a custom append kind) on or after this date. Undated entries are always included. Overwrite-style files are unaffected. In `summary` mode, giving `since` lifts the default 10-entry limit. |
| `max_entries` | integer | ❌ | Only include the most recent N dated entries per append-only kind (default 10 in `summary` mode). Undated entries (such as a title before the first dated entry) are always included and don't count toward N. Overwrite-style files are unaffected. |
| `max_bytes` | integer | ❌ | Maximum size of the response, in bytes (default 40960 = 40 KB in `summary` mode, 204800 = 200 KB in `full` mode; from 1024 to 52428800). |
| `include_profile` | boolean | ❌ | Add the user's [profile](../concepts/profile.md) as the last section (default `true`). `false` leaves it out. |
| `path` | string | ❌ | Vault path override. |

For a long-running project, `progress`/`decisions` grow without bound, so `summary` mode — the default — loads only recent history in full: the 10 most recent dated entries of each log, within 40 KB. That stays under the 50,000-character threshold above which Claude Code saves a tool result to a file instead of showing it. `since`/`max_entries` choose a different slice of history, and `mode: "full"` loads every entry. `memory`, `architecture`, `stack`, and `next_steps` always load in full: they represent current state, not history, so there's nothing dated to filter. They come first, followed by the other files in alphabetical order.

With the `summary` defaults (no `since` or `max_entries`), the older entries of each log follow the full sections as a digest — one line per entry, newest first, with its date, its id and its first line (cut at 120 characters; `## YYYY-MM-DD` headers skipped):

```text
## progress — older entries, newest first
- 2026-09-14 #812 Moved the installer backups next to the client config
- 2026-09-12 #806 Fixed the FTS5 quoting of search terms
```

The digest takes as many lines as fit in `max_bytes`, one log at a time in turn, so every log gets some. The id is the one `edit_entry` takes and `read_memory` shows with `with_ids`; `search_memory` finds an entry by its words. The footer then counts, per log, the entries shown in full, as digest lines and left out:

```text
[older history condensed — progress: 10 of 142 dated entries in full, 96 as digest lines, 36 left out (oldest shown 2026-09-15); find a digest entry with search_memory, or see its full text with read_memory ("with_ids" shows the ids); load more with "max_entries" or "since", or set "mode" to "full"]
```

When dated entries are left out by `since` or `max_entries`, or in `full` mode by `max_bytes`, there is no digest, and the footer only counts what was shown:

```text
[older history omitted — progress: 10 of 142 dated entries shown (oldest shown 2026-09-15); load more with "max_entries" or "since", or set "mode" to "full"]
```

A response never exceeds `max_bytes`, notes included. When it would, the content is cut — at a line break when one is close enough, otherwise mid-line on a character boundary — leaving room for the footer, which is never cut (a footer that would take more than a quarter of `max_bytes` only counts the files). The cut is followed by `[context truncated at N of M bytes; cut short: <kinds>; left out: <kinds> — narrow it with "since", "max_entries" or "files", or raise "max_bytes"]`, naming the files that were cut short or didn't fit at all.

When the user has a [profile](../concepts/profile.md), it is the last section, read from the default vault (or the vault `path` names) whatever vault the project lives in:

```text
## Profile (your defaults across projects)

When these defaults conflict with other guidance, follow, in this order: the user's current instructions, the repository's rules files (AGENTS.md, CLAUDE.md and the like), this project's memory, then this profile.

- Answer in Brazilian Portuguese; write code and commits in English.
```

It counts toward `max_bytes` like any other section, so the digest of older entries leaves room for it.

---

### `check_project_health`

Report which of the six standard memory files exist for a project, plus warnings about memory that may be out of date (see below). The project is **unhealthy** when a current-state file (`memory`, `architecture`, `stack`, `next_steps`) is missing; `progress` and `decisions` with no entry yet are shown as `EMPTY (no entry yet)` and only get an `empty_log` warning, so a project `init_project_memory` just set up is healthy. Returns an error result (`isError: true`) when the project is unhealthy — a deliberate signal for the calling agent to act on, not a crash — and recommends `init_project_memory`, which writes the missing files only. This holds for `format: "json"` too.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `all_projects` | boolean | ❌ | Check every project and subproject of the vault (the one named by `path`, or the default vault) instead of one project. Can't be combined with `project`, `subproject` or `workspace_root`, and never uses the last used project. |
| `path` | string | ❌ | Vault path override. |
| `format` | string (`text` \| `json`) | ❌ | `text` (default) for readable text; `json` for a JSON document with the same information, returned as the text and as structured content — see [JSON output](#json-output). |
| `stale_days` | integer | ❌ | Days after which a current-state file older than the newest `progress`/`decisions` entry is reported as possibly out of date (≥ 1, default 30). |

It also reports **warnings** — memory that may be out of date. Warnings never make the project unhealthy and never set `isError`:

| Check (`check` in JSON) | Reported when |
|---|---|
| `stale` | A current-state file (`memory`, `architecture`, `stack`, `next_steps`) was last updated more than `stale_days` days ago **and** `progress` or `decisions` has a dated entry after that day — the history moved on and the file may no longer match it. |
| `template` | A current-state file is empty, or still equal to the blank template `init_project_memory` writes when no answer is given (the date in its `Last updated` line doesn't count). |
| `undated_entries` | `progress` or `decisions` holds undated entries — a title before the first dated entry doesn't count. `archive_memory` never archives them; `edit_entry` can give them a `## YYYY-MM-DD` header. |
| `large_history` | `progress` or `decisions` holds more than 200 active dated entries — `archive_memory` keeps the loaded context small. |
| `empty_log` | `progress` or `decisions` has no entry yet — record the work with `update_project_memory` or `append_memory`. |
| `near_duplicate` | Two active entries of an append-only file (`progress`, `decisions` or a custom append kind) say nearly the same thing: at least 85% of their distinct words are shared (Jaccard similarity of the words as search folds them, date header lines left out), each having at least 8 distinct words. The message names both entry ids and the warning carries them as `entry_ids`, so one can be merged into the other with `edit_entry`. Only the 500 most recent active entries of each file are compared, and at most 10 pairs per file are reported, most similar first. |

In the text report the warnings come after the file list, under `Warnings:`, one `- <file>: <message>` line each.

With `all_projects: true` the text report has one line per project and subproject — `HEALTHY ✅`, `UNHEALTHY ❌ (N missing)` or `WARNINGS ⚠️ (N)` — then a count of each, then the missing files and warnings of every project that isn't plainly healthy. The result is an error result when any project is unhealthy. An empty vault is healthy (`No projects in the vault.`).

---

### `init_project_memory`

Guided initialization of a project's memory. This tool's description doubles as an agent playbook — the agent is expected to determine whether the target is a project or subproject (asking the user if unclear), then either auto-detect the project's data from the codebase or ask the user a fixed set of questions. Only files that are empty or still contain the blank template get written — re-running it on an already-initialized project doesn't clobber existing content. With `workspace_root`, it writes `.sync82.json` there — unless one already points at a different project, or at a different vault than a `path` given in the call; that file is left unchanged and reported, so the workspace's memory doesn't move. A `path` given as `~/…`, `HOME/…` or an absolute path is recorded in `.sync82.json` as given. When `workspace_root` is given, the last-used project is never used as a fallback. Without `project` and `workspace_root`, it may initialize the last-used project — the result then names it — but it refuses to write any answer (or `auto_detect`) into it.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. `workspace_root` also enables `.sync82.json` auto-discovery for future sessions, and is required when `auto_detect` is true. |
| `auto_detect` | boolean | ❌ | When `true`, analyzes the files at `workspace_root` to infer description, languages, frameworks, and infrastructure automatically. |
| `description` | string | ❌ | What the project does. |
| `goal` | string | ❌ | The main goal or objective. |
| `phase` | string | ❌ | Current phase: `planning` / `mvp` / `active` / `maintenance`. |
| `architecture_overview` | string | ❌ | Brief architecture description. |
| `components` | string | ❌ | Main components, comma-separated. |
| `languages` | string | ❌ | Programming languages used. |
| `frameworks` | string | ❌ | Frameworks and libraries used. |
| `infrastructure` | string | ❌ | Infrastructure and hosting. |
| `next_steps` | string | ❌ | Immediate next tasks, comma or newline separated. |
| `path` | string | ❌ | Vault path override. |

The answer fields together may hold at most 10 MB.

`auto_detect` inspects `README.md`, `package.json`, `composer.json`, `Cargo.toml`, Python project files, `go.mod`, `pom.xml`/`build.gradle`/`build.gradle.kts` (Java/Kotlin), `Gemfile` (Ruby), `*.csproj`/`*.fsproj`/`*.vbproj` (.NET), and common infrastructure markers (Docker, CI configs, etc.) — including PHP/Composer projects (Moodle plugins and similar), detecting frameworks like Laravel, Symfony, and Slim from `require`/`require-dev`. Dependencies are matched by exact name from each manifest's dependency lists (Cargo dependency tables, `Gemfile` `gem` lines, `pom.xml`/Gradle coordinates, `requirements.txt`/`pyproject.toml`/`setup.py` requirement names, `go.mod` `require` lines, `.csproj` `PackageReference`/`FrameworkReference`), so comments and similarly named packages don't produce false detections, and results come in a stable order. It also recognizes `compose.yaml`/`compose.yml`, skips `vendor`, `target`, `venv`, `bin`, `obj` and `__pycache__` when listing components, and reads setext-style README titles while ignoring code fences. It only reads regular files of up to 5 MiB inside `workspace_root`: symlinks pointing outside it, FIFOs and devices are ignored, and detected descriptions are collapsed to a single line.

---

### `update_project_memory`

Save a session's work to the project vault in a single call — the tool most agents are expected to reach for at the end of a working session. It analyzes what changed and writes only the fields that actually changed. When any field overwrites (`next_steps`, `memory`, `architecture`, `stack`, or a `custom` item with `mode: "write"`), the project must come from `project` or `workspace_root`: a project taken only from the last session is refused, and nothing is written. A call that only appends may use it.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `progress` | string | ❌ | Appended to `progress`. Must contain a `## YYYY-MM-DD` date header. |
| `decisions` | string | ❌ | Appended to `decisions`. Must contain a `## YYYY-MM-DD` date header. |
| `next_steps` | string | ❌ | Overwrites `next_steps` with the full updated content. |
| `memory` | string | ❌ | Overwrites `memory` with the full updated content. |
| `architecture` | string | ❌ | Overwrites `architecture` with the full updated content. |
| `stack` | string | ❌ | Overwrites `stack` with the full updated content. |
| `custom` | array of `{filename, content, mode?}` | ❌ | Custom files outside the six standard ones (naming a standard file is rejected — use its own field). `mode` is `"append"` (default) or `"write"`. |
| `path` | string | ❌ | Vault path override. |

`custom` accepts at most 50 items, and the total content of one call may be at most 10 MB.

The call is all or nothing: every field is checked first — `progress`/`decisions` need a `## YYYY-MM-DD` header, no field may be empty — and every problem is reported together. Then all fields are written in one transaction. If any field is rejected (including an append to a custom file stored as an overwrite-style document), nothing is written and the result lists the fields to fix.

---

## Export and import

### `export_memory`

Export a project's memory to plain Markdown files (one per kind, e.g. `memory.md`, `progress.md`) on the local filesystem, for browsing or git-diffing outside an MCP client.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `output_dir` | string | ✅ | Directory to write the exported `.md` files into. Must be absolute (or start with `~/` or `HOME/`); otherwise any directory the server process can write to — it is not confined to the vault or workspace. Created (private to the user) if it doesn't exist. |
| `overwrite` | boolean | ❌ | Replace `.md` files that already exist in `output_dir`. Without it, the export is refused — and nothing written — when any destination file exists. A destination that is a symlink or special file is always refused. With `overwrite`, a project taken only from the last session is refused: pass `project` or `workspace_root`. |
| `path` | string | ❌ | Vault path override. |

A kind with archived entries also gets a `<kind>.archived.md` file holding them, so an export keeps the whole history. A kind whose name can't be a file name (stored by an older version, for example longer than 128 characters) is left out and listed as skipped.

When it writes any file, the export also writes `.sync82-kinds.json`, a manifest that names each kind a `log` (append-only, stored as entries) or a `document`, so an import restores a custom log as a log. It doesn't count as an exported file. After writing, the result lists the `.md` files already in `output_dir` that this export didn't write and that are valid kind names — left by an earlier export of a file the project no longer has. They aren't deleted: an import of the folder would bring them back, so delete them if those files were removed on purpose.

There's also a `sync82 export` CLI command that does the same thing without going through an MCP client, plus an `--all` mode that exports every project/subproject in the vault at once — see [CLI Reference — export](./cli.md#export).

---

### `import_memory`

Import a project's memory from plain Markdown files previously produced by `export_memory` — the inverse operation. Creates the project first if it doesn't exist yet.

| Argument | Type | Required | Description |
|---|---|---|---|
| `project`, `subproject`, `workspace_root`, `search_parent_dirs` | — | ❌ | Standard context arguments. |
| `input_dir` | string | ✅ | Directory to read exported `.md` files from. Must be absolute (or start with `~/` or `HOME/`); otherwise any directory the server process can read — it is not confined to the vault or workspace. Every `"<kind>.md"` file present is imported, and a `"<kind>.archived.md"` file restores that kind's archived entries; files that aren't valid kind names, are empty, exceed 10 MB, or are symlinks or special files are skipped and reported back. At most 256 `.md` files are read per import. A `.sync82-kinds.json` manifest written by the export, when present, says which new kinds are logs; it must be a regular file of at most 1 MB with version `1`, or the import fails. |
| `dry_run` | boolean | ❌ | When `true`, report what the import would create and overwrite without writing anything — not even a missing vault file is created. |
| `path` | string | ❌ | Vault path override. |

The import is all or nothing: every file is read and checked first, then everything is written in one transaction, so a failure leaves the vault unchanged. The result lists `New:` (files that create a kind), `Overwritten:` (files that replace an existing kind) and `Skipped:`. Two files that become the same kind once lower-cased (e.g. `Memory.md` and `memory.md`) make the import fail.

**Destructive per kind**: an existing kind's content is overwritten, not merged, the same as `write_memory` (archived entries already in the vault are kept unless the folder has a `<kind>.archived.md` for that kind). The project must come from `project` or `workspace_root`: a project taken only from the last session is refused, so the import never overwrites or recreates a remembered project. Use it to restore a backup, migrate a project between vaults, or seed a fresh vault from a folder of hand-written Markdown. There's also a `sync82 import` CLI command — see [CLI Reference — import](./cli.md#import).

---

## Profile

### `update_profile`

Replace or clear the user's [profile](../concepts/profile.md): their defaults across every project — preferred language, tone, tools, conventions. `load_project_context` shows it as its last section. The agent calls it only when the user states a preference as general, not about the current project.

| Argument | Type | Required | Description |
|---|---|---|---|
| `content` | string | ❌ | The whole new profile, in Markdown, at most 8 KB (trimmed). Replaces the current one, so read it first (it is in `load_project_context`) and pass it back with the change. |
| `clear` | boolean | ❌ | Delete the profile instead. |
| `path` | string | ❌ | Vault path override. |

Exactly one of `content` and `clear` is required. The profile lives in the default vault (`path`, else `sync82 config set-vault`, else `SYNC82_DB_PATH` or `~/.sync82/knowledge.db`), never in the vault a workspace's `.sync82.json` names, so every project sees the same profile. Saving creates that vault when it doesn't exist; clearing never does. The write records its [author](../architecture/storage.md#attribution) like any other.

---

## Tool annotations

Every tool declares MCP annotations — hints clients use to decide when to ask before running a tool and how to label it. All tools set `openWorldHint: false` (they only touch the local vault and, for export/import, local files), and `destructiveHint` is always set explicitly, since the protocol assumes `true` when it is missing.

| Tool | `title` | `readOnlyHint` | `destructiveHint` | `idempotentHint` |
|---|---|---|---|---|
| `list_projects` | List projects | ✅ | — | ✅ |
| `create_project` | Create a project | — | — | ✅ |
| `delete_project` | Delete a project | — | ✅ | ✅ |
| `rename_project` | Rename a project | — | — | — |
| `get_vault_config` | Show the vault configuration | ✅ | — | ✅ |
| `list_files` | List memory files | ✅ | — | ✅ |
| `read_memory` | Read a memory file | ✅ | — | ✅ |
| `write_memory` | Overwrite a memory file | — | ✅ | ✅ |
| `append_memory` | Append a memory entry | — | — | — |
| `delete_memory` | Delete a memory file | — | ✅ | ✅ |
| `edit_entry` | Edit a memory entry | — | ✅ | — |
| `archive_memory` | Archive old entries | — | — | — |
| `search_memory` | Search memory | ✅ | — | ✅ |
| `load_project_context` | Load the project context | ✅ | — | ✅ |
| `check_project_health` | Check the project memory | ✅ | — | ✅ |
| `init_project_memory` | Initialize project memory | — | — | ✅ |
| `update_project_memory` | Save the session to memory | — | ✅ | — |
| `export_memory` | Export memory to Markdown files | — | ✅ | ✅ |
| `import_memory` | Import memory from Markdown files | — | ✅ | ✅ |
| `update_profile` | Update the cross-project profile | — | ✅ | ✅ |

"Read-only" tools still record the last used project in `~/.sync82/config.json`; that is bookkeeping, not a change to memory. `destructiveHint` marks tools that can overwrite or delete existing memory (or, for `export_memory` with `overwrite`, existing files); the others only add to it. Archiving keeps the archived entries, so `archive_memory` is not destructive.

---

## JSON output

`list_projects`, `list_files`, `check_project_health` and `search_memory` accept `format: "json"`. The result's text is then an indented JSON document, and the same object is returned as the MCP result's `structuredContent`. Any other `format` value is rejected with an error result. Context notes (`[project: ..., from ..., vault: ...]`) are not added in JSON mode — the `vault` field carries the resolved path instead. An empty result is an empty array (`[]`), never a "nothing found" sentence. Messages that aren't results — a request for `project`, a missing vault (except for `list_projects`), an invalid argument — stay plain text.

These four tools declare an **output schema** (`outputSchema` in `tools/list`) describing the objects below, and every successful result carries the matching object as `structuredContent`, **whatever the `format`**: in `text` format the text stays readable and the structured content holds the same information. A client chooses which of the two the agent sees: Claude Code (2.1) gives the agent the structured content when a result has one, so there these tools answer in JSON whatever the `format`. A result that has no such object — a request for `project` or `workspace_root`, a missing vault — is returned with `isError: true`, since clients reject a successful result without structured content from a tool that declares an output schema.

**`list_projects`**

| Field | Type | Description |
|---|---|---|
| `vault` | string | Vault path that was listed. A vault that doesn't exist yet gives an empty `projects` array. |
| `projects` | array | One object per top-level project. |
| `projects[].name` | string | Project name. |
| `projects[].subprojects` | array of strings | Subproject names (`[]` when none). |

**`list_files`**

| Field | Type | Description |
|---|---|---|
| `project` | string | `project` or `project/subproject`. |
| `vault` | string | Resolved vault path. |
| `files` | array | One object per file (kind). |
| `files[].name` | string | File (kind) name. |
| `files[].size_bytes` | integer | Size in bytes — only with `metadata: true`. |
| `files[].estimated_tokens` | integer | Estimated token count — only with `metadata: true`. |
| `files[].last_modified` | string | Last-modified time — only with `metadata: true`. |

**`check_project_health`**

| Field | Type | Description |
|---|---|---|
| `project` | string | `project` or `project/subproject`. |
| `vault` | string | Resolved vault path. |
| `healthy` | boolean | `true` when all six standard files exist (the result is flagged `isError` otherwise). |
| `files` | object | One boolean per standard file: `memory`, `architecture`, `stack`, `decisions`, `progress`, `next_steps`. |
| `warnings` | array | One object per warning, with `file`, `check` (`stale`, `template`, `undated_entries`, `large_history`, `empty_log`, `near_duplicate`) and `message`, plus `entry_ids` (the two entry ids) for `near_duplicate` — omitted when there are none. |

With `all_projects: true`:

| Field | Type | Description |
|---|---|---|
| `vault` | string | Vault path that was checked. |
| `healthy` | boolean | `true` when every project is healthy, or the vault is empty. |
| `projects` | array | One object per project and subproject, each project followed by its subprojects, in name order (`[]` for an empty vault). |
| `projects[].project` | string | Top-level project name. |
| `projects[].subproject` | string | Subproject name — omitted for a top-level project. |
| `projects[].healthy` | boolean | `true` when all six standard files exist. |
| `projects[].missing` | array of strings | The standard files that don't exist (`[]` when none). |
| `projects[].warnings` | array | Its warnings, shaped as above (`[]` when none). |

**`search_memory`**

| Field | Type | Description |
|---|---|---|
| `query` | string | The query searched for. |
| `results` | array | Matches, in the same stable order as the text output. |
| `results[].project` | string | Project of the match. |
| `results[].subproject` | string | Subproject of the match — omitted for a top-level project. |
| `results[].file` | string | File (kind) of the match. |
| `results[].entry_id` | integer | Id of the entry holding the match, for [`edit_entry`](#edit_entry) — omitted for a match in an overwrite-style file. |
| `results[].entry_date` | string | `YYYY-MM-DD` of the dated entry holding the match — omitted for undated content. |
| `results[].author` | string | The MCP client that wrote the entry, or last wrote the file ([Attribution](../architecture/storage.md#attribution)) — omitted when unknown. |
| `results[].line` | integer | Line number (within the entry, for a dated entry). |
| `results[].text` | string | The matching line. |
| `results[].context_before`, `results[].context_after` | array of strings | Surrounding lines — only with `context_lines` > 0, omitted when empty. |
| `next_offset` | integer | `offset` to pass for the next page — omitted when there are no more results. |
| `scan_truncated` | boolean | `true` when the scan stopped early on a very large vault — omitted otherwise. |
| `substring_fallback` | boolean | `true` when the full-text index found nothing and the words were matched inside the text, in reading order (see [Substring fallback](#search_memory)) — omitted otherwise. |

---

## The six standard files

Every project gets these six kinds. `decisions` and `progress` are **append-only** (each write adds a new dated entry, never replacing history); the other four are **overwrite-style** (each write replaces the whole file).

| Kind | Style | What goes in it |
|---|---|---|
| `memory` | overwrite | Project name, description, high-level status |
| `architecture` | overwrite | Components and how they relate |
| `stack` | overwrite | Languages, frameworks, infrastructure |
| `decisions` | append, dated | One entry per decision, with the reasoning |
| `progress` | append, dated | One entry per session's worth of completed work |
| `next_steps` | overwrite | The current to-do list for the project |

`delete_memory` refuses to delete any of these six — only custom kinds can be deleted. `write_memory` will overwrite any of them, including the append-only ones (it re-parses the new content into dated sections), for full flexibility when you need it.

---

[← Back to Index](../index.md)
