# Work resumes on the reader's word

## Why

The pushing exists: a run that stops short with open rows is handed one more turn, and a question the reader
has not answered holds that pushing back. What the pushing does not survive is an interruption the agent did not
choose and does not repair.

Three measured cases from 2026-11-16 in this project. First, a run's process died in the middle of a change: the
journal shows the host ending at 20:39:08 and again at 20:50:44 while `restart-ends-the-host-and-stop-ends-the-bridge`
still held open rows, and the work came back only because the bridge injected its own wake-up entry - a reader's
comment arriving in the same minute would have carried no row and no context of its own. Second, the agent set the
change's goal to `blocked` on its own judgement, leaned on that state as a reason to stop, and the reader answered
with a reprimand: "какого хера ты заканчиваешь работу до завершения всех задач? goal не работает?" - after which
the goal was moved back to `active` by hand. Third, a comment or an answer that arrives while the work stands
interrupted begins a run that knows the counts of the change and the row that is next, and still has to ask the
work door for the row and its context before it can act: the context is one call away, and a session that does not
think to ask leaves the row unworked.

The reader's word on 2026-11-16 asks for both halves: an interrupted goal resumes by itself after his comment or
his answer, and a blocked state the agent declared on its own judgement yields to his word.

## What Changes

- A reader's message begins a run carrying the next row and its context whenever the project holds a change with an
  active goal and open rows and the work stopped short - including when the run before it ended by the death of its
  process rather than at its own boundary.
- **Breaking:** the reader's word clears a goal the agent set to `blocked` or `paused` on its own judgement: the
  goal returns to `active`, the reason the agent wrote is quoted in the answer, and the row that was waiting is
  offered again with its context. A block whose hands are the reader's own, and a goal the reader set himself, are
  not cleared - the answer says whose hands they are in instead.
- MODIFIED: "The ends of the pushing are named, not counted" - a block the agent named stops being a permanent end,
  because the reader's word ends it. The other ends (every row closed, no actionable row, the reader stopping a run,
  an unanswered question) are untouched.
- The work record carries who set a goal state and when, so the difference between the agent's judgement and the
  reader's instruction is a fact on disk rather than a memory of the conversation.
- The active goal is repeated where a session can hear it. Every run that begins under an active goal is met with
  the goal, the open row it stands on and the age of the goal, and the reminder names both controls: the call that
  rests the work and the call that resumes it. The reader's status line gains the age, the open row and the closed
  share, and the meeting of a run is written to the journal so it can be counted afterwards.

- **Breaking:** an answer to the reader is an interruption the agent declares, or it is not an end. An end that
  declares nothing leaves the goal active, is recorded as ended unfinished, and hands the next run the open rows
  with their criteria; a declared interruption names its reason, and one without a reason is refused. The answer
  itself is never censored: what is refused is the rest.

## Capabilities

- `change-work-continuity`

## Impact

- `internal/manager` - the run boundary that decides whether to push, the arrival of a reader message, and the
  clearing of a goal state the agent set.
- `internal/openspec/workstate.go` - reads the record and hands its shape to the Go side, which gains who set the
  state and when.
- `internal/ui/telegram/wording.go` and `internal/manager/chatwork.go` - the reader's status line names whose hands
  a block is in, and the goal reason the agent wrote is quoted when it is cleared.
- `tools/agent-extensions/openspec-core.js` - the record's goal entry gains the setter and its moment, and the work
  door's description says which blocks its own action writes and which the reader's word clears.
- No change to the CLI, the schemas, or the checklist format.
