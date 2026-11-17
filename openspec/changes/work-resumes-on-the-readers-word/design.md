# Design

## Context

Work is kept alive today by one mechanism: at the boundary where a run would finish, the extension asks pi for
one further turn carrying the next row. Measured 2026-11-17, that boundary is never reached in this build, and
row 5.4 keeps the question of which of pi's two settle events arrives. The record beside a checklist already holds
the goal's state, its reason and the session holding it; it does not yet hold who set it or when, which is what
group 1 of this change adds. A reader's message reaches the manager and is put in front of a run with no memory
of what the conversation was for.

## Goals / Non-Goals

Goals: a reader's message resumes the work it interrupted; a block the agent named yields to the reader's word and
nothing else; the difference between an agent's block and a reader's pause is visible in prose; a session is met
with its active goal at the start of each of its runs, with the age of that goal and the way out of it.

Non-Goals: no new timer, and no waking of a conversation nobody asked to wake; no second copy of the CLI's
surface; no rule that re-opens work the reader chose to pause.

## Decisions

### Decision 1. The resume rides the reader's message, not a timer

The carrying of the next row is attached to the run that the reader's own message begins. Chosen because the
interruptions this change names have no boundary to speak at: the journal shows the host of a working run ending at
20:39:08 and at 20:50:44 while rows were open, and the pushing that lives at a run's boundary had nothing to attach
to. Rejected: the bridge noticing an unpushed goal on its own and pushing a turn - that puts a clock between the
reader and his conversation, and it would speak in chats whose work is idle for reasons the reader chose.

### Decision 2. Only a state the agent set is cleared

The record gains the hand that set a goal state and its moment, and the clearing is limited to states whose setter is
the agent. Rejected: clearing every blocked or paused goal on the reader's word - it would erase a pause the reader
chose himself, and it would clear a block whose hands are his, which is the one case where naming the hands is the
useful answer. His words on 2026-11-16 asked for the agent's judgement to yield, not for his own decisions to be
overwritten.

### Decision 3. The resume carries one row, and that row's context

The payload is the same one the boundary push already carries: the row's number, its Verify line whole, and the files
and notes attached in the record. Rejected: a counts-only briefing at resume - the requirement that added the briefing
(`A first run hears the state of the work`) states the reason itself: a session that knows the counts still has to ask
for the row, and a session that does not think to ask leaves the row unworked.

### Decision 4. The trail lives in the record, beside the checklist

The setter and the moment of a goal state go into the record that the work door owns, next to the goal's reason; not
into the checklist's text. The checklist is the reader's file of work and carries the row, its criterion and its
evidence; the record is what the tools read to know what the work waits on, and it is already the file that carries the
goal. This keeps `openspec_work` the only writer of that file, which the artifact-writing rules of this repository
already hold.

### Decision 5. Clearing is not re-opening

The clearing changes the goal state and offers the row; it does not restart a run the reader stopped. The existing
scenario that an aborted run is not restarted stays untouched, and the resume of a message and the pushing at a
boundary are one answer, not two: a reader's message that carries the next row is followed by a boundary that sees a
row in flight and adds nothing.

### Decision 6. The two states the reader sees are named differently in prose

The status line and the answer of the work door say, for a blocked or paused goal, whose hands set it: the agent's
judgement yields to the next message, the reader's own pause waits for his word. A single word (`blocked`) for both
cases is what made the reader's reprimand necessary: the machine had stopped on a state it had itself chosen, and the
reader could not see from the answer that the state was the agent's rather than his.

### Decision 7. The reminder meets a run at its start, and says how long the work has stood

A session drifts away from an active goal because nothing speaks of it between the turns: the loop that would
push at the end of a run is not reached in this build (row 5.4 names that question), and the briefing that exists
today fires once per session. So the reminder belongs at the start of each run of a session whose record holds an
active goal with open rows, and it carries three facts a session cannot guess: the goal's reason, the open row
with the context attached to it, and the age of the goal read from the record's own stamp. It is one message
handed to the run, not a second agent and not a timer: a timer would wake a conversation the reader did not ask
to wake. Rejected: repeating the whole briefing every turn, since the answer would cost more context than the work
it keeps, and a session already working the row would pay for it twice. Kept quiet: a goal paused, or blocked with
the reader's hands named, or a change with every row closed, meets a run with nothing at all.

### Decision 8. An undeclared stop is judged at the settle event that actually arrives

The rule the reader set on 2026-11-17 is that prose to him is a chosen interruption, named with a reason, and that
anything else leaves the work unfinished and tells the agent so. Judging that at pi's actionable boundary is the
natural place, and it is measured dead: no decision line from the pushing has ever reached the journal in this
build, while the settle event of the same handler does reach it (the self-restart request is made there and
appears as a pi stderr line). So the judgment belongs at the settle event that arrives: the run's end is recorded,
the goal stays active when no interruption was declared, and the notice is handed at the start of the next run
through the same path group 6 builds. Rejected: judging only when the reader's next message arrives, which lets a
whole conversation drift between his words; rejected as well, blocking the prose itself, since the harness has no
business censoring an answer, and the reader's rule is about the rest the agent takes, not about the words he
sends. Kept: one state in the record for an interruption made to speak, distinct from a block that waits on
something outside the conversation.

## Risks / Trade-offs

- A reminder every run costs context and can read as nagging -> it is one message, it names the row it hands
  instead of restating the change, and it falls silent whenever the goal is paused, blocked in the reader's hands,
  or the checklist holds no open row.
- One mechanism this change leans on is partly broken: the end-of-run boundary does not fire -> the start-of-run
  reminder and the message carry are independent paths, so groups 2 and 6 can be built and measured while row 5.4
  settles the boundary apart from them.
- Age cannot be shown for records written before group 1 lands, because no stamp exists in them -> the answer says
  the age is unknown rather than inventing one, because a measurement that guesses is worse than one that abstains.

## Migration Plan

The Go side reads the same record beside the checklist and gains fields rather than a new store, so a record
written by an older process still parses. The extension copy is installed by the same step that installs every
other extension file, and `install.sh --check` answers `same` for it afterwards. A rollback is the previous copy
of the extension: the checklist, the record and the artifacts are plain files either way.

## Open Questions

- Whether a run in a project whose active goal is held by another session should be reminded of it at all, or left
  to the session that holds it.
- Whether the age at which a reminder begins to name an age is a fixed number or something the reader sets.
