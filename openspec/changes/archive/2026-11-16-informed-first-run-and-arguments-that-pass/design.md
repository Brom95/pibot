# Design

## Decisions

### D1. A quiet repository is briefed, and what it is briefed with

The briefing stops at the door today: `workBriefing` returns nothing when the project holds no active change, and
nothing again when the active change has no open rows (`tools/agent-extensions/workbench.ts`, the two `return null`
lines). Silence looked cheap because a session with nothing to do has nothing to be told. The transcript of
2026-11-15 measured the other side of it: inside the first 25 calls of a session that started in such a repository
sit `ls openspec/`, `cat openspec/specs/message-footer-statusline/spec.md`,
`wc -l openspec/specs/*/spec.md && grep -n '^### Requirement' …`, and the scan prints 15 shell readings of planning
files against 62 calls at the doors across its 777 calls.

Three shapes were considered. Stay silent: what is measured above. Say one line, "no open change": that tells the
session the work it expected is not there but leaves it where it was, hunting for the planning tree by hand. Say the
state, the most recent archived change with its counts, and the doors that answer the questions a blind start asks
the shell: chosen, because those three are what the wasted calls were reaching for, and all three are already in the
machine's hands - the archive listing, `core.countRows` over the newest archived `tasks.md`, and the door names the
briefing already prints.

Rejected: carrying the archived change's rows into the briefing. Its checklist holds 37 rows; the open briefing's
bound is 700 characters, and the rows are answerable in one call at the door that keeps them bounded. Rejected
likewise: briefing a spec summary into the first run. The largest spec in this repository is 153,615 characters, and
the read door already answers it narrowed and numbers its requirements.

### D2. The list of questions is a whole call; the repeated `action` is a convenience

The read door's parameter list requires `action` even when the caller gave `calls`, and the harness refuses the call
before our code sees it: the transcript above carries that refusal at `#661`, and the description already says the
action and the list may be combined. Teaching it in prose did not stop the call being made wrong, because the
refusal arrives from the schema rather than from our text, and each wrong call costs two: one to be refused, one to
be redone.

Chosen: `action` stops being required while `calls` is offered; both present keeps today's order (the call's own
action answers first, a question in both places runs once, which is what
`openspec-workflow-access / A call that asks several questions answers all of them` already states); neither present
is refused in words naming both arguments, because a call that asks nothing should say so rather than answer nothing.

Rejected: defaulting the call's own action to the first element of the list. That invents a question the caller did
not ask first, and it changes an answer shape this repository's rows rest on. Rejected: allowing the list alone and
removing `action` from the schema entirely - that breaks the combined shape the same spec requires.

### D3. The strict check is an argument on `validate`, not a second question

The CLI's strict check is `openspec validate <change> --type change --strict --json`. The work door's preflight
already runs it, and the read door was the place the transcript went looking for it and was refused (`#657`:
"action \"validate\" does not take strict"). One thing measured before writing this decision: the read door has run
that check strictly for a named item since 2026-11-09 (`openspec-core.js`, the `validate` row - "One item validates
alone and strictly", because `--all` walks every change and spec in the tree), and the strict mode is what caught
this repository's own dropped-scenario errors. The refusal was never about strict being wrong; it was about the
caller having no word for it.

Chosen: `validate` reads a `strict` argument. Set, it renders `--strict` for a named item and for a whole-tree
validation alike; set to false, it renders neither and the CLI's default verdict comes back; left out, the check
this action has always run stands. Either way the answer names the command it ran, so the caller can tell which
check answered. The flag was confirmed against the CLI's own command table (`strings` over the installed binary:
`program2.command("validate [item-name]")` carries `--strict  Enable strict validation mode` beside `--all`), so the
same word means the same thing in both shapes.

Rejected: a separate `validate-strict` action - the two-door requirement states that no question appears in both
doors' argument lists, and a second validation action is the same question twice. Rejected: making non-strict the
default - strict for one named item is a decision measured on 2026-11-09, and silently widening what "valid" means
would move the ground under every closed row that quotes it. The work door's preflight keeps its own strict run:
preflight is one question about a whole change, and its caller should not have to know the flag.

### D4. The scanner counts the pair; it does not become a second instrument

`tools/measure/session-scan.mjs` already classifies `openspec read by shell` and `tasks.md read by shell`, and
already counts calls by tool. Chosen: print two numbers beside the existing ones - the calls that went to the
openspec doors, and the shell readings of planning files - for the window asked and for the whole session, driven
through the same `walk` and `classify` the existing tests drive.

Rejected: a separate script for the pair. Two files counting the same transcript with two classifications would let
the numbers disagree with nothing to reconcile them, and the claim in `agent-tool-review` is that the next review
re-measures one number, not two instruments arguing.
