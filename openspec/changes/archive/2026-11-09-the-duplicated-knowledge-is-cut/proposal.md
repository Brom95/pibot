# The duplicated knowledge is cut

## Why

Three files hold the same knowledge and two of them are paid for in every prompt. Measured 2026-11-09 06:3x:

| duplication | the measurement | what it costs |
|---|---|---|
| `AGENTS.md` section `## Memories`: 16 dated observation entries | **26 975 B of the file's 36 224 B**, 201 of its 368 lines. The same 16 headings appear in `NOTES.md` zero times (`difflib`/substring match on the normalised heading), so the block is not a copy - it is the only copy, kept in the wrong file | injected into every run of every session in this repo; the project's own memory rule puts observations in `NOTES.md` |
| `.pi/prompts/opsx-*.md` (6 files) against `.pi/skills/openspec-*/SKILL.md` (6 skills) | 91 548 B against 105 443 B, per-pair similarity **0.93-0.96** (`difflib.SequenceMatcher`) | one workflow written twice; editing a skill leaves a stale prompt, and the drift has no signal |
| two ripwire verb maps: `.pi/skills/ripwire-verb-costs` (project, 10 962 B) and `~/.pi/agent/skills/ripwire-verbs` (global, 5 328 B) | zero identical long lines, one subject: which verb answers which question and what it costs | two skills fire on the same question; the prices sit in one, the discipline in the other |
| `AGENTS.md` rules restating the machine-wide rules file `~/.pi/agent/APPEND_SYSTEM.md` | `No real time in tests` against `Живые проверки`; `Remove duplication` against `Гигиена правки`; `Script-first tool use` against `Инструменты → Codemode` (the 200000-character cap, the heredoc trap and the cancelled-call rule are written in both); `Internet research before implementation` against the `Веб` bullet | the same obligation lives in two files and gets edited once |
| a stale mention in `AGENTS.md:98` | it names `mcp__ripwire__replace_symbol_body` and `insert_before_symbol` as the editing road; the ripwire entry left `~/.pi/agent/mcp.json` at 06:00 on 2026-11-09 and a new process declares none of those names | the rule points the agent at tools that do not exist in its session |

Out of scope, on purpose: what the six `openspec-*` skills say versus the extension that the active change
`openspec-commands-as-agent-tools` proposes. That change owns the question of which steps become tool answers;
cutting the same text twice would be its own duplication. This change only makes each prompt a wrapper around
its skill so the pair stops holding two copies.

## What Changes

- `AGENTS.md` keeps the repository contract and loses `## Memories`. The 16 entries move to `NOTES.md` under one
  dated heading, evidence and wording intact, with a pointer line left behind. Budget: the file goes under 12 000 B.
- Each `.pi/prompts/opsx-*.md` becomes a wrapper: it names the skill it drives and stops restating it. Budget:
  at most 1 200 B per wrapper, and no shared run of 60 characters with the skill.
- One verb map for ripwire survives. `~/.pi/agent/skills/ripwire-verbs` takes the measured prices, the trap table
  and the "what this measurement does not cover" section from the project skill; the project skill is removed.
  A map of a machine-wide tool is machine-wide; pibot facts are not in it.
- The four restatements are cut to one home each: the machine-wide wording stays in the global rules file,
  `AGENTS.md` keeps only what differs in this repository (named seams, the 90-second test gate, the build and
  restart commands).
- The stale mention is rewritten to name `repo_read` and `repo_edit`, which is what a session is given now.

- A check makes all five rules measurable: `tools/measure/knowledge-hygiene.py` prints the numbers behind the
  table above, and `tools/measure/test_knowledge_hygiene.py` asserts them.

## How each row was measured

| row | the command that gives the figure |
|---|---|
| `AGENTS.md` size and its `## Memories` block | `wc -c AGENTS.md` (36 224 B); `awk '/^## Memories/{f=1} f' AGENTS.md | wc -lc` (201 lines, 26 975 B); entry count `awk '/^## Memories/{f=1} f' AGENTS.md | grep -c '^- \*\*'` (16) |
| the same 16 headings inside `NOTES.md` | the python check in this change's run: normalise whitespace, take each heading's first 44 characters, test membership in `NOTES.md` - 0 of 16 match |
| prompt against skill, per pair | `difflib.SequenceMatcher(None, a[:9000], b[:9000]).ratio()` on whitespace-normalised text; sizes from `os.path.getsize`. Ratios: propose 0.94, apply 0.95, archive 0.95, explore 0.95, sync 0.96, update 0.93 |
| the two ripwire verb maps | `find ~/.pi/agent/skills .pi/skills -name SKILL.md` and the description lines; long-line intersection (`len(line) > 40`, normalised): 76 against 32 lines, 0 shared |
| the four restated rule pairs | `AGENTS.md`: `No real time in tests` 1 685 B, `Internet research before implementation` 593 B, `Script-first tool use` 1 239 B, `Remove duplication` 237 B - project side 3 754 B. `~/.pi/agent/APPEND_SYSTEM.md`: `Живые проверки` 1 928 B, `Гигиена правок` 2 780 B, `Инструменты` 8 542 B, the `Веб` bullet 311 B - machine side 13 250 B |
| the stale mention | `grep -rn 'mcp__ripwire' --include='*.md' AGENTS.md .pi/skills` - two hits, both in `AGENTS.md`: line 98 (an instruction naming tools that no longer exist) and line 253 (a journal quote inside `## Memories`, which is history) |

Nothing else in the tree names a closed road: the `mcp__ripwire__` strings under `internal/` sit in test fixtures
about underscore escaping, and `openspec/changes/archive/` keeps its text as written at the time.
