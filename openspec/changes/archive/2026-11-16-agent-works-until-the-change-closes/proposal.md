# Proposal

## Why

The reader types the push by hand. Across the twelve most recent sessions of this project, 17 of the 31 short
reader messages (40 characters or fewer) are the reader telling a stopped agent to go on — `Продолжай` four
times, `работай` twice, and `Доделывай`, `приступай`, `делай`, `Доделывай`, `Ты перестал работать`, `Ты тут?`,
`Ты остановился?`, `Ты просто завис опять?`, `По факту ждёшь` once each — and three more ask what the work is
standing on (`какие изменения еще открыты?`, `дай отчет о том, чем ты занят`). The machine ends no such state by
itself, and it cannot answer the question behind those three: `/status` today answers a state and a bound
project, and the status line carries state, project, context, tokens and session — no word about the change in
flight or how far its rows have come.

Anthropic's *Effective harnesses for long-running agents* (2025-11-26) names the same failure from the other
side: after some work is done a coding agent "would look around, see that progress had been made, and declare
the job done", and it also tends "to do too much at once". The cure it found was an artifact the agent can read
cold — a list of everything the task requires, each item with a status only a real measurement may change — plus
a harness that starts every session by reading that artifact and choosing the next unfinished item, working one
item at a time, and leaving the environment in a state a stranger could pick up.

This repository already has that artifact in shape: `openspec/changes/<change>/tasks.md`, whose rows carry a
Verify line (the test the row must pass) and, once closed, a `Measured` note (the number that was measured).
What it lacks is the rest of the harness around it. There is no answer to "which row is next, and what does that
row need", so a session re-reads the checklist by hand: over the ten most recent sessions of this project, 207
of 6 644 tool calls read a change's `tasks.md` and 51 read its proposal or design. Nothing can attach to a row
what the propose step already knew about it — which files it touches, which trap it holds — so that knowledge
dies in the context window that wrote the row. Nothing ends the agent's decision to stop: the run simply ends.
And the reader watching Telegram sees none of it.

The machine has one slot, so an agent that stops is not one worker among several resting - it is the whole
machine standing idle, and starting it again somewhere else costs a rebuild of the cache the work was growing.
The fix therefore has to be the same context window put back to work, not another agent sent to look at it.

## What Changes

- A change keeps a **work record** beside its checklist: `openspec/changes/<change>/work.json`, written only by
  this machine's tools. It carries the change's goal state (`active`, `blocked`, `paused`, with the reason and
  the session that holds the change) and, per row, what is attached to that row: the files it touches, the
  pitfalls it holds, and whether it is blocked and in whose hands. `tasks.md` stays the checklist and the
  evidence; the record is what hangs around a row.
- A new door, `openspec_work`, answers where the work stands. `next` hands the next task in one call — its title,
  its Verify line whole, everything attached to it, and the counts of what is closed and open; `state` reads the
  record; `note` attaches context to a row; `block` declares a row blocked with the hands it is in; `goal` sets
  the goal state; `ready` answers whether the change can be carried to its close at all — every open row has a
  Verify line, has context attached, waits on no still-open row of its own, and the change validates strictly.
- At the boundary where a run would finish, the extension asks pi for one more turn and carries the next task in
  it, and keeps asking while the change holds open rows. The end of that pushing is named, not counted: every row
  closed, the goal declared blocked or paused, every remaining row blocked, the reader's abort, and a question
  the reader still owes an answer to. There is deliberately no numeric cap — the reader's word on 2026-11-15.
- A fresh context window starts from the state of the work instead of rediscovering it: the first run of a
  session is handed the change, the counts, the goal state and the row that is next.
- The row listing of `openspec_query` is bounded: `limit` on `rows` and `linked` lists some rows whole and still
  counts all of them, so "show me what is open" stops carrying 40 rows into the context.
- The reader sees the same figures. `/status` adds the change the work stands on, `12/40 (30%)`, and the goal
  state; the status line gains two elements — `change` and `progress` — each with its own position and
  visibility like the five it already has.
- The propose step's rule for writing rows is written down where the CLI reads it (`openspec/config.yaml`
  `rules.tasks`) and in the two OpenSpec skills: rows are written so that each one is workable when it comes up,
  and no row waits on another row of the same change that is still open.

Nothing here is breaking: every action, argument and refusal that works today keeps working. Two rows of the
reader's visible surface do change what a chat shows by default — `change` and `progress` default to visible in
the footer, as every other element does — and a chat that hides them gets its old line back.

## Capabilities

### New Capabilities

- `change-work-record`: one record per change that says which task is next and what it carries — the goal state,
  the context attached to each row, the blockers and whose hands they are in — and the preflight that answers
  whether the change can be carried to its close.
- `change-work-continuity`: a run that stops short of a change's last row is asked to take the next one; the ends
  of that pushing are named rather than counted; a fresh context window starts from the state of the work.

### Modified Capabilities

- `openspec-workflow-access`: the open-row answer is bounded and names what it bounded; the descriptions of the
  two doors say which questions each answers and which belongs to the other.
- `message-footer-statusline`: the status line text carries the change the work stands on and the share of its
  rows closed; the element list the detail menu offers gains both.
- `statusline-element-placement`: `change` and `progress` join the canonical element order, each with its own
  submenu, position and visibility, persisted per chat.
- `telegram-bridge`: `/status` names the change the work stands on, the rows closed and their share, and the goal
  state of that change.

## Impact

- `tools/agent-extensions/openspec-core.js` — the work record: its shape, its reader, its writer, the next-task
  arithmetic and the preflight. `workbench.ts` — the `openspec_work` door, the continuation asked at the settle
  boundary, the briefing a session starts with, the bound on the row listing, and the descriptions of both doors.
  Their tests, and the file list in `tools/agent-extensions/install.sh`.
- Go: a new leaf package `internal/openspec` that reads a project directory's planning state; `internal/manager`
  (the work answer for a chat, two statusline elements, the presses that flip them, the chat document's fields);
  `internal/ui/telegram` (`statusLineFor`, `/status`, the element submenus, the wording codes); `internal/app`
  wiring. The two guard tables — `architecture_test.go` and `internal/app/replaceability_test.go` — gain a row
  for the new package.
- `openspec/config.yaml` (`rules.tasks`) and the skills `openspec-pipeline` and `openspec-artifact-writing`.
- `ARCHITECTURE.md`: the package table and the guards, with what each new edge is.
- A running bridge keeps the code it loaded: the live re-measurement happens in the process after a restart,
  which stays the reader's word.
