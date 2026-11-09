# The openspec skills reach the tools, not the shell

## Why, measured

Row 5.2 of `openspec-commands-as-agent-tools` asked whether the tool surface makes the six `openspec-*` skills
redundant, and whether the shell habit disappears once the tool is used. Measured 2026-11-09 over the whole window the
tool has been live: **08:39 MSK to 20:10 MSK** (11 h 31 min), every session file of this project (2 files, 556 codemode
calls). Tool calls were counted inside the scripts; shell runs were counted where `openspec` sits at a command
position inside a `command:` string. Both counts now live as scripts anyone can rerun:
`tools/measure/openspec_shell_leakage.py --since 2026-11-09T05:39:00 --until 2026-11-09T17:10:00` and
`tools/measure/openspec_skill_mentions.py`.

| what was counted | the number | how it was counted |
|---|---|---|
| calls to the five `openspec_*` tools | 130: query 80 (changes 24, rows 25, validate 20, status 4, linked 4, artifact 1, instructions 1), row_close 29, change 18, tool_state 2, tool_update 1 | a regex over every codemode script in the window |
| changes the tool was asked about | 10 | the `change:` argument of those calls, distinct |
| shell runs of the CLI at a command position | 12 | two look-alike classes excluded: a quoted pattern quoting the CLI inside a grep, and a here-document body whose lines start with the CLI |
| of those 12, probing the CLI's own answer shape while the actions were written | 4 | `status --json` x2, `status --change X --json`, `context --json` |
| of those 12, reading the manual or asking for the version | 6 | `status --help`, `validate --help`, `new --help`, `update --help`, `openspec --version` x2 - not questions |
| **of those 12, questions a tool already answers** | **6** | `new change first-index-call-waits-for-warm` at 09:59, `validate --change ...` 10:04, `archive ... --json` 13:18, `validate --type change --strict` 13:57, 14:45, 19:23 |
| leakage | 6 of 136 tool-answerable steps = **4.4%** | 6 shell against 130 tool |

Four of the six are `validate`, and the tool's own table answers that question word for word:
`tools/agent-extensions/openspec-core.js` line 26-27 builds `validate <item> --type change --strict --json`. The
leak is not a missing capability, it is a habit - and the pull that keeps the habit alive is written into six files.
The skills name the CLI **110** times (python `\bopenspec[ \t]+([a-z][a-z-]*)` over
`.pi/skills/openspec-*/SKILL.md`):

| skill | CLI mentions | a question the tool answers | setup or maintenance the tools do not own | a verb that is not a CLI command |
|---|---|---|---|---|
| openspec-apply-change | 13 | 8 | 3 (init x2, store x1) | 2 (`apply`, `implement`) |
| openspec-archive-change | 16 | 13 | 3 (init x2, store x1) | 0 |
| openspec-explore | 22 | 18 | 3 (init x2, store x1) | 1 (`explore`) |
| openspec-propose | 23 | 18 | 4 (init x3, store x1) | 1 (`propose`) |
| openspec-sync-specs | 17 | 13 | 3 (init x2, store x1) | 1 (`sync`) |
| openspec-update-change | 19 | 14 | 5 (update x2, init x2, store x1) | 0 |
| **total** | **110** | **84** | **21** | **5** |

## What changes

The verdict the measurement supports is **keep all six skills and change none of them**. They are the CLI's own
generated files (all six carry `generatedBy: "1.15.0"` against an installed CLI 1.16.1), so the pull to the
shell is met where this repository can be changed without writing over upstream:

- pi offers the `tool_call` hook, which can block a call before it executes, and this repository already works in
  pi's events (`tools/agent-extensions/run-guard.ts`). The openspec extension subscribes: a `bash` run that puts
  a covered `openspec` verb at a command position is **blocked on its first attempt**, and the block text carries the
  exact call that asks the same question - `openspec_query { action: "validate", args: { change: "x" } }`.
  Nothing spawns on a blocked attempt.
- **A repeat of the same command goes through, with one journal line.** That is where the project rule
  `bash openspec ... needs a stated reason` lives now: an agent that repeats after reading the pointer has read the
  pointer and the journal shows it, and a person who wants the CLI still has it. A block that never lets anything
  through would overstate the rule; a silent pass would teach nothing.
- Verbs the tools do not own never fire the block: `init`, `update`, `install`, `store`, `view`,
  `config`, `workset`, `templates`, `completion`, `feedback`, `help`, `version`. They are
  21 of the 110 mentions, a fifth of the pull, and not this change's to answer.

## Capabilities

- **Modified**: `openspec-workflow-access` - two requirements: a shell run of a covered OpenSpec question meets the
  tool pointer before anything spawns, and the six generated skills stay the CLI's files with the findings about them
  recorded in `NOTES.md`.
- **New**: none.

## Out of scope

- **Any edit to `.pi/skills/openspec-*/SKILL.md`.** The number that would pay for deleting one is 4.4% of the steps,
  and a fifth of that pull belongs to commands the tools do not own; the files are regenerated by `openspec update`,
  so a local edit is a diff upstream owns and a later maintenance run erases.
- **A re-measurement after five further changes.** That number belongs in `NOTES.md` as a standing line with the
  script that produces it, not in a task row only the calendar can close.
- **Upstream fixes.** Five skill mentions name verbs CLI 1.16.1 does not have (`propose`, `apply`, `sync`,
  `explore`, `implement` as commands). `NOTES.md` records it, and an upstream issue is the reader's call.
