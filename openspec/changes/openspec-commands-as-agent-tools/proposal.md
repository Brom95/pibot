# OpenSpec commands are agent tools

## Why, measured

Everything the agent asks OpenSpec today is a process spawn plus my own parsing, and everything it writes is a hand
splice:

| what the agent does today | where that is written down | measurement (2026-11-08) |
|---|---|---|
| counts open task rows with `grep -c "^- \[ \]" openspec/changes/<change>/tasks.md` | the project's own `AGENTS.md` rule "A run closes only when the change closes" quotes that command | the rule exists because a count reported from memory is indistinguishable from a wrong one |
| closes a row with `sed -i 's/^- \[ \] 5.2/- [x] 5.2/'` | nowhere | the splice returns nothing: no diff, no Verify line, no new count - so the tick can be written without the row being satisfied |
| reads `openspec status --change X --json` and re-parses the JSON by hand | the six `openspec-*` project skills | the 2026-11-08 archive work ran `status` and `instructions` four times per change because each answer needed another hand-written parse |
| six project skills exist to compensate (`openspec-propose/apply/archive/sync-specs/update-change/explore`) | `.pi/skills/` | their imperative content is mostly "run this command, read these keys" |

The version gap is real and untracked: installed `openspec 1.15.0 (standalone)`, binary
`~/.local/bin/openspec`, 92 944 352 bytes, dated 2026-10-26. Upstream `Fission-AI/OpenSpec` published
**v1.16.1 on 2026-11-07**. The documented update path is `openspec install [version]`. Nothing on this machine notices
the gap.

## What changes

- A global extension `openspec.ts` (owned by this repository at `tools/agent-extensions/`, installed to
  `~/.pi/agent/extensions/`) registering three tools:
  - `openspec_query` - one call, one question, an answer in data: active changes with their open and closed row counts,
    the rows of a change with their Verify lines, artifact status graph, `validate`, `show`/`spec show`, `list`,
    `context`, `instructions`, `schemas`, `doctor`;
  - `openspec_row_close` - close one named row **with the evidence the row's Verify line demanded**, written as the
    indented note the repository already uses, returning the before/after lines, the diff and the new counts;
  - `openspec_tool_state` / `openspec_tool_update` - installed version against latest upstream release, and an update
    that is planned in words until the reader names it.
- The wrapper is a wrapper: it runs the CLI and passes its own answer through. Where the CLI has no answer (row counts,
  row close), the wrapper computes it from the file it just read, in the same call.

## Capabilities

- **New**: `openspec-workflow-access` - what the agent can ask about a change, how a row is closed, whose words an
  answer is in, and how the wrapper's own version is seen and updated.
- **Modified**: none.

## Out of scope

- **Deleting the six `openspec-*` skills.** The reader asked whether a tool surface removes them («возможно это позволит
  избавиться от скилов»); the answer is measured in row 5.2 after the tool has been used, and any removal goes into its
  own change.
- **Writing artifacts.** `proposal.md`, spec deltas, `design.md` stay the agent's writing; the wrapper reads, counts,
  validates and closes rows.
- **The planning boundary.** `openspec-propose` keeps its rule that a propose run creates artifacts and does not
  implement; a tool that makes the questions cheap does not lift the authorization rule.
