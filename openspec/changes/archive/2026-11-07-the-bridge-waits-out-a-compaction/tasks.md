# Tasks: the bridge waits out a compaction

Work the groups in order. Tick a row only when its Verify line is satisfied. Rows 1-3 closed before a journal measurement re-shaped the design; they stay closed because their Verify lines still hold, and row 2 now records what the measurement settled. Do not re-order the groups: 2 is a bug and goes red-first; 4 is new behaviour and gets its test together with its implementation, per `AGENTS.md` ("Bugfix workflow").

## 1. Settle the two open numbers before writing any Go

- [x] Choose the two bounds from evidence, not from the calendar: the quick ceiling for commands pi answers from its event loop, and the backstop `awaitingCeiling` for a wait that ends only when the work ends. Read `AGENTS.md` ("After editing code") so the restart step below is understood before it is reached.
  - Decision: design.md, Decisions 1 and 10.
  - Verify: both numbers sit in design.md Decision 1 with their reason beside them — 120 s unchanged for the quick class, 30 min for the backstop — and Decision 10 carries the journal numbers that ruled out a silence bound (254 139 activity marks; a model call silent 193 s; a tool block followed 1480 s later by its end). The measuring script is kept beside these artifacts as `silence_measure.py`.
- [x] Confirm pi's compaction is cancellable, and find the RPC or method that cancels it (design.md Decision 7's `/stop` promise depends on it). Check `docs/rpc.md` for an `abort` command and `agent-session.js` for what it aborts during a compaction.
  - Decision: design.md, Decision 7.
  - Verify: the answer is written in research.md §4 with file:line, and it says what the reader's `/stop` does to a compaction in flight (`abortCompaction()` at `dist/core/agent-session.js:2378-2381`, reached from `abort()` at `:1989-1999`, ending in `compaction_end` with `cancelled: true`).
- [x] Read the existing report rendering and follow-up rules so the compacting report reuses them: `wording.go`, the `agent-stream-reports` spec, and the follow-up precedent in `docs/design/2026-11-06-message-slot-coalescing-plan.md`.
  - Decision: design.md, Decisions 7 and 9.
  - Verify: the reading is written down in research.md §5 — the collapse table (`telegram_bridge.go:72-76`), the non-persisted follow-up rule, and the measured compaction duration of 2 min 18 s / 2 min 39 s that the 3-minute follow-up interval is chosen against.

## 2. Release a sender when the process it waits on is gone (a bug; Decision 3)

[x] Write the failing test first: `TestProcessExitReleasesWaiters` in `internal/agent/pi/client_test.go`. The tree has no fake-pi harness, so build one the way `Start` starts the real thing: a shell script in `t.TempDir()` that ignores the `--mode rpc` arguments `piCommand` prepends and stays alive, started with `Start(ctx, script, nil, dir)`. Register a `Prompt`, let the send reach `pending`, kill the process through `c.cmd.Process.Kill()` (an in-package test may reach it), and assert `ErrProcessGone` arrives within a few seconds — the test must fail today, not time out.
  - Decision: design.md, Decision 3.
  - Verify: `go test ./internal/agent/pi/ -run TestClientProcessGoneReleasesWaiters -v` fails on the red run, and the failure names the wait that did not end rather than an assertion detail.
[x] `internal/agent/pi/client.go`: in `Start`'s exit goroutine (`:142-151`; `_ = cmd.Wait()` at `:143`, then `onExit`), add a `releasePending(err)` that hands a nil response with `ErrProcessGone` to every entry in `c.pending` before `onExit` runs, so `Manager::onProcessExit` finds the senders already answered. The sweep drains the map under the lock, which is what makes it idempotent and leaves a response line that races the release resolving exactly one of the two — no `sync.Once` needed. `Stop` (`:254-267`) gains the same sweep with `ErrStopped`: a client being retired answers nothing more, so a sender in flight learns that now instead of after the ceiling.
  - Decision: design.md, Decisions 3 and 5.
  - Verify: the test above is green; `go test ./internal/agent/pi/ -race` green; `grep -c "releasePending" internal/agent/pi/client.go` is at least 2 (one definition, one call site).
[x] Declare `ErrProcessGone` in `internal/agent/pi/client.go` beside `ErrStopped` and `ErrRPCTimeout` (`:21-22`) with a sentence naming which wait it ends, and add one binding line in `internal/pi/protocol_bindings.go` beside `errStopped`/`errRPCTimeout` (`:26-27`).
  - Decision: design.md, Decision 3.
  - Verify: `go build ./...` green; the identity has one declaration in `client.go` and one binding in `protocol_bindings.go`.
- [x] Commit the red test and its fix together, with a message naming the bug (a dead process left the senders waiting for a ceiling) and the spec clause it honours (`telegram-bridge`, "Detect agent process death").

## 3. Two classes of wait in the adapter, and the bound travels with whoever sends (new behaviour; Decision 1)

- [x] `internal/agent/pi/client.go`: rename the ceiling to what it bounds — `loopReplyCeiling = 120 * time.Second`, unchanged in value — and rewrite its comment: it bounds the commands pi answers from its event loop, and it says nothing about how long the agent may work. The legacy guard test (`client_test.go`, `TestRPCTimeoutExceedsLegacyDefault`) now asserts against the new name.
  - Verify: the value is still 120 s, and `go test ./internal/agent/pi/` green.
- [x] `SendAwaiting(ctx, command, why string, ceiling AwaitingBound)` — no bound for this class lives in the adapter at all, because the layer that knows what it asked the agent to do is the layer that says how long it will wait. `AwaitingBound` with the `Minutes(n)` and `Milliseconds(n)` spellings; the give-up returns `ErrAwaitingCeiling` carrying `why`, and never says the work finished.
  - Verify: `grep -n "awaitingCeiling\|awaitingCap" internal/agent/pi/client.go` is an honest zero — no bound of this class is stored in the adapter; `gofmt -l internal/` empty.
- [x] `Prompt` and `Compact` take the bound from their caller, and the bridge states it at every awaiting send: `sendPrompt` and its one re-send, `askCloserCall`, and `Compact`. The number lives in one place, `Manager.agentWait` (`defaultAgentWait` 30 minutes, `agentWaitBound()` answering for a session assembled without a manager), and `setAgentWait` is the seam a test uses.
  - Verify: `grep -n "SendAwaiting(" internal/pi/manager.go` shows four sites, each passing `m.agentWaitBound()` or the ceiling handed down to it; no site passes a literal duration.
- [x] Tests, every one of them finishing in milliseconds: an awaiting wait is ended by the answer, not by a clock the adapter owns; an awaiting wait gives up at the bound the sender stated and keeps `why` in the error; a quick read gives up at its own bound; a caller's deadline keeps the two classes apart (a read still counts as not answered, a wait on the agent's work does not); a process death releases one send of each class.
  - Verify: `go test ./internal/agent/pi/ -race` green; the whole repository suite, `go test ./... -timeout 90s`, finishes in about 20 s with no package near the timeout.
- [x] Commit with a message that names the two classes, the bound travelling with the sender, and the reason a bound nobody can state is a bound nobody can test.

## 4. Report a compaction at both ends, in the tense of its stage (new behaviour; Decisions 6 and 9)

- [x] `internal/contract/content.go`: add `ReportContextCompacting`, `ReportContextCompactionCancelled`, `ReportContextCompactionFailed` beside `ReportContextCompacted` (`:218`), and add `Elapsed time.Duration, json:"elapsed,omitempty"` to `ReportInfo`.
  - Decision: design.md, Decision 6.
  - Verify: `go build ./...` green and no existing report struct's encoding changes (`omitempty` keeps the wire identical for the existing kinds). Pinned in `internal/contract/report_concept_test.go`: `TestReportConceptCarriesNoSentence` walks every kind including the three new ones, and `TestReportInfoCarriesValuesNotWording` asserts `Elapsed` is a `time.Duration` and not a pre-rendered string.
- [x] `internal/agent/pi/protocol.go`: give `reportConcept` the stage — `compaction_start` → `context_compacting`; a new `compaction_end` case → `context_compacted`, or `context_compaction_cancelled` when `aborted` is true, or `context_compaction_failed` when `errorMessage` is non-empty, with the message carried through and `willRetry` deciding nothing. No mapping table was added to `internal/pi/protocol_bindings.go`: the adapter names the `contract.Report*` kinds itself, and a second table of the same vocabulary is what `AGENTS.md` («Remove duplication») deletes.
  - Decision: design.md, Decision 6.
  - Verify: `TestThePiAdapterNamesTheReportConceptAndCarriesNoSentence` asserts both ends and all three endings; `TestAnEndTheAgentNeverReportedNamesNoConcept` asserts that `willRetry: true` alone — and an end event carrying neither `aborted`, nor `errorMessage`, nor `result` — produces no UI concept at all. Both in `internal/agent/pi/report_concept_test.go`.
- [x] `internal/ui/telegram/wording.go`: the sentences of design.md Decision 9, with the elapsed rendering in one helper — `humanInterval`, answering «2 мин 39 с», «1 ч 1 мин», «меньше секунды» — and the two elapsed-bearing sentences as their own codes. No escaping was added here: agent text reaching a reader goes through `ToTelegram` at the render sites of `render_blocks.go`, as every block kind already does.
  - Decision: design.md, Decision 9.
  - Verify: `internal/ui/telegram/wording_report_test.go` — `TestACompactionIsWordedInTheTenseOfItsStage` (all four sentences), `TestTheAgentsOwnReasonWordStopsAtThisInterface` (the reader never reads `threshold`, which is the message the Master got three times), `TestHumanIntervalSaysALengthInTheWordsThisInterfaceUses`, and `TestEveryEndOfACompactionRendersInTheBatchThatTellsTheReaderHowItWent` (each kind renders as a collapsed footer, markup characters in the agent's reason included). `go test ./internal/ui/telegram/` green.
- [x] Commit the contract, the mapping and the wording together, so the tree is never in a state where an end report exists with no sentence to render it.
  - Verify: one commit covering `internal/contract`, `internal/agent/pi/protocol.go`, `internal/ui/telegram/wording.go` and the bridge clock, with their tests; the wording of the sentences and the sentences themselves landed in the same commit as the kinds they word.

## 5. One clock per session, and the reports it drives (new behaviour; Decisions 2 and 7)

- [x] `internal/pi/manager.go`: keep the compaction clock per session (the start instant plus the 3-minute timer plus one round identity per scheduled look), armed when the session reports a compaction started, cleared by its end report, by a run end, and when the manager sees the process go.
  - Decision: design.md, Decision 2.
  - Verify: the clock is three fields on `Session` (`compactionStarted`, `compactionTimer`, `compactionRound`) written from two functions and read from nowhere else: `armCompactionClock` is the only arming site, `clearCompactionClock` the only clearing site, reached by exactly the three events above. No request-level timer was added anywhere: `grep -n "time.AfterFunc" internal/pi/manager.go` names only the compaction clock.
- [x] Emit the follow-up on the timer as `context_compacting` with the elapsed time through the report path the bridge already has — `handleReportEvent` → `reportBlock` → `emitBlock`, or `carryAsItsOwnReport` when no draft carries it — and prove nothing new was plumbed.
  - Decision: design.md, Decision 7.
  - Verify: `TestACompactionThatOutlastsItsIntervalSaysAgainThatItIsStillWaiting` sets the interval with `setCompactionFollowUp` (milliseconds, per `AGENTS.md` «No real time in tests»), asserts the repeat arrives with an elapsed at least the interval, and asserts nothing arrives after the end report. `TestTheFollowUpOfOneCompactionDoesNotStumbleOntoTheNext` pins the two hazards: a repeated `compaction_start` must not reset the elapsed the reader was told, and a stale round must not clear a newer compaction's clock.
- [x] Put the measured interval on the end report (`ReportInfo.Elapsed`) so the completion sentence carries what the bridge measured, and make sure the start report carries none.
  - Decision: design.md, Decision 6.
  - Verify: `TestACompactionIsReportedAtBothEndsAndTheEndCarriesWhatTheBridgeMeasured` asserts the announcement's elapsed is zero and the completion's is positive; `keepCompactionClock` is the one place either is written.
- [x] `sendPrompt` consults the session's clock: while a compaction is in flight, the recycle does not fire, whatever the send's error says — this is the sentence that keeps the incident from coming back through the three released identities. `SendPrompt` answers the other half: such a prompt is not placed in the queue the bridge drains after the run, because that pi process holds it already.
  - Decision: design.md, Decisions 4 and 8.
  - Verify: `TestAPromptWaitReleasedByItsBoundWhileTheAgentCompactsReplacesNoClient` arms the clock with a real `compaction_start` event, gives the wait a bound of 40 ms so it is released by `ErrAwaitingCeiling`, and asserts the client was not replaced, the clock is still armed, the prompt was not re-queued and the run mark stayed up; then the agent's own `compaction_end` clears the clock and the same cause replaces the client exactly once, with the journal line naming which of the three it acted on.
- [x] `internal/pi/journal.go`: put both ends of a compaction into the set of events worth a journal record, so the wait leaves a trace an operator can read after the fact.
  - Decision: design.md, Decision 2; the closing field observation of this change reads these two lines.
  - Verify: `TestACompactionBoundaryIsAJournalRecord` in `internal/pi/journal_noise_test.go` — two events, two records, each naming its type — sits beside `TestAStreamedDeltaIsNotAJournalRecord`, which keeps the opposite half of the rule.
- [x] A compaction pi announces twice reaches the reader as one announcement. `armCompactionClock` answers
  whether it armed the clock, `keepCompactionClock` answers whether this report is to be shown, and
  `handleReportEvent` drops the report the clock has already answered with.
  - Decision: design.md, Decision 3 — pi really does announce twice (measured 1.4 s apart in the run that
    opened at 08:33:14 on 2026-11-07), and the reader who counts these messages was complaining about counting
    them twice.
  - Verify: `TestOneCompactionIsAnnouncedOnceEvenWhenTheAgentAnnouncesItTwice` — two `compaction_start` events
    arrive, one announcement reaches the bus, and the end report still arrives afterwards.
- [x] Commit with a message saying the clock is pi's event, not the bridge's request timer.
  - Verify: the commit carries `internal/pi/manager.go`, `internal/pi/journal.go` and their tests together, and says in its own text that the clock is armed by pi's `compaction_start` and cleared by pi's `compaction_end` (plus a run end and a process death), never by a bridge timer over a request.

## 6. `sendPrompt` reacts to causes, not to the clock (Decisions 4 and 8)

- [x] `internal/pi/manager.go` `sendPrompt`: keep the recycle and its single re-send, narrow its condition to the three released identities — `ErrProcessGone`, `ErrStopped`, `ErrAwaitingCeiling` — and log which one it saw. No second delivery path is added. Do not add a re-send: an in-flight prompt is not re-queued (`telegram-bridge`, "Do not re-queue prompts in flight at death"), and a give-up returns through the existing failed-send path (design.md Decision 4). `ErrAwaitingCeiling` reports the give-up and does not recycle.
  - Decision: design.md, Decisions 4 and 8.
  - Verify: `grep -n "ErrRPCTimeout" internal/pi/manager.go` shows the identity nowhere in the recycle condition. Done in the same commit as group 3, because the class split is what made the old condition meaningless.
- [x] Tests in `internal/pi`: a session whose compaction clock is running is never recycled; a released wait with a running clock still is not; a released wait with no clock recycles once and logs its cause.
  - Decision: design.md, Decision 8.
  - Verify: all green under `go test ./internal/pi/ -race`; each test names its cause in its own name — `TestAPromptWaitReleasedByItsBoundWhileTheAgentCompactsReplacesNoClient` (the running clock, and the recycle with its cause in the journal), `TestSendPromptReplacesAClientThatAnswersNoMore` (the recycle on a dead client), `TestSendPromptLeavesTheClientAloneWhenTheCallerGivesUp` (a caller's give-up is not a client failure), `TestARunEndAndAGoneProcessBothClearTheClock` (the clock never outlives what it described).

## 7. Close the change

- [x] Run the full gate: `gofmt -l` on every touched file, `go vet ./...`, `go test ./...`.
  - Verify: all three clean, measured on the tree of this change's last code commit: `gofmt -l internal/` printed nothing, `go vet ./...` printed nothing, and `go test -race ./...` came back `ok` for all twelve packages with no data race — `internal/pi` at 20.1 s, the slowest package in the tree, which is the number AGENTS.md («No real time in tests») keeps the suite at.
- [x] Rebuild and restart directly — `go build -o ~/.local/bin/pibot . && systemctl --user restart pibot.service`, then `systemctl --user is-active pibot.service` — and read the journal afterwards rather than adding tricks (AGENTS.md, "After editing code"). Expect the restart to take minutes and to cut the call that asked for it, because the drain window is 240 s.
  - Verify: `is-active` prints `active`, and the journal shows a clean start. Done at 13:09:19 on 2026-11-07, by the reader's tap after he chose the moment. The old process drained and told the truth about it:
    ```
    13:09:19 pibot[416378]: received signal terminated
    13:09:20 pibot[416378]: shutdown signal received, draining the run in progress
    13:09:45 pibot[416378]: drain: waiting up to 4m0s for 1 run(s) in flight
    13:10:00 pibot[416378]: drain: 1 run(s) still unsettled after the grace, asking the agent adapter to end their turns
    13:10:30 pibot[416378]: drain: finished, the answer being written was delivered
    13:10:31 pibot[416378]: run loop exited gracefully
    13:10:31 systemd[1387]: Stopped pibot.service - pi Telegram bot bridge.
    13:10:31 systemd[1387]: Started pibot.service - pi Telegram bot bridge.
    13:10:34 pibot[494942]: command warm for chat=123456789 cached 17 agent command(s) from /media/brom/storage/Projects/personal/pibot
    ```
    The run that asked for the restart was the one cut here — its tool call returned `This operation was aborted`, and the answer it had written reached the chat (`emit run_block … kind=answer len=3657` at 13:09:16, delivered at 13:09:49).
    `is-active` prints `active`; the service is pid 494942 started 13:10:31 with `NRestarts=0`; `readlink /proc/494942/exe` is a plain path, not a deleted inode, and its sha256 `6507b543673b8869…` is byte-identical to `~/.local/bin/pibot`, which carries `vcs.revision=3244b2aea042a42fab2bbc39a1fc50bc2388f030`. So the binary answering Telegram is now this change's tree, including the duplicate-announcement guard that the earlier field crossing could not exercise. Half an hour ago the same comparison gave `vcs.revision=33fd8e127f6d`, `vcs.modified=true` and three project functions of different size; that is what the restart was owed for.
- [x] Field observation, the only proof that matters. Drive one chat past the compaction threshold and read the journal and the chat together: `⏳ Готовлю сжатие контекста` appears at the start; either the end report with a measured interval arrives, or a follow-up with elapsed minutes and `/stop` appears after three minutes; and no `sendPrompt` recycle is logged with a ceiling as its reason while the clock ran.
  - Verify: journal lines for the chat, quoted in the closing report, with no recycle whose reason is a ceiling. Observed on its own, not driven: the chat's own session crossed the threshold pi had been told about — session record `2026-11-06T19-28-08-892Z_01a1b255…jsonl` carries the `compaction` record at `2026-11-07T09:03:47Z` with `tokensBefore=172976` and a 50 012-character summary, against the threshold this change set (`262144 − 90000 = 172144`). Chat 123456789's journal then reads:
    ```
    11:52:38 agent event chat=123456789 type="compaction_start"
    11:52:38 emit run_block chat=123456789 draft="2" kind=report    ← «Готовлю сжатие контекста»
    11:55:38 emit run_block chat=123456789 draft="2" kind=report    ← повтор: 3 мин, с /stop
    11:58:38 emit run_block chat=123456789 draft="2" kind=report    ← повтор: 6 мин
    12:01:38 emit run_block chat=123456789 draft="2" kind=report    ← повтор: 9 мин
    12:03:48 agent event chat=123456789 type="compaction_end"
    12:03:48 emit run_block chat=123456789 draft="2" kind=report    ← итог: 11 мин 10 с
    ```
    The interval the bridge measured is 670 s (11 мин 10 с). The journal line spells the block's kind and its timing, not the reader's words — `EmitRunBlock` prints `len(block.Text)`, and a report block's text is written by the Telegram layer from the concept, so all five lines read `len=0 first=""`. The wording itself the reader saw and reported himself: «Я только что пронаблюдал в телеграме 11 минутное сжатие, все в порядке».
    No recycle happened to log: `journalctl --user -u pibot.service --since today | grep -ciE 'restarts the client|replaces the client'` prints `0`, and `grep -ciE 'not re-queued'` prints `0`. The wait that held this run is the 30-minute bound, not the old 120-second RPC ceiling: the run's own blocks continue after 12:03:48 (12:06:00, 12:06:09, 12:07:36), which is the incident's own shape — a prompt in flight across a compaction — ending without a client swap.
  - What the field did not cover: pi announced this compaction once (`agent event … type="compaction_start"` appears once, at 11:52:38), so the duplicate-announcement guard `keepCompactionClock` stayed on its test path, not on the field path. The double announcement it guards against is real but intermittent (measured twice, 1.4 s apart, in the run that opened 08:33:11).
- [x] `openspec archive the-bridge-waits-out-a-compaction` so both spec deltas land in the main specs.
  - Verify: run at 13:2x on 2026-11-07, after every other row had closed — the archive is the one row still open while the archive runs, and it counted `Task status: 25/26 tasks` for that reason. It printed `Change 'the-bridge-waits-out-a-compaction' archived as '2026-11-07-the-bridge-waits-out-a-compaction'` and moved the deltas into the main specs: `Applying changes to openspec/specs/agent-stream-reports/spec.md: + 2 added` and `Applying changes to openspec/specs/telegram-bridge/spec.md: + 1 added, ~ 1 modified`. The landing spots are `openspec/specs/telegram-bridge/spec.md:1717` — `Scenario: A compaction outlives any wait the bridge finds convenient`, whose THEN keeps the same agent process and the same run and whose AND forbids replacing a process or re-sending a request while a compaction is in flight — and `openspec/specs/agent-stream-reports/spec.md:30` and `:35`, `A compaction is announced before it can be mistaken for an answer` and `A compaction that finished says so with the time it took`. `openspec validate --all` came back `Totals: 21 passed, 0 failed`. The path this row names is now the archive path, and the count of unchecked rows in this archived file is 0.
