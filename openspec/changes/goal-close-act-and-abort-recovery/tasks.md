# Tasks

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

## 3. The carry after an aborted end

- [ ] 3.1 An aborted end with a focused active goal leaves it active, records the abort, and arms the carry.
  - Verify: test on the real 'agent_end' handler: the goal status after the event is active, the state file names
    the abort and the streak, and the budget is unchanged. The old pause-on-abort assertion is replaced in the
    same test, and this row says which assertion was replaced.
- [ ] 3.2 The armed carry delivers the goal block with 'triggerTurn: true' only while the goal is still the
    focused one, still active, and no turn is in flight.
  - Verify: test on a fake clock and a fake 'pi.sendMessage': the call, its content, its options; and the same
    fake showing no call when a turn is in flight or another goal took the focus.
- [ ] 3.3 The carry is bounded, and at the bound the goal names the reader as the wait.
  - Verify: tests for the bound plus one: at the bound no further carry is asked for, the pause reason is
    'waits-for-the-person', one notice reaches the chat naming the goal as waiting for the reader, and the goal
    stays open with no closure recorded. The default bound and the environment value that restates it are named
    here, together with the row 1.1 measurement that chose the default.
- [ ] 3.4 A reader message or reader act that has the goal running again resets the carry streak.
  - Verify: tests on both paths - an input event with 'source "rpc"' and a reader command act - each showing the
    streak back at zero and the next abort arming the carry again.
- [ ] 3.5 A restored goal that an abort left active is re-armed on session start.
  - Verify: a test that writes a state file carrying the abort note and its streak, starts the extension fresh,
    and shows the carry armed for that goal without a reader message; and shows an old state file without the
    new fields loading unchanged at 'STATE_SCHEMA_VERSION' 1.
- [ ] 3.6 Live window: reproduce the hang shape and show the goal carried again with no reader word in between.
  - Verify: the goal history entries and the journal lines, with timestamps, for the abort and for the carry it
    produced, recorded in this row - and the same window shows what the reader saw in the chat.
- [ ] 3.7 A close act asked while the session is mid-run is answered or refused, never left waiting on nobody.
  - Verify: one live window: the close command given during a run, the question reaching the chat, and either the
    answer landing or the refusal control ending it with no state written; the timestamps recorded here.

- [ ] 3.8 Measure what an apply act does while the conversation still holds a goal the Master cancelled.
  - Verify: in the apply run of this change, the apply act and either the goal it opened or the refusal that
    named the goal already holding the focus, each history entry timestamped and recorded here. A stale paused
    goal that keeps a new apply goal from opening is named by this row, together with which goal holds the
    focus and what the reader has to do about it; the row does not fix it by editing that other goal away.
## 4. The interface offers the act

- [ ] 4.1 'offerableAgentCommands' decides by who ships the command, on the signal row 1.2 measured.
  - Verify: a Go table test naming a registry-sourced command, a project-root-sourced one, and a path sourced
    outside the project root, each with the answer the rule gives; the held-back count still reaching the log
    line, asserted in the same test.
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

