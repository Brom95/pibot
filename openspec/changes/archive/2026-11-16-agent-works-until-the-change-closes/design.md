# Design

## Context

See `proposal.md` - Why. The constraints that shape the approach:

- `openspec/changes/<change>/tasks.md` is the CLI's own file. The CLI parses `- [ ]` / `- [x]` and nothing
  else (`openspec instructions tasks`: "a box holding only `x` counts as done… `- [~]`, `- [-]` and an empty
  `- []` read as unfinished"), and the row tick with its evidence is already this repository's contract
  (`openspec-workflow-access`, the closer, the hand-tick guard).
- The tools this repository adds to a session live in `tools/agent-extensions/`: a pure table
  (`openspec-core.js`, tested with `node --test`) and the glue pi loads (`workbench.ts`). pi's extension API
  gives the settle boundary (`agent_before_settle`: "it can append session entries and request one
  continuation"), the start boundary (`before_agent_start`: "can inject a message and/or modify the system
  prompt"), the tool hooks, and `ctx.sessionManager` (`getSessionId()`, `getEntries()`).
- The reader's side is Go: a per-chat pi process raised by `internal/agent/pi`, one centre
  (`internal/manager`), one interface side (`internal/ui/telegram`) that composes the status line from five
  elements the chat configures. The guard tests are `architecture_test.go` (per-package import rows) and
  `internal/app/replaceability_test.go` (every package belongs to a group).
- **The machine has one slot.** The reader stated it on 2026-11-15: several agents can only ever work
  sequentially, and each new context costs a rebuild of the key-value cache. So the scarce thing here is not
  parallelism but warm context: an agent that stops wastes the slot, and an agent that is started again cold -
  a fresh session, a replaced system prompt, a compaction - pays the rebuild again. Every decision below is
  read against that cost.

## Goals / Non-Goals

**Goals:**

- One place where a change's work stands: what is closed, what is next, what is attached to it, what blocks it.
- Both sides of the machine - the agent in a context window and the reader in Telegram - read that place.
- A run that stops short of the last row is put back at the work, with the work handed to it.
- Nothing about the pushing depends on remembering: a restart of the pi process, of the daemon, or of the whole
  machine loses no part of the state.

**Non-Goals:**

- No multi-agent split (an initializer, a coder, a verifier). The OpenSpec pipeline already separates those
  steps by artifact, this change keeps one agent per run, and the single slot settles the question anyway: a
  second agent cannot run beside the first, it can only queue behind it and start with a cold cache.
- No session-per-task. pi compacts within a session; the article's session-per-feature loop is not reproduced.
- No work in the bridge beyond reporting: the bridge does not decide what the agent works on, and it never
  opens a run of its own.
- No archive door: archiving stays the reader's named word (`openspec_change`, `confirm`).

## Decisions

**1. The record is a JSON file beside the checklist, not notes inside it.**
`openspec/changes/<change>/work.json` - one file per change, written only by the tools. The article's reason is
this one: a model is less likely to rewrite a JSON file wholesale than a Markdown one, and the checklist is the
file the CLI parses and the archive syncs. A row already carries two blocks (its Verify line, its `Measured`
evidence); a third - the files it touches and the traps it holds, prose that runs to lines - would make the
checklist hard for a human to read and the parser twice as clever. Rejected: indented `Context:` notes under
each row (the reader chose the sidecar on 2026-11-15; and the row-tick guard and the closer would both have to
learn a second note kind, which is how the "criterion reaches the agent in full" bug happened once).

**2. The truth is split with one seam: what a row is versus what hangs around it.**
`tasks.md`: the row, its Verify line, its tick, its evidence. `work.json`: the row's attached context, its
blocker, and the change's goal state. No fact lives in both. An entry naming a row the checklist no longer holds
is reported as stale and kept - never silently deleted, because deleting the reader's writing is the worse
mistake.

**3. The record is written by the tools and readable by the reader's side.**
The extension writes it; Go reads it. So the record is the seam between the two machines, and a session's claim
on a change is recorded there as pi's own session id (`sessionManager.getSessionId()`), which the bridge can
compare with the session file it has bound to a chat. Rejected: a new agent port that reads pi's session entries
for the state - the bridge would then derive the same counts twice, once from pi's records and once from the
checklist.

**4. One door for the work, not three.**
`openspec_work` with the actions `next`, `state`, `ready`, `note`, `block`, `goal`. The review skill's rule - a
tool is shaped like a workflow, and more tools are usually worse - decides this: the agent and the goal loop
need the same composite answer (row + criterion + context + counts + goal), and three verb-shaped tools would
each re-read the same two files. Rejected: folding these into `openspec_query`, which answers the CLI's
questions and would then answer questions the CLI cannot.

**5. `next` hands one row.**
The article's critical finding is incremental progress: work one item, leave the environment clean. A next-task
answer that lists 23 rows is the context pollution the reader asked to stop; the whole list stays reachable at
`openspec_query action=rows`, which this change bounds with `limit`.

**6. The goal of a change is a value in the record, not a memory in the agent.**
Three states - `active`, `blocked`, `paused` - each with a reason, plus the session that holds the change. The
pushing reads it and ends on it, so the end survives a process restart and is answerable to the reader without
a run. At most one change of a project holds an active goal; a second is refused naming both.

**7a. The loop keeps one warm context; it does not rotate agents or sessions.**
The single slot decides the shape of the pushing. A continuation asked at the settle boundary appends to the
conversation the model has already grown, so its prefix stays cached; a new session, a replaced system prompt
(`before_agent_start` returning `systemPrompt` rather than a message) or a fresh process would rebuild the cache
for work that could have gone on in place. That is why the briefing is injected as a message once per session
(Decision 8) and never as a prompt change, why the pushed entry is a message rather than a new run, why answers
are bounded (Decision 5, the `limit` on the row listing) so that context growth is slow enough to delay the one
thing that does cost a rebuild - compaction - and why the tool surface grows by exactly one tool and not three
(Decision 4: every added tool changes the prompt's tool section, which is paid once per session).

**7. The continuation is asked at pi's settle boundary, inside the extension, in the same session.**
`agent_before_settle` is pi's last actionable boundary: "it can append session entries and request one
continuation", and an aborted run's requested continuation is suppressed by pi itself - which is exactly the
reader's stop. The entry the boundary appends carries the next row: number, title, Verify line whole, attached
files and notes, and the counts - so the agent starts the turn without spending calls to find out where it
stood. Rejected: the bridge opening a new run per unit of work (it survives a restart of pi better, but needs
per-chat plumbing in the launcher, costs a cold process per row, and the article's session-per-context-window
gain is already largely bought here by compaction and by Decision 8); rejected: `turn_end`, which fires while
the model still has work in flight.

**8. A fresh context window is briefed once, not every run.**
The first run of a session in a project with an open change gets an injected message: the change, the counts and
share, the goal state, the next row. That is the article's "get your bearings" ritual, paid for once per session
instead of once per run. The pushed entries after it carry the state as it is then, so a later run that needs
fresh figures gets them without a briefing.

**9. No numeric cap on the pushing; the ends are named.**
The reader's word on 2026-11-15. What ends it: every row closed; the goal `blocked` or `paused`; no open row left
that is actionable; the reader's abort; an answer the reader still owes. The pushed entry itself spells out the
one call that ends the loop, so the exit is cheaper than the fight. Rejected: a cap of N pushes per run (the
reader refused it, and a cap makes the common case - a long change - stop exactly where the article says it must
not).

**10. A row stops being offered only through the record.**
The checklist gains no third marker: the CLI reads a box, and a marker like `- [~]` would read as open to the
CLI and to this repository's own row answers while reading as blocked to us. A blocked row is a record entry
naming a reason and the hands it is in.

**11. The reader's side reads the project's files; it does not ask the agent.**
A new leaf package `internal/openspec` reads a project directory: the open changes, each one's row counts and
share, its goal state and its holder. The centre answers a chat's work state from it (the project the chat is
bound to, plus the chat's bound session compared with the record's holder). The class of the new package in the
two guard tables is the core, and its import row names no project package - it is a leaf like
`internal/config`. Rejected: deriving the figures from pi's session records, which would make a file an
extension wrote the source of a figure the reader reads, and would leave the reader with no numbers when the
agent has never run a tool.

**12. Two status line elements, not one.**
`change` and `progress`, appended to the canonical element order so no existing element moves position, each
with the same position and visibility switches the five already have. One combined element would force the
reader who wants the number without the name to take both, and would put a long change name where a short
figure belongs.

**13. The rule for writing rows lives where the propose step reads it.**
`openspec/config.yaml` `rules.tasks` carries the requirement that each row is workable when it comes up and that
no row waits on a still-open row of the same change - the CLI feeds that text into `instructions tasks`, which
the tools pass through. The two skills this repository owns carry the shape of what goes into the record. The
generated `openspec-*` skills are the CLI's files and are not touched (the shell pointer already lives in the
extension for that reason). The preflight is the check: a row whose text names an open row of its own change is
named, in that change's own preflight answer, before anyone starts work.

**14. Blocked rows and the ambiguity of two changes are answered, never guessed.**
When a project holds two open changes and neither has an active goal, `next` refuses and names both with the
call that picks one. The reader's rule is "push whenever a change is open", and that rule cannot decide which of
two changes the agent should pick up by chance.

## Risks / Trade-offs

- **An unbounded pushing on a row the agent cannot close burns tokens and holds the single slot away from
  everything else the reader might ask.** → the preflight answers before work starts; the record's `block` is the
  cheap exit and the pushed entry names it; the counts and the goal state reach the reader's status line and
  `/status`, so a stalled change is visible; the reader's stop ends it, and a stopped run releases the slot.
- **`work.json` drifts from `tasks.md`.** → the tools refuse a context write for a row the checklist does not
  hold, report a record entry that names no row, and never write the checklist from a record write. A row
  retitled or renumbered by hand shows up as a stale entry in the next `next` answer.
- **The pushing is invisible in Telegram as such.** The reader sees a run that does not end. → the goal state and
  the counts sit in the status line and in `/status`; the pushed entry states that the machine made it; and
  `/stop` stays the reader's door, which pi honours by suppressing the continuation.
- **Two active changes push against each other.** → at most one active goal per project, enforced by the door;
  an ambiguous `next` is refused naming both.
- **The two new elements change what an unconfigured chat shows.** → stated in the proposal; the reader turns
  either off in the element submenu, and a chat document written before them keeps its own choices (their
  defaults are read, not back-filled).
- **An extra file in the change directory confuses the CLI.** → measured before this change was written: change
  directories already carry files the CLI does not own (`README.md`, `research-*.md`), and
  `openspec validate --strict` passes on this change with its own `work.json` beside `tasks.md`.

## Migration Plan

The installer refreshes the installed copies of the extension files (`tools/agent-extensions/install.sh`), and
the skills through `tools/agent-skills/install.sh`. A running bridge keeps the code it loaded: the restart that
picks it up stays the reader's word, and the Go side needs a rebuilt binary. Chat documents written before the
two new elements read their own stored choices, with the new elements at their defaults; no migration step.
Changes written before this one simply have no `work.json`, which every read answers as "no record".

## Open Questions

- Whether a pushed entry should also be visible as a Telegram message of its own (it is a session entry; the
  bridge renders what the run streams). To be answered from a live run after the restart, by the reader.
