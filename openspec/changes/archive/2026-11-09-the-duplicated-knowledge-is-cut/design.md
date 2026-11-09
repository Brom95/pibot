# Design

## D1. Moving an observation is not deleting it

`## Memories` is the only place the 16 entries are written down (substring match of each normalised heading in
`NOTES.md`: 0 of 16). So the cut is a relocation: the entries go to `NOTES.md` verbatim under one dated heading
saying where they came from, and `AGENTS.md` keeps a pointer. Nothing is dropped, so the risk to check is not
"did we lose knowledge" but "will the next run find it": the pointer names the file, and `NOTES.md` already
carries dated headings a reader can search.

Where an entry describes behaviour a spec already owns (compaction waits, run interruption, the three bridge
lanes), the spec stays the durable home and the `NOTES.md` entry is what it always was: a dated observation with
its measurement.

## D2. The rule file keeps only what differs here

Four sections of `AGENTS.md` restate `~/.pi/agent/APPEND_SYSTEM.md`. The division used: a rule that would still
be true in another repository belongs to the global file or a skill; a rule that names a Go symbol, a systemd
unit, a command or a bound in this repository belongs to `AGENTS.md`. Concretely - `No real time in tests` keeps
`agentpi.AwaitingBound`, `setAgentWait` and the 90-second gate here and drops the general principle;
`Script-first tool use` loses the codemode limits (200 000 characters, the heredoc trap, cancelled calls are not
undone) and keeps nothing else, since the batching rule already has its own capability `agent-working-rules`;
`Remove duplication` is deleted as the global file carries it; `Internet research before implementation` shrinks
to the project obligation to state key findings in the plan.

## D3. A wrapper names the skill and holds no copy

`.pi/prompts/opsx-propose.md` and friends are what the bridge advertises to the reader as `/opsx-propose`, so they
cannot simply disappear. The wrapper keeps the command's frontmatter, one line of what it does, and the absolute
path of the skill to load. Measured similarity after the cut must fall under 0.20 and the 60-character shared
runs to zero - that is what the check asserts, so an edit to a skill cannot leave a stale copy of its text.

## D4. One map, machine-wide, dated

`ripwire` is installed once for the machine (`~/.local/bin/ripwire`), so its verb map belongs to the machine too.
The global skill takes from the project skill: how the numbers were got, the price table (with the 2026-11-08
and 2026-11-09 measurements and the build id), the trap list (`limit`/`offset`, `machine`, `rank_top`, the two
calls a price of an edit needs), and the limits of the measurement. The project skill's `Карта по типу вопроса`
overlaps the global sections (orient cold / find symbols and relations / price an edit / check quality); the
global wording wins and the numbers are folded into it. Then `.pi/skills/ripwire-verb-costs` is removed, which
also removes the selection clash between two skills with near-identical names.

## D5. The check is one script and one test file

`tools/measure/knowledge-hygiene.py` prints, and `test_knowledge_hygiene.py` asserts, five numbers: bytes of
`AGENTS.md` and whether it holds dated observations; per-pair bytes and similarity of the six prompt/skill pairs;
how many skills in either catalog map ripwire verbs; whether any project rule or skill names a tool the current
session cannot be given (`mcp__ripwire__`); and per-section pairs of rules that repeat across the project file and
the machine-wide file. The thresholds come from this change's table, stated as constants in the script.

The test does not wait on a clock and does not shell out to the model. It reads files. It is what closes the rows.
