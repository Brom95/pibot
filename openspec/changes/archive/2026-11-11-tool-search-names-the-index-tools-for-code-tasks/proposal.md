# tool_search names the index tools for a code task

## Why, measured

An agent that has not yet been given the index tools reaches them through `tool_search` (pi's `Bm25Ranker`). Today that route loses to the plain file tools. Measured through the same ranker the harness uses, with the descriptions this repository ships, on 2026-11-10, `limit: 8`, order preserved:

| the words of the task | what came back, in order |
|---|---|
| `rename a function and update every call site` | openspec_query, ask_user_question, `edit`, vcc_recall, openspec_tool_update, ripwire_update, openspec_tool_state, repo_read |
| `understand a large codebase orientation` | `read`, `edit`, repo_read |
| `which file defines this type` | openspec_project, openspec_row_close, repo_read, repo_edit, openspec_query, openspec_change, write, read |
| `blast radius of a change` | openspec_change, openspec_query, openspec_row_close, edit, repo_edit, repo_read |
| `cheaper than grep for code` | ask_user_question - repo_read is not in the eight at all |
| `grep` | `No matching tools found.` |
| `edit one function body safely` | repo_edit, repo_read, edit - already right |
| `ripwire index who calls this function` | repo_read first - already right |

So the honest picture is not "never found" but "found last, or not at all, on the questions where the index is the right answer" - rename, orientation, cost, definition lookup. And on the query that is literally the word `grep` nothing answers, which is the moment an agent decides there is no better tool and opens a shell.

## What changes

The words the index tools are found by move into the two places the ranker reads. Measured against the installed implementation (`dist/extensions/tool-search/tool.js:64-93, 116-126`): the search document is the tool's `description` plus the schema descriptions and property names, recursively; `promptGuidelines`, `promptSnippet` and `label` are not indexed, and there is no tags field to add - "tags" in pi means words in the description. Sorting is by how many distinct query terms a tool matches, and only then by score, with a term in the `name` worth 3 times its IDF and text length normalized at `b=0.75`.

- `repo_read` and `repo_edit` descriptions gain the vocabulary of the task rather than of the tool: find, define, where is it defined, who calls, call sites, usages, references, impact, blast radius, which tests break, refactor, rename, replace a function body, code, codebase, source file, symbol, function, type, dependency graph, dead code, better and cheaper than grep or a whole-file read for those questions.
- The parameter descriptions carry the lookup words too (the ranker indexes them): the `verb` line already lists the verbs and gains the question each answers; `args` names symbol, file path, pattern, endpoints.
- The boundary stays honest and stays in the description: literal text in a file is ordinary `grep`, and the index's own `search` verb costs more than `callers` - 4.31 s and 18 620 B against 0.35 s and 1 167 B on a 917-file repository (measured 2026-11-08, in the `ripwire-verbs` skill). No price is asserted in the description that is not carried by a dated measurement; the numbers live in the skill, which is what the existing requirement `Guidance travels with the tool` already decided.

## Capabilities

- **Modified**: `repo-index-tooling` - one requirement added: the index tools answer to the words a code task searches by, with the scenario that keeps the literal-text boundary and the scenario that says a word found only in the guidance is not findable at all.

## Out of scope

- **pi's ranker.** No change to BM25, no change to which fields pi indexes; this change puts words where pi already looks.
- **Renaming the tools.** `repo_read` and `repo_edit` keep their names; a name term counts 3 times IDF, and `repo_read` is already a name an agent types when it has learned the tool exists - the gap is the query in the words of the task, before that learning.
- **The cost map.** It stays in `ripwire-verbs` (the `readable-codemode-tool-output` and `knowledge-hygiene` requirements both argue for one home), and the prompt-cost measurement in row 2.1 keeps this change honest about what its own words cost.
