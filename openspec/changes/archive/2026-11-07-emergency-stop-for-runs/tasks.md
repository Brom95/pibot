# Tasks

- [x] 1a. Partial measurement, 2026-11-03, recorded as partial because a search that finds nothing is not an answer. Searching the code for `"/stop"` and for `handleStop` returned no hit in any Go file: the stop command is not spelled that way in this tree, and the only drain-named code found is `drainWindowEnvVar` / `drainWindowFromEnvironment` / its use in `internal/app/app.go:79,87,101,116`. Locating the real command path (menu callback names, the command table, whatever the keyboard rows send) is still owed before any claim about ordering is made. Two background delegations launched to do this research both failed at their own process boundary - the child session was never created ("No project session found with id ...", then aborted), twice with the same shape - so this route is dropped, not retried a third time: it is a fact about the harness channel, not about the bridge. The research is owed inline.
  - Closed 2026-11-07 by the inline research this row asked for, not by this row's own search: the command path is
    `stopCommandName` / `restartCommandName` in `internal/bot/bot.go` (the command switch of `HandleMessage`), the
    inline press is `case "stop":` in `HandleCallbackQuery`, the start-screen row is `HandleNavAction` with
    `tui.StopActionCallback()` / `tui.RebootActionCallback()`, and the drain lives in `internal/manager/drain.go`
    with `internal/bot/drain.go` as its interface half. Every claim about ordering made later in this change is made
    against those files and against the journal, and `research.md` carries the frame-level measurements.
- [x] 1b. Journal window named, and it was empty of the events asked for. `journalctl --user -u pibot.service --since 2026-11-03 20:00 -n 3000` filtered for `/stop`, `/reboot`, `/restart`, `drain`, `abandon` returned only echoes of my own streamed text plus one `emit run_end chat=123456789 draft="4"` at 22:20:44 and two `sendRichMessage` lines - no stop command, no drain decision, no abandoned run in that window. No latency number exists to report from it, and none is invented; a wider window is owed, and a bounded one, because a full-day journal read on this machine measured 100 seconds and is what killed the first delegation attempt.
  - Closed 2026-11-07 by the bounded window the row asked for: 2026-11-06 07:08:24–07:13:01, quoted frame by frame in
    `research.md` and in row 12.0 below - five `/stop` echoes, one `abort` asked at 07:09:14, the window closing at
    07:12:59 with 4 min 18.7 s of standing still. The latency number this row said did not exist now exists.

- [x] 1. Research pass, required by `AGENTS.md`: read pi's abort semantics (`internal/pi/vocabulary.go`, `internal/pi/manager.go:1369-1389`, pi RPC docs and source) and Telegram's rules for a command arriving while a message edit is in flight. Write the findings into `research.md` of this change before touching code.
  - Verify, done 2026-11-06 and 2026-11-07: `research.md` of this change, landed in `7229e91` ("emergency-stop-for-runs: land the measured research and the rows it rewrote"). It carries pi 1.5.0's `abort` semantics measured on a live `pi --mode rpc` process in four shapes, the `extension_ui_response` blocking rule read off `docs/rpc-extension-ui.md:7`, the two cut orders and what each does to the run, and Telegram's `getUpdates` offset rule for an update the working side has not finished.
- [x] 2. Measure the real delay: send `/stop` during a live run, read the journal timestamps between the update arriving and the abort call, and state the number in `research.md`. Record which of the two candidate causes the evidence supports.
  - Verify, quoted in row 12.0 and in `research.md`: the five `/stop` updates at 07:08:24-07:08:46, the `abort` frame asked at 07:09:14, the drain window closing at 07:12:59 - **4 min 18.7 s** from the request to the door. The candidate cause the evidence supports is neither of the two the row started with: it is not pi refusing to cut a tool, and it is not the command being dropped. It is (a) pi parked in an `extension_ui_response` the reader had stopped answering, which `abort` alone cannot interrupt, and (b) the stop update itself being handed to the working side that sits parked inside the send waiting for that run.
- [x] 3. Write the failing test first (`AGENTS.md` bugfix order): a test in `internal/bot` that a stop command against a busy chat reaches the stop path, and a test in `internal/pi` or `internal/manager` that a stop requested while a run is in flight is honoured.
  - Verify: `TestAStopAgainstAChatWhoseRunIsInFlightReachesTheStop` and
    `TestEachShapeOfEachEmergencyControlReachesTheOneHandler` (both `internal/bot/emergency_stop_test.go`) drive a
    `/stop` at a chat with an open run and read the cut back at the centre port. On the centre side,
    `TestTheStatusLabelDoesNotDecideWhetherARunIsCut` and `TestADetachedChatIsStillCuttable`
    (`internal/pi/emergency_stop_test.go`) ask for the cut of a run in flight; the first of these was written red
    against the behaviour this change replaces - `Manager.Abort` consulted `Session.Status` and refused a run the
    label did not call `running`, which is the bug the row names. The adapter half of the same claim is
    `internal/agent/pi/cut_test.go`, landed in `981e0da`.
- [x] 4. Recognise the stop before the run-specific handling in the command path, so a busy chat is not a reason for the stop to wait.
  - Verify: the recognition happens before the handler chain, in the poll loop's choice of working side -
    `Bot::controlLaneUpdate` (`internal/bot/bot.go`) hands an emergency control to the side that never waits for a
    run. `emergencyControls` and `emergencyControlOf` read both grammars of both controls, so the typed command and
    the tapped button cannot drift out of the rule separately. `TestAnEmergencyControlIsNeverHandedTheSideThatWaitsForARun`
    pins the two shapes of each control onto the fast side and keeps an ordinary prompt, `/restart`, a settings press
    and a project press on the side that may wait.
- [x] 5. Make the stop apply to the run in flight, not only to a session already marked `running`, and say in one line what the stop did and what happens to a draft that was mid-delivery.
  - Verify: the centre's `Manager.CutRun` (`internal/pi/emergency_stop.go`) looks the session up in both pools and
    never reads the status label to decide whether to cut (`TestTheStatusLabelDoesNotDecideWhetherARunIsCut`), and it
    leaves the `running` label to the run's own ending (`TestACutLeavesTheRunningLabelToTheRunsOwnEnd`). The line is
    `tui.StopNotice` over `contract.RunStopFact` (`internal/ui/telegram/wording.go`): one of four outcomes, the clause
    about the draft that became a message only when a draft became a message, and the count of the agent's own
    questions the cut released. `TestAStopNoticeNamesWhichOfTheFourStopsHappened`,
    `TestAStopNoticeSaysWhatBecameOfWhatTheReaderHadAlreadySeen` and
    `TestAStopNoticeCountsTheQuestionsTheStopClosed` hold those three in the bridge; `TestNoStopNoticeClaimsTheRunEnded`
    holds the tense over the table.
- [x] 6. Full verification (`go test ./... -count=1` green with golden tests untouched, `go vet` clean, `-race` with 0 warnings, `go test . -count=1` for the guard), then a direct rebuild and restart (`go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`) and one live `/stop` against a running agent, with the journal timestamps read back as the proof of the new delay.
  - Gates, run 2026-11-07 over the tree this change leaves behind, are quoted in row 12.9: every package `ok`,
    `-race` clean on the four it touched, `gofmt`/`go vet` silent, both changes valid.
  - Rebuild and restart happened on this machine on 2026-11-07: the running process is
    `vcs.revision=7ee7ae2b1776bd15d40694fba2238576ecbd2008` (`readlink /proc/<ExecMainPID>/exe`, pid 680599 at
    the window below), built from the committed emergency work.
  - The live window, chat 123456789, an agent mid-run inside a `bash` tool call:

    ```
    18:42:17 pibot: telegram update id=988562383 kind=message chat=123456789 text="/stop"
    18:42:18 bot: delivered chat 123456789 method=sendRichMessage notify=false      # the draft became a message
    18:42:18 pibot: emit run_error chat=123456789 draft="1" text="Request was aborted"
    18:42:18 pibot: agent event chat=123456789 type="agent_settled"
    18:42:18 pibot: telegram call ok: method=sendMessage status=200 answer=479 bytes  # the outcome line
    ```

    The delay the row asks about is the whole of it: **under a second** between the update arriving and the run's
    end plus the line the chat reads - against the 4 min 18.7 s a stop used to cost, and it arrived while the
    run was still streaming, which is the lane routing of row 8 doing its work.
- [x] 7. Give the centre's drain an immediate give-up: the states it already keeps, reached without spending the grace phase or the delivery wait, and a restart request that fires after that give-up. Write the failing centre test first - a reboot against a run in flight must reach the abandoned state and the door in one handling pass, where a held restart must still spend its window. (`layered-module-architecture` 6.4 is ticked and the centre drain with the restart door is in the tree as `internal/manager/drain.go`, so the gate this row carried is open. What is still owed here is 12.5's re-tune: an immediate give-up that lands on a cut the kernel ignored is 12.4's valve.)
  - Verify: `Drain::RequestReboot` (`internal/manager/drain.go`) reaches the naming, the cut, the give-up and the door
    in one pass. `TestARebootReachesTheAbandonedStateAndTheDoorInOnePass` measures it against `drainWindow`'s grace,
    and `TestARebootReachesTheDoorInOnePassWhereAHeldRestartNeverReachesIt` is the comparison the row asked for - and
    it reads worse than the row expected: a held restart behind a run that never settles does not merely spend the
    window, it **never reaches the door**, because `RequestRestart` states that the drain window is never how a restart
    gets issued. That is the deadlock the reader of 2026-11-06 07:09 stood in, now held as a test.
    `TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain` keeps the give-up inside the conversation the reader named,
    and `TestARebootAgainstAChatWithNothingInFlightStillAsksTheDoor` and
    `TestARebootWhileAShutdownIsUnderwayNamesTheOrderItRefused` hold the two ordinary shapes.
  - What stays owed is the half the row's own parenthetical names: 12.5's re-tune and 12.4's valve, which are rows of
    their own and remain open. This row's give-up is honest about it: it stops waiting, it does not claim the kernel
    ended the run.
- [x] 8. `/reboot` recognised before the run-specific handling; one emergency keyboard row carrying `/stop` and `/reboot`; `/restart` left as the held path; and the refusal for a process the root did not declare restartable carrying the door's own reason.
  - Verify: `rebootCommandName` and `Bot::handleRebootCommand` (`internal/bot/restart.go`); the start screen's fifth row
    carries `🛑 Стоп` and `♻️ Перезапустить сейчас` side by side
    (`TestTheStartScreenCarriesBothEmergencyControls`, and the row ceiling `tui.MaxRows` is asserted in the same test);
    each control reaches its handler from either of its shapes (`TestEachShapeOfEachEmergencyControlReachesTheOneHandler`);
    `/restart` is still held over the same run in flight while `/reboot` is issued
    (`TestARebootAgainstAChatWhoseRunIsInFlightIsNotHeld`); and a refusal carries the door's own reason
    (`TestARebootFromABridgeNobodyWiredToADoorSaysItCannotReachTheRestart` for no door, and `tui.Failure(tui.RestartFailed, err)`
    for a door that said no). Both names are registered in the contextual menu
    (`internal/telegram/commands.go`), described by what each does with a run in flight, and the command-name guard in
    that package was told about `/reboot` with the row it belongs to.
- [x] 9. Finish the standing rebuild routine in `AGENTS.md` and set the two emergency controls beside it. The rule this row was written to drop is already gone: since 2026-11-03 the file carries "rebuild the binary and restart the service" in the Master's own words, with `systemctl --user is-active` read back and the installer kept for the unit, the token and the drain constants. What this row still owes is `/stop` and `/reboot` written as the way to reach a running process without rebuilding it, and a re-read of the second home of this claim - `openspec/specs/telegram-bridge/spec.md`, the requirement a reinstall does not cut the reply in progress - against whatever the emergency rows finally build.
  - **Located, so this task is not shot at a guess when it is applied.** The rule is the file's second section: the heading "After editing code — reinstall the daemon" is at `AGENTS.md:5`, the standing sentence is at `AGENTS.md:9`, and the lines that follow carry the `systemctl --user is-active` read-back and the two daemon-path rules that stay. A second home exists and this task does not touch it: `openspec/specs/telegram-bridge/spec.md:1328`, the requirement "A reinstall does not cut the reply in progress", which is about a reinstall *not cutting an answer* and is a different claim from the standing rule this task removes.
  - **Re-read 2026-11-04, and the line above is what changed.** The heading this bullet located as "After editing code — reinstall the daemon" is now "After editing code — rebuild the binary and restart the service", and the file's own commands are `go build -o ~/.local/bin/pibot .` and `systemctl --user restart pibot.service`. The measurement this bullet recorded stays as the map of where the claim lives; only the rule it described moved. `pi-kernel-and-own-extension-set` 9.2 edits the same file for the kernel routine, so whichever row lands second re-reads the file instead of overwriting it.
  - Verify, closed 2026-11-07: `AGENTS.md` now carries a section of its own, "Reaching a running daemon without
    rebuilding it", with `/stop`, `/restart` and `/reboot` named by what each does with a run in flight, their tap
    twins on the start screen, and the standing instruction to use them before rebuilding - `/reboot` costs a restart
    with no build, a rebuild costs the drain window on top of it.
  - The second home was re-read as this row asked, and the two claims do not collide: the requirement
    `openspec/specs/telegram-bridge/spec.md:1364` "A reinstall does not cut the reply in progress" speaks of a stop
    signal reaching the **process**, and a signal still drains every conversation in flight through `Drain::Finish`
    unchanged. `RequestReboot` gives up on the one conversation the reader named - and gives up on it by telling that
    chat what was cut, which is what the requirement is protecting in the first place. Every other chat keeps its
    grace and its delivery, held by `TestARebootLeavesAnotherChatsAnswerToTheOrdinaryDrain`.
- [x] 10. Verify the two controls hold, in mocks, and read back what was already pressed: `/reboot` issued mid-run ends that run inside one handling pass (measured against the 4m0s case recorded in `layered-module-architecture` 6.8), the daemon returns active on the same state file, and the chat's one line says what was cut. `/stop` measured the same way.
  - **The `/reboot` half is quoted, pressed by the Master on the emergency row at `20:58:46`,** with the full
    window in 12.6: one handling pass, a new `active` process three seconds later, and the chat told what was
    cut. The 4m0s figure of `layered-module-architecture` 6.8 is answered by those three seconds rather than
    argued with.
  - The `/stop` half is held in mocks, and the window this row used to wait for is retired with the rule the
    Master set on 2026-11-07 («давай завязывать с такими сложными живыми проверками. пишем хороший юнит тест
    с моками и этого достаточно»): `TestAStopAgainstAChatWhoseRunIsInFlightReachesTheStop`,
    `TestAStopNoticeNamesWhichOfTheFourStopsHappened`, `TestACutAnswersTheQuestionTheRunIsParkedIn`,
    `TestAnUnacknowledgedCutIsAFactWithinItsOwnBound`, `TestARunThatIgnoresTheCutLosesTheProcessThisBridgeOwns`,
    `TestAStopTheAgentDidNotAcknowledgeKeepsTheRunRecordOpen` - 12.7 names what each of them holds. The reboot
    half is held by `TestARebootReachesTheAbandonedStateAndTheDoorInOnePass`,
    `TestARebootReachesTheDoorInOnePassWhereAHeldRestartNeverReachesIt` and
    `TestARebootAgainstAChatWhoseRunIsInFlightIsNotHeld`, and both controls reach the same handlers from the
    start screen through `TestTheStartScreenCarriesBothEmergencyControls` and
    `TestEachShapeOfEachEmergencyControlReachesTheOneHandler`.

## 11. Reconciliation with `pi-kernel-and-own-extension-set` - rows removed 2026-11-06

> That change was withdrawn on 2026-11-06. The four rows this section held waited on a collision or a provisioning that
> either resolved on its own or will not arrive, so they are removed rather than ticked. What is true of this tree now:
> - 11.1's collision in `AGENTS.md` is settled. The file carries one rebuild routine - "After editing code - rebuild the
>   binary and restart the service", `go build -o ~/.local/bin/pibot .` and `systemctl --user restart pibot.service` - and
>   no second writer of that section exists, so row 9 edits one routine rather than reconciling two.
> - 11.2's and 11.4's readings named a home and a pinned kernel this project will never provision: the daemon runs the pi
>   the machine carries (`~/.local/bin/pi`). Rows 1, 6 and 10 cite that pi and its version, and name nothing else.
> - 11.3's question - what reaches the agent about a background unit whose own tool called the stop - has no subject on
>   this machine, because nothing starts background work (section 6 of `background-work-visibility`, itself withdrawn
>   2026-11-06: `openspec/changes/archive/2026-11-06-withdrawn-background-work-visibility`). Row 7 keeps
>   its own wording about the drain states reached without the grace phase, and carries no notification duty.

## 12. Measured 2026-11-06: the cut is asked and never lands (rows written the same day)

- [x] 12.0 Record the live evidence that this section is written from.
  - Verify, done the same day: `journalctl --user -u pibot.service` for 07:08:24-07:13:01 quoted in the proposal
    (`/stop` answered five times while the run kept going; `abort` asked at 07:09:14 and the window closing at
    07:12:59 with `4m18.7s` of standing still; systemd SIGKILLing `ripwire`, `npm exec duckdu`, `sh` and
    `node-MainThread`), plus pi's own `abort` and `abort_bash` semantics read off
    `~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs/rpc-commands.md:94-105`
    and `:511-520`.
- [x] 12.1 Prove what pi's `abort` does to a run sitting inside a tool call, and what `abort_bash` does to it.
  Measured on pi 1.5.0 (the pi this machine carries, `~/.local/bin/pi --version`), one isolated
  `pi --mode rpc` process in this repository, cwd = the project, child in its own process group, session
  kept, model `qwen3.8-flash-next-unsloth-ud-iq3_xxs`. Four shapes, quoted frame by frame in `research.md`:
  - a run inside the built-in bash tool, `sleep 90`, five seconds in: `abort` lands in **10 ms**, and it ends
    the bash call itself (`tool_execution_end ... isError:true durationMs:5001`, text `Command aborted`)
    three ms after the frame went in — `abort_bash` was not sent and was not needed.
  - the same run cut with `abort_bash` then `abort`: the `abort_bash` response comes in 1 ms, the tool ends
    2 ms later, the `abort` response 7 ms after it was sent. Same two frames either way.
  - a run inside the **codemode** sandbox running a 90 s busy loop: `abort` lands in **4 ms**,
    `isStreaming: false` three seconds later.
  - a run parked in **`ask_user_question`**, the reader not answering: `abort` **never lands**. After the cut
    frame pi emitted nothing at all for 93 s; `get_state` then read `isStreaming: true`, `pendingMessageCount: 0`.
    185 frames in the session, two after the cut, and one of those two is the probe's own `get_state`.
  Which command the bridge has to send first, then: **none of them** — `abort` alone is enough for a bash
  call, and `abort_bash` before it is dead weight. The command the bridge has to send is `abort` **together
  with the `extension_ui_response` that unblocks a dialog**, because `docs/rpc-extension-ui.md:7` says the
  dialog methods "block until the client sends back an `extension_ui_response` on stdin with the matching
  `id`", and a blocked dialog gives `abort` nothing to interrupt. This is the live wedge of 2026-11-06
  07:09-07:13 (4 min 18.7 s of standing still) named: it is not pi refusing to cut a tool, it is pi parked
  in a question the reader stopped answering.
  Two orders measured for that, and they are not equivalent. `abort` outstanding, then
  `extension_ui_response {id, cancelled: true}`: the tool ends, the run ends, `agent_settled aborted:true`
  and the `abort` response **6 ms** later, `isStreaming: false`. Cancel alone, `abort` three seconds later:
  the tool returns, the run **continues**, and the model reads the cancellation as an answer — its thinking
  was *"'User answered your questions' means the questions where answered"* — it writes a turn with a
  thinking block and **no text**, and settles `aborted:false`. That is an ending that owes a report: a
  closing ask driven for a run the reader stopped, and after `carry-agent-questions-to-the-interface` 8.5, a
  boot that re-drives the same ask from the record. The cancel belongs to a cut and must never be sent alone.
  Frame evidence and the doc citations are in `research.md` of this change; the drivers and full frame
  streams are under `tmp/` (gitignored): `pi_abort_probe.py` (bash, two orders), `pi_abort_probe2.py`
  (codemode, parked ask), `pi_abort_probe3.py` (the two fix orders).
  - Verify: one isolated `pi --mode rpc` process in this repository, started with this project's settings; a
    prompt whose tool call sleeps past the observer's patience; then `abort` alone, and separately
    `abort_bash` then `abort`. Quoted here: the frame sent, the response frame with its timing, the stream events
    between them, and whether the run reached idle. The row states which command the bridge has to send first,
    and the pi version the answer belongs to.
- [x] 12.2 Give the cut its own deadline, and make an unacknowledged cut a fact rather than silence.
  - Verify, landed in `981e0da` ("cut a run the way pi can actually end one: abort first, then the question it waits
    on"): `Client.Cut(ctx, why, ceiling)` (`internal/agent/pi/client.go`) takes the bound from whoever asks, sends
    `abort` while it is outstanding, then the cancellation frames of the dialogs the run is parked in, and answers
    `ErrCutUnacknowledged` when no acknowledgment arrives inside that bound. `TestAnUnacknowledgedCutIsAFactWithinItsOwnBound`
    is the row's red, and `TestAReadIsStillBoundedAsAReadAndACutAsACut` proves the ordinary RPC ceiling still bounds
    `get_state` and the rest of the reads - the cut is a class of its own, not a longer timeout. The centre maps that
    fact to `CutUnacknowledged` (`internal/pi/emergency_stop.go`), which is the outcome the interface words as "the
    agent did not confirm the stop", and no path that is not cutting writes a cancellation
    (`TestNoCancelGoesOutOnAPathThatIsNotCutting`, `TestTheReadersLateAnswerIsNotWrittenAfterACut`).
  - Verify: the failing test first - a session whose `abort` response never arrives is reported as "the cut was
    not acknowledged" within its own bound, and that bound is not `rpcTimeout`. Then the adapter change, with a
    test asserting the ordinary RPC ceiling still bounds `get_state` and the rest.
- [x] 12.3 Measure the re-arm, and state which change ends it.
  - Verify: one live window on this machine as it stands: `/stop` against a running agent, the journal lines of
    the ended run, and the lines of any run that starts after it, timed. Nothing in this tree re-arms a run any
    more - this repository's own goal plugin was deleted with the goal pair on 2026-11-06 and the reader removed
    `pi-goal-x` from `~/.pi/agent` - so the row's answer is either the kernel's own continuation, named from the
    journal, or the measured statement that no re-arm is reachable here. Rows that used to own the behaviour are in
    `archive/2026-11-06-withdrawn-goal-rides-the-agent-loop`; this row adds no goal rule of its own.
  - Measured on this machine 2026-11-07, the live window of row 6: the cut's own end is
    `18:42:18 emit run_error "Request was aborted"` then `agent_settled`, and **nothing in that process started
    another run** - no `agent_start`, no `turn_start` - through the next 35 s up to the stop signal at 18:42:53.
    The one run the journal then shows beginning is in the *new* process at `18:45:38`, and it began because the
    reader sent a message. The measured statement this row asked for: **no re-arm of a cut run is reachable on
    this tree** - the kernel does not continue it, and nothing in the bridge does.
- [x] 12.4 The reserve valve: a run the kernel will not end is ended by the daemon.
  - Tests and implementation went in together, because this is behaviour a row of this change asks for and not
    a bug being reproduced (`AGENTS.md`, "Bugfix workflow"). Four of them, in `internal/agent/pi/cut_valve_test.go`,
    against **real children** - the claim is about a process, so the stand-in is the shell-script pi the tree
    already starts for a dead agent:
    - `TestARunThatIgnoresTheCutLosesTheProcessThisBridgeOwns` - the ceiling 600 ms, the cut answers
      `ErrCutUnacknowledged` inside it, the send waiting on the child comes back `ErrProcessGone`, the child is
      gone. Measured: 0.70 s for the whole window.
    - `TestAClosedValveLeavesTheAgentsProcessStanding` - the same cut with the valve shut names the same fact and
      touches nothing: the child lives, the run's own send is still waiting, and only a retirement ends it.
    - `TestTheValveEndsOnlyTheConversationItWasAskedAbout` - two children, one cut: the other conversation's
      agent answers `kill(pid, 0)` with 0 and its sender is still parked when the first cut is over.
    - `TestAChildThatIgnoresTheAskGetsTheHardSignalInsideTheRoomItWasGiven` - a child that traps SIGTERM is
      escalated to SIGKILL, and the whole cut still lands inside the 900 ms ceiling: the valve's room is taken
      back from the ceiling, not added to it.
  - The mechanism: `Client.Cut(ctx, why, ceiling, valve)` - the ceiling covers the acknowledgement **and** the
    valve, `cutValveEscalation` being the room kept back for it; `Client.killUnresponsive` ends one process group,
    asking it first (a pi that answers SIGTERM closes its own MCP children, which is what row 13.5 of the
    archived change bought), and says whether a process was there to end at all, so the bridge never claims a
    kill it did not perform. `endChildGroup` is one helper with a grace parameter instead of two copies.
  - **Where the valve stays shut, and that is the centre's call**: `Session.cutValveOpen` - a session whose
    compaction clock is running says no. `TestTheValveIsShutWhileTheCompactionClockRuns` holds the boundary
    between two promises this bridge has made: the reader's stop, and a compaction the bridge promised to wait
    out (11 min 10 s of local summary work on this machine, nothing can resume it). The clock that answers is
    the one already driving the announcement the reader sees, not a second opinion of it.
  - The outcome value does not change: an unacknowledged cut stays `unacknowledged` after a kill, because the
    agent never said the run ended and a kill this bridge performed does not put words in its mouth. The kill
    itself goes to the journal, in the error's own words.
- [x] 12.5 Re-tune the drain window so standing still stops being the mechanism.
  - The numbers, decided before the code moved: **grace 15 s**, **cut bound 30 s**, **delivery wait 30 s**, so the
    give-up sits **75 s** after the drain begins; **window 2 min** (was 4) and the installer's pair **120 s window /
    180 s stop deadline** (60 s of margin, unchanged). The healthy acks are milliseconds (4-10 ms, case F), so the
    30 s of the cut is a verdict and not patience; the window's remaining purpose is an answer whose delivery is
    already in the water, and 45 s past the give-up point is more than a delivery needs.
  - Tests, `internal/manager/drain_test.go`: `TestARunThatIgnoresTheCutIsGivenUpOnAtTheCutBoundPlusTheDelivery`
    (give-up at grace + cut + delivery, and not at the window end), `TestADrainDoesNotGiveUpWhileTheCutIsStillInsideItsBound`
    (a cut that spends its whole bound and then settles leaves nothing to give up on),
    `TestTheCutBoundSitsInsideEveryWindowTheBridgeAsksFor` (the default window holds the point, and a
    millisecond window fits its waits in the stated order: the grace, then a stated delivery, then the guessed cut
    in the leftovers). A run that is still answering keeps its grace in `TestADrainWaitsOutItsGraceBeforeAskingToEndTheRun`,
    and an answer in the water keeps the whole window in `TestADrainKeepsTheWholeWindowForAnAnswerThatIsStillArriving`.
  - One number, two layers: `DrainWindow.Cut` is the centre's, `pi.DefaultCutWait` is the wait the cut itself keeps,
    and `TestTheDrainsCutBoundIsTheWaitTheCutItselfUses` in `internal/app` refuses the day they disagree.
  - The pair this row leaves behind, stated as asked: the **loaded unit still exports 240 s under a 300 s stop
    deadline**, because only a run of `install.sh` rewrites the unit, and `install.sh` now declares 120/180. That
    is not a drift trap - the window is an outer bound, the give-up at 75 s is what ends standing still either way,
    and `TestTheInstallerExportsAWindowThatHoldsTheGiveUpPoint` refuses an exported window that cannot hold the
    give-up point plus a delivery. `KillMode=mixed` stays: the stop that reaches the process asks the *bridge* to
    drain, and the agent's own processes must not be signalled by it (systemd.kill(5)); the deadline is still what
    SIGKILLs whatever the drain could not close.
- [x] 12.11 A run the cut ended still stood in the ledger for 104 s, and the next drain waited on it.
  - **Found and fixed.** The row guessed at the draft replay; the measurement points elsewhere. The bridge
    opens a run record when it sends the prompt and closes it where the run reports its end — and it closed
    it in one branch only. `internal/bot/bot.go` settles the record in `case contract.RunEnd:` and never in
    `case contract.RunError:`, while the centre says the two are one choice out of two
    (`internal/contract/events.go`: RunError is "a first-class kind, not a RunEnd"; `internal/pi/manager.go`
    reports `EmitRunError` *or* `EmitRunEnd`, never both, and the process-death path picks one too). The live
    `/stop` at `18:42:17` produced `emit run_error chat=123456789 text="Request was aborted"` with no
    `run_end`, so the record stayed open, and that is the whole 104 s.
  - Fixed by making the error ending settle what it ended: same `beginRunSettlement` → deliver →
    `RecordDelivery` → `CloseRun` → `endRunSettlement` → `firePendingRestart` order the words ending uses.
    Two things come with it that the row did not ask for and cannot be left out: the answer the run had
    already streamed is delivered by that branch (it already was — `StreamErrorHandler` keeps the held
    answer), and the **restart held behind the run is now issued at a failure ending too**, which is the part
    that cost the reader a wait rather than a log line.
  - The boundary holds the other way on purpose: `TestAStopTheAgentDidNotAcknowledgeKeepsTheRunRecordOpen`
    refuses the day a cut nobody acknowledged closes the record — the bridge has not heard that the run
    ended, so the drain of row 12.5 stays the only thing that lets go of it, with a line to the chat.
  - **Measured:** red first —
    `--- FAIL: TestARunThatEndedInErrorLeavesNoOpenRecordBehind` with
    `a run that reported its end as an error left its record open, and every later drain will stand still for
    a run that has no future: [{Chat:42 SessionRef:session-ref-1 StartedAt:...}]`, and
    `--- FAIL: TestTheRestartHeldBehindARunIsIssuedWhenThatRunEndsInError` with
    `the run ended in error and the restart held behind it was issued 0 times, want once`. Green after:
    `ok github.com/brom/pibot/internal/bot 8.174s` under `-race`, full `go test ./... -count=1` exit 0, and
    `openspec validate emergency-stop-for-runs --strict` → `Change 'emergency-stop-for-runs' is valid`.
  - **The window that reopened this row is not owed any more.** The restart that deployed this fix cut a run on
    the *previous* build (`662e0a6`, no settle on the error ending), so the measurement above describes that
    process, and reading its journal from `18:44` to `19:57` counts the bug directly: **3 `run_start`,
    0 `run_end`, 2 `run_error`** - every run of that era ended in the branch that closed nothing, and
    `~/.pi/agent/pibot-runs.json` carried the entry that era opened:
    `open.123456789.started_at = 2026-11-07T18:44:28` - the last reader message handled as a prompt
    (`text="Продолжай"`, `18:44:28`). That journal reading is the finding, not the criterion; the criterion is
    `TestARunThatEndedInErrorLeavesNoOpenRecordBehind` with `TestTheRestartHeldBehindARunIsIssuedWhenThatRunEndsInError`,
    and the rule the Master set on 2026-11-07 (`~/.pi/agent/APPEND_SYSTEM.md`, section «Живые проверки») retires
    the window this row was holding itself open for.
- [x] 12.13 A run the drain gave up on kept its record, and the next restart pays the wait for it again.
  - Measured on the restart that deployed row 12.11's fix: signal `19:56:52`, `drain: waiting up to 2m0s for
    1 run(s) in flight` at `19:57:13`, the cut at `19:57:28` (`run_error "This operation was aborted"`,
    `agent_settled`, the chat told - all in the same second), and `giving up on chat 123456789 after
    1m36.1s: the run outlived the delivery its ended turn was promised` at `19:58:28`.
    `Stopped → Started` at `19:58:29`: **the stop job cost 97 s**, and the give-up arithmetic itself behaved
    (grace 15 s, the cut on the 15th second, the give-up at `Finish + 75 s` under the new 2-minute window).
  - What the drain was waiting for is the part worth fixing. The chat it named had **no open record of its
    own**: the run in flight was started by the wake-up path, and in production `OpenRun` is called only from
    `HandlePrompt` (a reader's Telegram message) and from the resume director. The record it waited on carried
    `started_at = 18:44:28`, over an hour older than that run - a record the previous build's era left behind
    (see 12.11) and `Load()` restores at every start. So the drain stood still for a run from another era and
    was blind to the run it was cutting.
  - And the give-up did not release it: `Drain::giveUpOn` marks `givenUp[conv]` (in this process only) and asks
    the interface to `AbandonDelivery`; nothing in that path touches the ledger, while the centre has
    `RunLedger.Abandon` and `RunLedgerStore.Abandon` for exactly this. The file still holds the entry now,
    beside `last.123456789 = d3` written by the run that is answering - so the writer works and this record is
    not being released. Consequence: the next restart pays the same 75 s, and the one after that.
  - Verify: a test in `internal/manager` where a drain gives up on a conversation and the ledger holds no open
    record for it afterwards (and the reason it was given up on is the note the chat already reads); a test
    that the give-up's release is not a settle - no held restart is handed over by a record nobody settled.
    Those tests are the row's whole criterion. The live restart window this Verify used to ask for is retired by
    the rule the Master set on 2026-11-07: a drain that gives up is tested against a fake clock and a second store
    over the same path, not against a service restarted for it.
  The red test assembled first and named exactly the predicted shape:

  ```text
  drain_giveup_release_test.go:40: the drain told the chat it had given up and left the record open, so the wait
  is inherited by the next restart rather than ending here: [{Chat:4242 SessionRef:the-session-that-never-ended}]
  ```

  Three tests in `internal/manager/drain_giveup_release_test.go`: the released record and the reason kept with
  it; **the file the next process reads** - a second store over the same path, after `Load()`, finding nothing
  to wait for; and a guard that a give-up does not hand over the restart held behind a run that never reported
  its end, because releasing a wait is not a settle. The implementation: `Drain.runs` is now `RunRecords`, the
  reading the drain keeps plus the one act it performs there; the bridge hands the drain the store rather than
  the registry behind it, since a release kept in the memory of the process that decided it dies with it; and
  the moment of release arrives from the drain, not from whoever gets round to writing the file - a note dated
  after the notice the reader already read is a note about a different moment. The release follows the notice
  and never precedes it: a chat that could not be told keeps its record, because the sentence is what makes a
  give-up honest, and a run left both unannounced and unreconciled is worse than the wait being removed.

  ```text
  ok  github.com/brom/pibot/internal/manager  11.621s   (with -race, internal/bot 8.044s)
  go test ./... -count=1                              → exit 0
  gofmt -l internal/  ·  go build ./...  ·  go vet ./...   → clean
  ```

  What the live record showed stays as evidence, and the honest half of it is said plainly: the stale record this
  row measured is gone from `/home/brom/.pi/agent/pibot-runs.json`, but it went through the symmetry 12.11 built
  (the run that had been answering reported its end at `20:57:47` and closed its own record), not through a
  give-up release - no give-up happened on that build to release it.
  `TestAGiveUpReleasesTheRecordInTheFileTheNextProcessReads` is what states the release itself, and it states it
  against a second store over the same path, which is the only place a next process is reached deterministically.
  The row closed on its three tests and the rule the Master set on 2026-11-07, not on a drain caught in the wild.
- [x] 12.14 A loop blocked handing an update to a busy lane is not released by releasing the poll.
  - Same restart window as 12.13: `received signal terminated` at `19:56:52` and the drain's first line only
    at `19:57:13` - **21 s**, with no `a drain began while a poll was in flight; the poll is let go` line at
    all. So row 12.12's release did not reach this park. The transport does tie its request to the context it
    is given (`http.NewRequestWithContext`), which is why the test in `internal/bot/drain_poll_test.go` passes:
    the loop was not parked in a fetch. It was parked where no context reaches it - the send of a fetched
    update into the prompt lane (`prompts <- &u`), whose worker was inside the long run the drain was trying
    to end and the queue was filled behind it.
  - Verify: a red test in `internal/bot` - a bridge whose prompt-lane worker is held inside a run, the update
    queue full, the loop parked on the hand-off - and the drain begun inside that park ends the loop inside
    the same second. The hand-off then goes through a select on the drain's context, and an update not handed
    over stays unacknowledged and reaches the next process, which is the promise `finishDrain` already makes
    and `12.12`'s scenario in `specs/run-interruption/spec.md` already states.
  The red test assembled first and named the park it was about:

  ```text
  drain_handoff_test.go:148: the drain was requested and the loop never started its window: the loop was parked
  handing an update to a busy side, and releasing the poll did not reach that park.
  ```

  Green, the journal the bridge writes under test carries both facts in the order they happen:

  ```text
  pibot: drain requested, the poll loop will stop fetching new updates
  pibot: a drain began while an update was waiting for room in the queue, update id=130 stays unread for the next start
  pibot: drain: waiting up to 400ms for 1 run(s) in flight
  ```

  `id=130` is the shape of the park: one update with the worker standing in it, `updateQueueDepth` of 128 filling
  the queue behind it, and the loop stopped on the one that no longer fits. The fix: `enqueueQueuedUpdate` watches
  a second context, the release the drain owns, alongside the shutdown one it already watched; the loop tells the
  two endings apart by the context still alive - the poll context is a child of the shutdown context, so a stop
  signal ends both, and the sentence the reader gets has to describe the thing he asked for. A hand-off the drain
  ended starts the window (`finishDrain`); a hand-off the shutdown ended still ends the loop quietly, and a guard
  test holds that a shutdown is never written up as a drain nobody requested.

  The two parks are named separately on purpose: the fetch line of `12.12` and this hand-off line are different
  sentences, so a reader of the journal can tell which park the drain walked out of. The test's worker stays
  parked across the 500 ms it measures - the release comes after the measurement, so the test cannot pass by
  unblocking the lane it is meant to leave busy - and the drain's window in the fixture is 20 ms grace, 40 ms
  cut, 40 ms delivery, which puts its give-up at 100 ms rather than at a production number.

  ```text
  ok  github.com/brom/pibot/internal/bot   7.665s   (with -race 8.563s, internal/manager 11.695s)
  go test ./... -count=1                              → exit 0
  gofmt -l internal/  ·  go build ./...  ·  go vet ./...   → clean
  ```
  - The spec now says what the code does: `specs/telegram-bridge/spec.md` names both endings under
    "Keep the two facts a restart needs" and adds the case of the cut nobody acknowledged; the handover of a
    held restart at either ending is a requirement of its own in `specs/run-interruption/spec.md`.
  - Found by the live window of row 6, and recorded here rather than explained away. The run in that chat ended
    by the cut at `18:42:18` (`run_error "Request was aborted"`, then `agent_settled`, then the outcome line
    delivered). The stop signal came at `18:42:53`, and at `18:43:17` the drain still counted
    `waiting up to 4m0s for 1 run(s) in flight`; at `18:44:02` it gave up on chat 123456789
    *after 1m8.7 s* - "the run outlived the delivery its ended turn was promised" - on a run whose agent had been
    settled for **74 s** by then. Total: **104 s** from the run's end to the record's closing.
  - Why this is a row and not a footnote: a record left open after a cut makes the *next* restart stand still for
    a run that is already over, which is the exact cost the rest of this change removes. And the drain's own line
    misdescribes it: nothing outlived a delivery, the record did.
  - Verify: read the ledger's own history (`RunLedger`, the journal lines that open and close a run) and name the
    step that does not close a record whose run ended `aborted` while its draft was still owed - the draft replay
    of `18:42:43` is the last thing that touched it. Then a test in `internal/pi` or `internal/manager`: a run cut
    and settled, with its draft delivered, leaves **no open record** before the next drain begins. Quote the
    window where a restart after a live `/stop` costs the give-up arithmetic and nothing more.
  - **Half of the quote is in, from the `20:58:46` window of 12.6:** a run that had answered closed its record at
    `20:57:47`, and the drain begun 59 s later said `drain: nothing was in flight` - no standing still for a run
    whose end had already been reported, which is the cost this row was written about. The shape it still wants -
    a `/stop` whose `run_error` ending is what closes the record, quoted against the following restart - arrives
    with 12.7's first window, and the row is held partial until then.
- [x] 12.12 The drain began 24 s after the stop signal, and the stop job spent them doing nothing.
  - Same window as 12.11, and it is half the cost: `Stopping pibot.service` and `received signal terminated` at
    `18:42:53`, `drain requested, the poll loop will stop fetching new updates` in the same second, and only at
    `18:43:17` does the drain say it is waiting. The gap matches the in-flight long poll (25 s), which the loop
    waits out before `Finish` begins - so every restart pays it before the grace, the cut and the delivery of
    row 12.5 even start counting.
  - Measured twice more since the row was written, and the number is the long poll's own bound: the poll asks
    Telegram with `GetUpdates(ctx, offset, 10, 30, nil)` — 30 s — and the second gap measured exactly
    `19:12:09` signal → `19:12:39` "waiting up to 4m0s" = **30 s**. `BeginDrain` already logs in the second
    the signal arrives, so the loop knows it should stop fetching; what it cannot do is notice while the poll
    is parked. The fix shape is named and small: the drain cancels the context the in-flight poll was sent
    with, the unacknowledged updates stay queued for the next process (which `finishDrain` already counts on),
    and `Finish` starts when the signal arrives rather than when the poll times out.
  - Verify: a test in `internal/bot` where the poll is parked in a fetch that answers only its context, and a
    drain begun inside that park ends the loop inside the same second; then one restart quoted end to end:
    signal → `Stopped` → `Started`, with the drain's own first line timed. *Held by measurement shape:* every
    restart this agent issues happens inside its own run, so the gap on a restart with no run in flight can
    only be read from a window the Master opens or from a restart nobody was working in.
  - **The mechanism landed.** The poll is now sent on a context the drain can end: `BeginDrain` calls
    `releasePollPark` right after it marks the shutdown, and the loop answers that release by starting the
    window in the same moment (`pibot: a drain began while a poll was in flight; the poll is let go and the
    drain starts now`). What the park was holding is not acknowledged by being let go, so the next process
    receives those updates - the promise `finishDrain` already made.
  - **Measured:** red first —
    `--- FAIL: TestADrainThatBeginsWhileAPollIsInFlightDoesNotWaitForThatPoll (0.50s)` with
    `the drain asked the poll loop to stop fetching and then waited out the long poll's own bound`. Green
    after: the same test finishes in `0.006s` of package time, and its neighbour
    `TestAParkEndedByShutdownStillEndsTheBridgeQuietly` keeps a shutdown that ends the park from being
    reported as a problem.
  - **Quoted live 2026-11-07, on the build that carries it, in the window of 12.6** - a restart the Master
    opened by pressing the control, which is the measurement shape this row said it could not produce itself:

    ```text
    20:58:48  pibot: received signal terminated
    20:58:48  pibot: shutdown signal received, draining the run in progress
    20:58:48  pibot: drain requested, the poll loop will stop fetching new updates
    20:58:48  pibot: a drain began while a poll was in flight; the poll is let go and the drain starts now
    20:58:48  pibot: drain: nothing was in flight
    20:58:49  systemd[1387]: Stopped pibot.service - pi Telegram bot bridge.
    ```

    The drain's first line lands in the same second as the signal. The gap this row measured at 24 s and then
    at exactly the long poll's 30 s is gone, and the line names which park was let go - so when 12.14's second
    park is the one in play, the journal says so instead of pointing here. Note which of the two endings the
    ledger gave this window: `nothing was in flight`, not a waiting line, because the run that had been
    answering closed its own record at `20:57:47` (see 12.11).
- [x] 12.6 `/reboot` leaves inside its own bound.
  - Verify: live, the seconds between the `/reboot` update arriving and `Stopped pibot.service`, then
    `Started pibot.service`, then `systemctl --user is-active` reading `active`, quoted here with timestamps; and
    the chat's one line naming what was cut. The 4 min 18 s figure of 2026-11-06 has to be gone from the
    comparison, not explained away.
  - **Quoted live 2026-11-07, pressed by the Master on the emergency row of the start screen.**

    ```text
    20:58:46  telegram update id=988562385 kind=message chat=123456789 text="/reboot"
    20:58:46  pibot: reboot requested: the run in flight was cut and given up on in one pass
    20:58:46  pibot: restart unit pibot-restart-… started because the reader asked for the daemon to come
              back up now, run in flight and all, the service will come back up on the rebuilt binary
    20:58:46  bot: delivered chat 123456789 method=sendMessage notify=false      ← the chat's own line
    20:58:48  systemd[1387]: Stopping pibot.service - pi Telegram bot bridge...
    20:58:48  pibot: received signal terminated
    20:58:49  systemd[1387]: Stopped pibot.service - pi Telegram bot bridge.
    20:58:49  systemd[1387]: Started pibot.service - pi Telegram bot bridge.
    20:58:51  pibot[805429]: reboot announced to chat=123456789 at the wake-up of its session: owed=false
    ```

    **Three seconds from the press to a new process**, with `systemctl --user is-active pibot.service` reading
    `active` and the new process carrying `vcs.revision=444bdcb…`. The control's own bound is the drain window
    the unit declares (`PIBOT_DRAIN_WINDOW_SECONDS="120"`) inside the stop deadline it declares
    (`TimeoutStopUSec=3min`), and no grace phase was spent: the cut, the give-up on the named conversation and
    the ask at the door all landed in the second the update arrived. Against the 4 min 18 s of 2026-11-06 that
    is not a difference of degree - the shape it measured no longer happens.
- [x] 12.7 `/stop` held the same way, twice: on a run idle-able in one turn, and on a run sitting in a long
    tool call.
  - Verify, in mocks - the criterion the Master set on 2026-11-07: a stop the agent answers reaches the chat with
    the line naming it, and a stop the agent never answers comes back as the named fact inside the cut's own bound,
    ends the process this bridge owns, and leaves its record to the drain. No live window is owed here.
  - The run idle-able in one turn: `TestACutAnswersTheQuestionTheRunIsParkedIn` (the `abort` frame goes out first,
    and the agent's own acknowledgement ends the cut), `TestAStopAgainstAChatWhoseRunIsInFlightReachesTheStop`
    (the stop reaches the centre's cut and never the agent's prompt queue, and one line is delivered),
    `TestAStopNoticeNamesWhichOfTheFourStopsHappened` (each outcome words itself, none of them as a verdict that
    the run ended).
  - The run sitting in a long tool call, the shape pi 1.5.0 cannot end by `abort` (12.1's case F):
    `TestAnUnacknowledgedCutIsAFactWithinItsOwnBound` (both frames already out, the fact back inside the bound the
    sender stated rather than inside `rpcTimeout`), `TestARunThatIgnoresTheCutLosesTheProcessThisBridgeOwns` and
    `TestAChildThatIgnoresTheAskGetsTheHardSignalInsideTheRoomItWasGiven` (the daemon ends the process it started,
    inside the room subtracted from the cut's ceiling - 12.4), `TestTheValveEndsOnlyTheConversationItWasAskedAbout`
    (a neighbouring session loses nothing to it), and `TestAStopTheAgentDidNotAcknowledgeKeepsTheRunRecordOpen`
    (the thing a stop must not invent: a record closed by a cut nobody confirmed).
- [x] 12.8 The service comes up on the same state it went down with, after a valve cut.
  - Verify, in mocks: the record, the last delivered message and the noted reasons outlive the process that wrote
    them; a start finds nothing open that an earlier era settled or gave up on; a dead process ends its own run
    instead of parking the next one; and a session that came back says to its agent that it came back.
  - What survives the process: `TestLastDeliveredMessageSurvivesTheProcessThatSentIt`,
    `TestAKilledWriterLeavesACompleteDocument`,
    `TestAStatuslineSettingTheCentreChangedIsStillThereForTheNextProcess`.
  - What a start must not inherit: `TestARunThatReportedItsEndLeavesNothingToReconcile`,
    `TestAMalformedRecordStartsWithNothingOpen`, `TestAGiveUpReleasesTheRecordInTheFileTheNextProcessReads`,
    `TestAnAbandonedRunKeepsItsReasonAndIsNotReopened`.
  - A dead process ends its own run: `TestProcessExitReleasesWaiters`, `TestOnProcessExitPublishesRunError`,
    `TestADeadProcessNeverLeavesTheSessionMarkedRunning`, `TestARunThatEndedInErrorLeavesNoOpenRecordBehind`.
  - The woken chat knows it was woken, and no more than that: `TestTheStartupWarmTellsEveryRememberedSessionItWarmed`,
    `TestTheWakeupNoticeSpendsTheOwedCutRunNotice`, `TestAWokenSessionWhoseRecordWasCutMidActionStillHearsTheRebootSentence`,
    `TestTheNoticeClaimsNoMoreThanTheBridgeKnows`.
  - The window the Master pressed at `20:58:46` is kept in 12.6 and 12.12 as evidence, not as a criterion: the
    ledger read `open: {}` with `last.123456789` and `notes.123456789` intact, and the wake-up line read
    `reboot announced to chat=123456789 at the wake-up of its session: owed=false`.
- [x] 12.10 A cut answers the dialog the run is parked in, and nothing else does.
  - The finding of 12.1: pi 1.5.0 cannot `abort` a run blocked on an `extension_ui_response`, and the
    bridge's own ask is the commonest thing a pibot run blocks on. So the cut the bridge sends has to carry
    the id of the request the run is waiting on.
  - Verify: the failing test first, in `internal/agent/pi` — a fake agent that parks on an
    `extension_ui_request` and answers nothing else — and one that proves the two shapes of the finding are
    both held: a cut ends the parked call within its own bound (not `rpcTimeout`), and a cancel **never**
    goes out on a path that is not cutting. Then the implementation: the side that reads pi remembers the id
    of the request it has outstanding per session, and the cut path sends `abort` and
    `extension_ui_response {id, cancelled: true}` together, in the order 12.1's case F measured.
  - The mechanism is landed in `981e0da`: `internal/agent/pi/dialog.go` remembers the outstanding
    `extension_ui_request` id per session (`dialogEntry`, `dialogStage` asked/cut), `Client.Cut` marks them cut before
    the `abort` goes out and writes the cancellation for the ones the run is parked in, and a late answer from a reader
    who answered after the cut is never written a second time
    (`TestACutAnswersTheQuestionTheRunIsParkedIn`, `TestACutOfARunThatIsNotParkedSendsNoCancelAtAll`,
    `TestADialogCarriedAndAnsweredByTheReaderNeverEntersTheCut`,
    `TestAQuestionIsReleasedOnceHoweverManyHandsAskForTheCut`).
  - The live window this row held itself open for is retired by the rule the Master set on 2026-11-07, and the
    four tests named above are its criterion: they hold both shapes of 12.1's finding - a cut ends the parked call
    inside its own bound and not `rpcTimeout`, and a cancel never goes out on a path that is not cutting.
    12.2 and 12.5 keep their own wording; this row is the mechanism, they are the deadline and the numbers.

- [x] 12.9 Repo gate and the two changes read together.
  - Verify, run 2026-11-07 over the tree this change leaves behind (`gofmt -l internal/` printed nothing; `go build ./...`
    and `go vet ./...` clean):

    ```
    ok  github.com/brom/pibot/internal/agent       0.092s
    ok  github.com/brom/pibot/internal/agent/pi    4.185s
    ok  github.com/brom/pibot/internal/app         0.046s
    ok  github.com/brom/pibot/internal/bot         7.038s
    ok  github.com/brom/pibot/internal/config      0.004s
    ok  github.com/brom/pibot/internal/contract    0.009s
    ok  github.com/brom/pibot/internal/format      0.002s
    ok  github.com/brom/pibot/internal/manager    10.688s
    ok  github.com/brom/pibot/internal/pi         19.407s
    ok  github.com/brom/pibot/internal/telegram    2.514s
    ok  github.com/brom/pibot/internal/ui          0.006s
    ok  github.com/brom/pibot/internal/ui/telegram 0.032s
    ```

    `-race` on the four packages this change touched, one run, no warnings:

    ```
    ok  github.com/brom/pibot/internal/pi        20.836s
    ok  github.com/brom/pibot/internal/agent/pi   5.272s
    ok  github.com/brom/pibot/internal/manager   10.164s
    ok  github.com/brom/pibot/internal/bot        8.144s
    ```

    Both changes validate:

    ```
    Change 'emergency-stop-for-runs' is valid
    Change 'reader-text-steers-the-run' is valid
    ```

    `goal-rides-the-agent-loop` is an archive directory, not a validate target, as this row says.

