# Design

## D1 - the settle boundary is the only place a goal asks for more run

pi's own lifecycle puts the boundary before the idle signal: `agent_end` fires but «pi may still retry or
continue», `agent_before_settle` is «the final actionable boundary: it can append session entries and request one
continuation», and `agent_settled` is «final and notification-only» (`docs/extensions.md:307-360`, pi 1.5.0). The
documented shape is this change's shape verbatim (`docs/extensions.md:671-688`): return
`{ entries: [...event.entries, { type: "custom_message", content: "..." }], continue: true }`.

The extension keeps the continuation request and loses `pi.sendUserMessage(..., { deliverAs: "followUp" })`
(`goal.ts:633`). The two halves were written as one rule, and the repository's own measurement is why:
`goal-extension-carries-long-runs` 6.4 recorded «the request alone is refused (`turn_end requested continuation
without runnable model context` at 10:06:24.452)» and «the delivery alone continues the run ... a queued message
is itself more work». What that harness never tried is the documented third form: the request *with* the block
appended as an entry of the continuing run. The entry is the missing half of "runnable model context", which is
what the refusal names; a follow-up message was the way to give the run something to chew on before the entries
form was known. Tasks 1.1 measures the three forms in a throwaway harness before the extension is touched, and
the row is written so that a refused entry-form is reported as a limit of the kernel with what the reader loses,
instead of being quietly answered by sending the message again.

Why the survivor matters more than it looks: pi delivers a follow-up «only when the agent stops»
(`docs/rpc-commands.md:70-84`), so a follow-up written by the goal and not consumed by the run it was written for
waits in the queue through an abort, through `/stop`, and through a restart, and then reads as a reader message
to the next run. That is the mechanism by which a stopped goal came back, and no amount of stop-bound work in
`emergency-stop-for-runs` fixes it - a queue survivor is re-delivered after the stop has been honoured.

## D2 - the block goes to the model as an entry, and the reader keeps the two things that make it cuttable

`before_agent_start` returns the block with `display: true` (`goal.ts:421-434`) and `context` deletes the older
copies from the request (`goal.ts:438-449`). An entry of kind `custom_message` in `event.entries` carries the same
state into the continuing run, and the kernel's own example writes it with `display: false`.

An implicit goal is a goal the reader cannot see, and this repository has already named that as a failure mode:
`goal-as-core-concept` lists `the daemon reported nothing to the chat that asked` among the failures its design
exists to prevent. Two obligations answer for it and both stay. The status line names the live goal for every chat
where one runs (`goal-extension-carries-long-runs`, `The reader sees that a goal is open`), so "how long has this
been going, on what, and how many continuations" is a glance rather than an archaeology through the transcript.
The report block stays at the end of each continuation (`An open goal is continued`), so each run says what it did
and what it waits for before the next one is asked. Implicit means the supervision script is not delivered as
chat; it does not mean a long run is unaccountable.

The dedup half of `context` is kept or dropped by what tasks 1.1 measures about which copies the model request
actually carries, not by taste.

## D3 - a cut ends the chain, and the kernel already agrees

«An aborted run skips `agent_before_settle` and goes from `agent_end` to `agent_settled`»
(`docs/extensions.md:360`). After a cut nobody is asked whether to continue, and the extension's `agent_end`
handler already records the goal as `pause, aborted` (`goal.ts:575-590`). Under D1 the chain dies there, which is
what `emergency-stop-for-runs` needs `/stop` to mean, and the spec scenario that kept the goal *active* after an
abort («A continuation lost to an abort leaves the goal open», `goal-extension-carries-long-runs`) is replaced in
tasks 1.2 by the scenario that says a goal ends the chain and waits for the reader.

That replaces the armed-carry rows of `goal-close-act-and-abort-recovery` 3.1-3.6. Carrying a goal across an
abort is a reader act, not a machine act, and the Master's requirement of 2026-11-06 is that the reader's stop
ends the run: a goal that resumes itself after his stop button is a daemon that ignores him. Where the work should
be picked up, the reader says so - and his words now reach the live run through steering rather than opening a
run.

## D4 - what a restore is allowed to make live

The store keeps a goal that was paused when the process went away. The rule: loading a goal gives it back the
status it was written with, and nothing in the load path turns a pause into a run or an abort into an active goal.
That makes the day-old `paused/aborted` goal of a cancelled change inert - no block, no continuation request -
while the status line still names it, so the pile of stale goals stays visible and closable through the close act
in `goal-close-act-and-abort-recovery`. A goal is closed by a reader verdict, by its own closure guard, or by a
reader act; a restart, which is a machine act the Master asked for on the same morning, closes nothing and revives
nothing.

## D5 - observation stays, driving goes

`input`, `turn_end`, `tool_call`, `tool_result` and `agent_end` keep their jobs: they read markers, record
evidence and blockers, name waits and no-progress, and answer the reader's goal acts. What is removed is any act
that starts a model for the reader from outside the loop. The same rule is stated for the Go side, because
external supervision is a shape and not a package: `goal-as-core-concept` 3.1 asks the centre to «issue one
continuation prompt through the existing prompt queue when the agent goes idle and the focused goal is active»,
and 4.2 asks it to «present the goal block to the agent at the start of each turn». Both are annulled by this
change; the state they would move stays in the extension store, which is where `goal-extension-carries-long-runs`
already proved it works, and the centre keeps only what the interface needs to show and to cut.

## D6 - budgets are not this change's subject

`No automatic limit stops the goal` is the Master's rule (`goal-extension-carries-long-runs`, spec, row 6.5 by his
decision of 2026-11-05), and twelve continuations with `no limit` is that rule working as written. This change
adds no bound. Where measurement after D1 shows a goal still looping without a person in sight, tasks 5.2 brings
the finding to the Master as a question rather than answering it here.
