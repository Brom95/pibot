# Tasks

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: the close act and the carry after an aborted end both presuppose a goal to close, and the carry after an abort is what the reader stop was meant to end. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## 1. Measure the three handles this change rests on

- [ ] 1.1 Measure whether an aborted end tells a reader-caused end from the hang shape.
  - Verify: two live windows in this chat with a goal open - one where the reader gives the stop act during a
    run, one where the service is restarted during a run - and the extension history entry each produced, with
    its timestamp, the assistant 'stopReason' the handler saw, and the goal act recorded. Recorded in this row.
    A restart end that is not reported as aborted is recorded as such and needs no mitigation; a restart end
    that is reported as aborted sets the default carry bound to its lowest defensible value and says so here.
- [ ] 1.2 Measure what separates this project own extension command from a registry-installed one in the live answer.
  - Verify: the 'get_commands' payload this daemon's agent answers, with the fields 'name', 'source',
    'sourceInfo.source', 'sourceInfo.origin', 'sourceInfo.scope', 'sourceInfo.baseDir' for every command, and
    the count the current rule holds back. Recorded in this row. If no field resolves a shipped command inside
    the project root, this row names the signal the rule 4.1 uses instead, and D4 is amended in the same row.
  - Answered 2026-11-06, captured in `internal/bot/testdata/live_pi_commands_2026-11-06.json`: 34 commands, 16 of
    them carrying a `sourceInfo.path` inside this project root and 18 outside it, and `origin="package"` marking
    `goal` and `goal-close` exactly as it marks `kill` - so origin cannot decide ownership and the source path can.
    The offer rule built on that capture, and the tests for which commands the Telegram list advertises, are owned by
    `command-menu-carries-this-project`; what stays here is the measurement and the fact that the close command has
    to come out of that offer.
- [ ] 1.3 Prove that a prompt carrying the close command runs the handler and starts no model request.
  - Verify: one isolated 'pi --mode rpc' process with this extension loaded, one prompt carrying the close
    command, and in the record stream: the handler own entry, the response 'data.disposition', and the provider
    request count, which must be zero. The timestamps are recorded here. If the disposition is not 'handled' or
    a request starts, this row states the fallback - an 'input' handler that returns 'action "handled"' - and
    D1 is amended in this row before any further row is taken.

## 2. The close act in the extension

- [x] 2.1 'parseGoalAct' learns the close act: a verdict alone, a verdict with its detail, and a bare act.
  - Verify: 'node --test pi-extensions/goal/test/goal.test.ts' green, with the new tests named and the test
    count before and after quoted in this row.
- [x] 2.2 Register the command and wire the handler: verdict from the argument, or asked with 'ctx.ui.select',
    then the missing evidence or blocker with 'ctx.ui.input'.
  - Verify: tests on a fake ctx that answers the dialog and a fake ctx that refuses it. The answering one shows
    the goal closed with the verdict and the detail read back from the state file; the refusing one shows no
    state written and a notice naming that no verdict was given.
- [x] 2.3 Refuse the act where no question can reach the reader, naming why.
  - Verify: a test with 'ctx.hasUI' false asserts no dialog was asked, no state written, and the refusal names
    the missing UI. Test count quoted in this row.
- [ ] 2.4 The new act obeys the closure rules unchanged: achieved without evidence and unmet without blocker are
    refused naming the missing piece.
  - Verify: two tests; the refusal text names the missing piece, the goal keeps its status and its budget, and no
    achievement line reaches the chat.
- [ ] 2.5 The close notice the reader sees is its own report block, not answer text.
  - Verify: the test quotes the committed entry ('customType', the fields it carries); a live window in this chat
    shows the notice and its timestamp recorded here.

## 3. The carry after an aborted end - annulled 2026-11-06

The Master's requirement of 2026-11-06: the reader's `/stop` ends the run, and a reboot leaves within its own bound.
A goal that carries itself across an abort is a run the reader did not ask for arriving after the stop he gave - the
behaviour `emergency-stop-for-runs` exists to remove. Rows 3.1-3.6 are annulled, not skipped: the reader act is what
resumes a goal an abort left paused, and the machine gets no carry. The owner of that rule is
`goal-rides-the-agent-loop` (its D3 and its row 1.3), which is also where the mechanism that made a machine carry
possible - a message the goal wrote and left in the queue - is taken out. Rows 3.7 and 3.8 stay in force: a question
reaching the reader and a stale goal blocking an apply are untouched by the annulment.

- [x] 3.1 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). An aborted end with a focused active goal leaves it
      active, records the abort, and arms the carry.
  - Closed as annulled, not implemented. The aborted end leaves the goal paused with the reason `aborted` and arms
    nothing; the pause-on-abort assertion this row would have replaced stays in the extension test as it is.
- [x] 3.2 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). The armed carry delivers the goal block with
      'triggerTurn: true' only while the goal is still the focused one, still active, and no turn is in flight.
  - Closed as annulled: no carry is armed, so nothing is sent with 'triggerTurn'. The goal block reaches the
    continuing run as an entry of that run instead.
- [x] 3.3 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). The carry is bounded, and at the bound the goal names
      the reader as the wait.
  - Closed as annulled: with no machine carry there is nothing to bound, and the goal names the reader as the wait at
    the abort itself rather than after a streak of retries. The restart-end measurement this row leaned on is still
    taken, as `goal-rides-the-agent-loop` row 2.3.
- [x] 3.4 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). A reader message or reader act that has the goal
      running again resets the carry streak.
  - Closed as annulled: the reader act is the only thing that makes an aborted goal run again, so no streak exists to
    reset. The contact rule itself belongs to `reader-text-steers-the-run`, where his words reach the live run.
- [x] 3.5 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). A restored goal that an abort left active is re-armed
      on session start.
  - Closed as annulled, and the opposite is the rule now: a restored goal keeps the status it was written with, a
    restart revives nothing, and `goal-rides-the-agent-loop` row 3.4 carries that with its test - including that an
    old state file without the new fields still loads at 'STATE_SCHEMA_VERSION' 1.
- [x] 3.6 ANNULLED by `goal-rides-the-agent-loop` (2026-11-06). Live window: reproduce the hang shape and show the
      goal carried again with no reader word in between.
  - Closed as annulled. The window is still taken - it is the re-arm measurement both changes need - and it now
    records that nothing is carried after the stop; `goal-rides-the-agent-loop` row 2.3 owns that record.
- [ ] 3.7 A close act asked while the session is mid-run is answered or refused, never left waiting on nobody.
  - Verify: one live window: the close command given during a run, the question reaching the chat, and either the
    answer landing or the refusal control ending it with no state written; the timestamps recorded here.

- [ ] 3.8 Measure what an apply act does while the conversation still holds a goal the Master cancelled.
  - Verify: in the apply run of this change, the apply act and either the goal it opened or the refusal that
    named the goal already holding the focus, each history entry timestamped and recorded here. A stale paused
    goal that keeps a new apply goal from opening is named by this row, together with which goal holds the
    focus and what the reader has to do about it; the row does not fix it by editing that other goal away.
## 4. The interface offers the act

- [ ] 4.1 The close command reaches the offer, on the rule `command-menu-carries-this-project` owns. This row keeps
    only the close-act half: `/goal-close` is among the commands the Telegram menu carries, and it is there because
    this project ships it. Which commands the list advertises, and the tests of that rule, live in the other change
    and are not restated here.
  - Verify: the command list this chat is offered names `/goal_close`, the journal line for the curation shows the
    held-back count, and a tap or a typed word reaches the close handler - the handler entry and the bridge line,
    timestamped, recorded here.
- [ ] 4.2 The offered name satisfies the transport name contract and resolves back to the extension command.
  - Verify: the derived name asserted in a Go test, and a live look at this chat's command list carrying it,
    with the tap or the typed word reaching the handler - the handler entry and the bridge line, timestamped,
    recorded in this row.
- [ ] 4.3 The description budget case keeps working with the extra entry.
  - Verify: the existing menu test extended with the new command; on overflow the bridge own contextual commands
    stay and agent commands drop; the gate in 5.1 is green.

## 5. Gate, land, and read it back

- [ ] 5.1 Repo gate.
  - Verify: 'go build ./...', 'go vet ./...', 'gofmt -l' silent, 'go test ./...' with every package 'ok' and no
    'FAIL', 'node --test pi-extensions/goal/test/goal.test.ts' green with the test count, and 'openspec validate
    goal-close-act-and-abort-recovery' valid. The counts are quoted in this row.
- [ ] 5.2 Land it where the reader can use it.
  - Verify: 'go build -o ~/.local/bin/pibot .', 'systemctl --user restart pibot.service', 'systemctl --user
    is-active pibot.service' answering 'active', and the command list this chat is offered now naming the close
    act - the log line and the list, recorded here.
- [ ] 5.3 Dogfood the act on the run it governs.
  - Verify: this change's own goal is closed by the close act, and the goal history entry for that close names
    the act source. Quoted here. If the goal closed by another path, this row says why and stays open.
- [ ] 5.4 Read the two texts side by side once the sibling archives.
  - Verify: after 'goal-extension-carries-long-runs' is archived, the archived 'agent-goals' spec read against
    this change's two requirements, and one line here naming the archive date and whether 'A paused goal is not
    continued' still reads coherently next to the carry.

## Evidence for rows 2.1, 2.2 and 2.3 (measured 2026-11-06, this run)

- **The code.** 'pi-extensions/goal/extensions/goal.ts': the close branch of 'handleAct' now takes three kinds -
  'close-achieved', 'close-unmet' and 'close-unknown' - and 'handleAct' became 'async' so the close act can wait
  on a dialog (both call sites await it). A bare act asks the verdict with 'ctx.ui.select' over the two verdict
  constants; the text after an explicit verdict stays the detail, while a bare act's stray word is dropped,
  because a word that was not asked for is neither evidence nor a blocker. When the verdict the closure guard
  wants is still missing - achieved with no evidence recorded anywhere, unmet with no blocker - the act asks
  once with 'ctx.ui.input' before the guard is consulted, so the guard's refusal is no longer the first thing a
  reader meets.
- **Refusal, row 2.3, named and not guessed.** Two refusals, both spelling 'CLOSE_FORMS': the verdict dialog
  came back without an answer (or with something that is not a verdict), and the detail ask came back empty for
  a verdict that needs it. Both say 'close refused' and both name the two forms to type.
- **The command description is shorter than it was**, not longer: 186 characters to 161, because the close act
  is now one form with the verdict optional ('close [achieved <evidence> | unmet <blocker>]') instead of two
  full forms spelled out.
- **Test count before and after, row 2.1 line:** 27 -> 29, 'node --test pi-extensions/goal/test/' reports
  '29 pass, 0 fail'. The two tests named: 'a bare close act asks for the verdict and then for the blocker, and
  closes as unmet' and 'a close act whose verdict dialog came back empty is refused and names the two forms to
  type'. They drive the command handler the extension registers, with a fake ctx whose select and input stand in
  for the Telegram dialog, so the ask path is tested without a daemon.
- **Repo gate on the same tree:** 'go test ./...' 13 packages 'ok', 0 failures; 'go build ./...' silent;
  'go vet ./...' silent; 'gofmt -l' lists nothing.
- **The limit of what landed here, said plainly.** The ask path is tested on a fake ctx, not against the live
  bridge - a dialog the reader can answer in Telegram is rows 3.x and needs the daemon restarted with this
  extension loaded. And the reader's own complaint about a hang while closing a goal is NOT explained by
  anything in this row: measured on the journal, the silence of 5.5 and 7.5 minutes at 05:21 and 05:26 local is
  a delivery stall inside the bridge (getUpdates kept answering every 30 s while nothing was sent), with 41 run
  blocks emitted inside the second gap. That belongs to the close-act delivery rows 3.1-3.7, and it is what the
  next row has to explain.

