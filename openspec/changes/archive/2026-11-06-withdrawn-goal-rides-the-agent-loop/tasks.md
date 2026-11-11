# Tasks

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: the rework was sound as an analysis of why the old shape failed, and it was still a goal extension, which the reader cancelled that same day. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi; the settle-boundary reading in its design.md is kept as the record of why a follow-up message must not keep a run alive. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

The measurement comes before the code, because the repository already measured that the documented continuation
form is refused on its own (`goal-extension-carries-long-runs` 6.4: «the request alone is refused»), and this
change asks the loop to do the continuation without the message half.

## 1. Bring the open changes to one rule, before any code

- [ ] 1.1 Retire the pair where it was written. In `goal-extension-carries-long-runs`, the requirement
      `An open goal is continued` now names the settle boundary as the only place a goal asks for a run and forbids
      the survivor message, the `A continuation lost to an abort` scenario is replaced by `An aborted run is not
      followed by a goal run` and `Nothing keeps a goal waiting in the queue`, `A continuation carries the goal
      block` is written as an entry of the continuing run, and rows 5.4, 6.3, 6.3a and 6.4a state the implicit
      block and the dead chain (the Master 2026-11-06: «слать goal не явным, чтобы для пользователя задачи просто
      работали столько, сколько надо»).
  - Verify: `openspec validate goal-extension-carries-long-runs --strict` passes; `grep -rn "deliverAs"
      openspec/changes/*/specs` names no requirement that asks the extension to send a goal message.
- [ ] 1.2 Annul the centre-side supervision rows of `goal-as-core-concept` and say where the state lives instead.
      Row 3.1 («Issue one continuation prompt through the existing prompt queue when the agent goes idle and the
      focused goal is active») and row 4.2 («Present the goal block to the agent at the start of each turn») get a
      line naming this change as the reason they will not be implemented as written, and the decision of 2026-11-04
      recorded as 8.1 there is amended, not deleted.
  - Verify: reading 3.1, 4.2 and 8.1 of that change, a reader who lands there without reading this change knows the
      continuation is asked at the settle boundary by the extension and that the centre prompts for no goal.
- [ ] 1.3 Annul the armed-carry rows of `goal-close-act-and-abort-recovery` (3.1-3.6) with the reason written where
      they stand, and leave its close act, idling rule and dialog question standing.
  - Verify: `grep -c "^- \[ \]" openspec/changes/goal-close-act-and-abort-recovery/tasks.md` drops by the count of
      annulled rows, and each annulment names this change and the Master's requirement of 2026-11-06.
- [ ] 1.4 Say what `emergency-stop-for-runs` may now rely on. Record in that change that the re-arm 12.3 measures
      is removed by this change, that the stop bound and the daemon valve stay there regardless, and that a goal
      rule is not a substitute for a working stop.
  - Verify: both changes cross-reference each other by row number, and neither writes the other's requirement text.

## 2. Measure the three continuation forms before touching the extension

- [ ] 2.1 In a throwaway extension harness, at one settle boundary of a run whose goal is active, try the three
      forms one per run: the continuation request with no entry; the block delivered as a follow-up message with no
      request; the request with the block appended as an entry of the continuing run. Record for each whether a
      second provider request starts, how many, and what the kernel says when it refuses.
  - Verify: the three outcomes are written in this file with the log lines and timestamps, and the entry form is
      confirmed or refuted in the kernel own words rather than by inference.
- [ ] 2.2 Record which copies of the block a model request carries. With the entry form, count the goal blocks
      reaching the model across three continuations, and compare with what the `context` dedup half removes today.
  - Verify: the numbers are written here, and the keep-or-drop decision for the dedup half follows from them.
- [ ] 2.3 Measure the re-arm live, before the change lands: start a goal, let it continue once, send `/stop`
      mid-run, and record whether a run starts afterwards and what the queue held. This is the number
      `emergency-stop-for-runs` 12.3 asks for; take it once and reference it from both changes.
  - Verify: the journal window is quoted here, with the update id of the stop, the idling notice and either the
      next `agent_start` or its absence.
- [ ] 2.4 Measure what the reader receives per continuation today: count goal block messages and report blocks in
      the chat across three continuations.
  - Verify: the counts and one example of each are quoted here.

## 3. Move the goal into the loop

- [ ] 3.1 Ask for the continuation at the settle boundary only, in the form 2.1 confirmed, and delete the
      `pi.sendUserMessage(..., { deliverAs: "followUp" })` half. No timer, no `turn_end`, no `agent_start` and no
      reader-side path writes a message to keep a goal alive.
  - Verify: red-first unit test in `pi-extensions/goal/test/goal.test.ts` - a settle boundary with an active goal
      produces one continuation request and zero messages written by the extension; the same test proves a cut
      produces neither.
- [ ] 3.2 Deliver the block as an entry of the continuing run, not displayed, and settle the dedup half of `context`
      by what 2.2 measured.
  - Verify: a test asserts the block reaches the continuing turn as an entry and that no chat message carries it;
      the token count of one entry is recorded here.
- [ ] 3.3 Make a cut the end of the chain: an abort leaves the goal paused with the reason `aborted`, no
      continuation is asked or delivered afterwards, and the status line says so.
  - Verify: a test asserts the state after an abort, and the live run of 2.3's scenario repeats with no further run
      and no queue survivor.
- [ ] 3.4 Make the load path inert. A restored goal keeps its stored status; nothing turns a pause into a run.
  - Verify: red-first test - save a goal paused as `aborted`, reload, assert the status and that no continuation was
      requested; same for a goal whose change has no open rows left.
- [ ] 3.5 Take the driving out of the Go side. Find whether the centre or the bridge re-prompts for a goal today
      and remove it; keep the reporting and the cut that reads the goal state.
  - Verify: `grep -rn "goal" internal/pi/manager.go internal/manager` shows no path that sends a prompt or a
      follow-up because of a goal state, and the report, status-line and stop paths still read and act on the state.
- [ ] 3.6 Keep the observation half intact. `input`, `turn_end`, `tool_call`, `tool_result`, `agent_end` go on
      recording evidence, blockers, waits and no-progress, and the reader goal acts keep working from chat.
  - Verify: the existing goal test suite passes unchanged apart from the rows this change rewrites.

## 4. What the reader keeps while the goal works unasked

- [ ] 4.1 The status line names a live goal, a paused one with its reason, and the count of continuations, on every
      surface that carries goal state today.
  - Verify: the surfaces and their goal line are listed here after the run of 4.4, and a test covers the goal
      element of the status line.
- [ ] 4.2 The report block that closes a continuation names what the run did, what it waits for and that the goal
      goes on, in the wording already specified for goal reports.
  - Verify: the block is asserted by a test and shown in the dogfood record of 4.4.
- [ ] 4.3 The reader's acts still land: pause, resume, close, and a message that answers a named wait resume a goal
      that waits for him, with that contact reaching the live run through `reader-text-steers-the-run` where one is
      going.
  - Verify: each act measured live in 4.4, with the elapsed time from his message to the run that acts on it.
- [ ] 4.4 Dogfood the loop: open a goal on a small real task, let it continue at least twice with no reader input,
      send a mid-run message, stop it, restart the daemon, and read the chat afterwards.
  - Verify: this file holds the timestamps, the number of runs started per settle boundary (never two), the count
      of goal block messages the reader received (zero), the behaviour across the restart, and the state after `/stop`.

## 5. Gate and report

- [ ] 5.1 Run the repo gates: `go build -o /tmp/pibot-check .`, `go test ./...`, `bun test` in
      `pi-extensions/goal`, `openspec validate --all --strict`.
  - Verify: every command exits 0, and `openspec validate --all --strict` is clean for all four changes this work
      touches.
- [ ] 5.2 Where 2.1 refutes the entry form, or where a goal still loops with no person in sight after 3.3, state it
      as a limit of the kernel and name what the reader loses, and bring the choice to the Master through the
      question bridge rather than answering it with an automatic bound.
  - Verify: this file holds the finding, the kernel own wording, and the question put, or the row is struck with the
      evidence that neither case arose.
- [ ] 5.3 Rebuild and restart the service the ordinary way and prove the daemon is live with the new loop.
  - Verify: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, `systemctl --user
      is-active pibot.service` returns `active`, and the journal shows a goal continuation after the restart with no
      goal block message and no survivor run.
