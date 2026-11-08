# ripwire carries code reading and replacement

## Why, measured

The index is already wired to the agent through MCP, and it is still the expensive way to hold it:

| fact | measurement (2026-11-08) |
|---|---|
| tool declarations the seven declared MCP verbs cost in every prompt | **10 909 bytes**, out of the **24 876 bytes** all 17 declared tools cost (read from the session's own system-prompt record, per tool: batch 2464, replace_symbol_body 1714, find_symbol 1558, fetch_body 1425, insert_before_symbol 1268, insert_after_symbol 1268, grep 1212). Reproduce: `python3 tools/measure/agent-prompt-cost.py` |
| the other 26 verbs | not in the prompt; each costs a `tool_search` round trip before its first use |
| prose the bridge carries to compensate | `~/.pi/agent/APPEND_SYSTEM.md` **16 344 bytes** today; «Инструменты» is 2 010 bytes and the ripwire bullet **1 142** of them - the bullet exists only to say "use the index, not sed". The same script reads how the prompt is actually sectioned: `project_context` 33 329 bytes, `addendum` 10 970 (the file as it stood when that session opened), `skills` 4 185 |
| what happens when the agent reaches for bash instead | 2026-11-08: a spec file went from **1 804 lines to 940** through "read a part, write the whole" |

The installed binary is 0.6.9 built from `b059ac593` (a local clone at `/home/brom/ripwire`, HEAD `b059ac593` dated
2026-11-05), while the latest upstream release of `redhat-et/ripwire` is **v0.6.9 published 2026-10-29**. After today's fetch the clone reads `v0.6.9-925-gb059ac593`: 925 commits past the release tag and **153 commits behind
`origin/main`**. The installed build is therefore ahead of the release and behind the branch at the same time, and
nothing on this machine tracks either direction of that gap.

## What changes

- A global extension, `repo-index.ts`, registered from `~/.pi/agent/extensions/` and **owned by this repository** at
  `tools/agent-extensions/`: two tools the agent reaches for instead of `bash` —
  - `repo_read`: orientation (`for`, `explore`, `analyze`, `situational_awareness`, `lego`, `exemplar`), symbols and
    relations (`find_symbol`, `find_referencing_symbols`, `whereis`, `mentions`, `owners`, `cochange`, `connect`,
    `path_between`), price of a change (`impact`, `uses`, `affected`), reading bodies (`fetch_body`, `slice`), sweeps
    (`batch`, `grep`, `rank_by`, `slice`), trace (`from_trace`);
  - `repo_edit`: the three address verbs and the `@FILE:LINE` seed, with the same staleness and ambiguity refusals the
    CLI gives.
- Each tool carries its own `promptSnippet` and `promptGuidelines`, so the rule "for 'who calls this' use the index,
  not grep" is part of the tool registration and disappears with the tool instead of living in prose.
- `repo_tool_state` and `repo_tool_update`: the version story (installed build revision, clone revision, latest release
  tag, ahead/behind between them) and an update that is planned in words and applied only on the reader's named word.
- The ripwire bullet and verb list leave `APPEND_SYSTEM.md` once the tools and the `ripwire-verbs` skill cover them.

## Capabilities

- **New**: `repo-index-tooling` — what the agent can ask the index, how replacement is addressed, how guidance reaches
  the agent, and how the tool's own version is seen and updated.
- **Modified**: none. `agent-working-rules` and `telegram-bridge` keep their current text; the prose in
  `~/.pi/agent/APPEND_SYSTEM.md` is not a spec.

## Out of scope, by the reader's word (2026-11-08)

- **Quality gating** — automatic `quality_baseline` on first edit, `edit_check` after each edit, `quality_delta` at
  settle. The reader scoped this change: «не столько контроль качества, сколько исследование кодовой базы, ее чтение и
  замена». The verbs stay reachable through `repo_read`; nothing is scheduled for them.
- **The write-truncation guard** on `write` — «пока отложим, вернемся если будет актуально».
- Removing MCP ripwire from `~/.pi/agent/mcp.json`. That file is the reader's tree; this change only measures what the
  declarations cost and states what becomes redundant.

## Activation: a new pi process is what loads the tools

pi discovers extensions when a process starts. Copying repo-index.ts into ~/.pi/agent/extensions/ does not reach a pi
that is already running - the bridge process answers with the tools it loaded at its own start. So the install step is
half the effect: for the bridge, activation is a restart through systemctl --user restart pibot.service; for console
work it is simply the next pi. install.sh runs the extension step before its own restart line, so a normal install
activates in the same pass. Nothing in this change restarts the daemon by itself, and row 3.3 - writing into
~/.pi/agent/extensions/ - still waits for the reader, who has not given that word.
