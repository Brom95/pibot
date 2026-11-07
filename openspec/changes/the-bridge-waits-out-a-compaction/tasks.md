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

- [ ] `internal/contract/content.go`: add `ReportContextCompacting`, `ReportContextCompactionCancelled`, `ReportContextCompactionFailed` beside `ReportContextCompacted` (`:218`), and add `Elapsed time.Duration, json:"elapsed,omitempty"` to `ReportInfo`.
  - Decision: design.md, Decision 6.
  - Verify: `go build ./...` green and no existing report struct's encoding changes (`omitempty` keeps the wire identical for the existing kinds).
- [ ] `internal/agent/pi/protocol.go`: give `reportConcept` the stage — `compaction_start` → `context_compacting`; a new `compaction_end` case → `context_compacted`, or `context_compaction_cancelled` when `cancelled`, or `context_compaction_failed` when `errorMessage` is non-empty, with the message carried through and `willRetry` deciding nothing. `internal/pi/protocol_bindings.go`: map the three new kinds to their `contract.Report*` structs, and keep an unmapped kind returning an error that names it.
  - Decision: design.md, Decision 6.
  - Verify: a protocol-level test asserts both ends, and that `willRetry: true` alone produces no UI concept.
- [ ] `internal/ui/telegram/wording.go`: four sentences (design.md Decision 9), with the elapsed rendering in one helper beside `humanCount` (`:258-269`), and pi's `errorMessage` escaped with `html.EscapeString` exactly as `renderContextOverflow` does (`:241-252`).
  - Decision: design.md, Decision 9.
  - Verify: `wording_test.go` covers all four and asserts the existing compacted assertion still holds (`wording_test.go:130-131`); `go test ./internal/ui/telegram/` green.
- [ ] Commit the contract, the mapping and the wording together, so the tree is never in a state where an end report exists with no sentence to render it.

## 5. One clock per session, and the reports it drives (new behaviour; Decisions 2 and 7)

- [ ] `internal/pi/manager.go`: keep the compaction clock per session (start instant plus the 3-minute timer), armed when the session reports a compaction started, cleared by its end report, by a run end, and when the manager retires the client.
  - Decision: design.md, Decision 2.
  - Verify: the clock has exactly one type, one arming site and one clearing site in the file; no request-level timer was added anywhere.
- [ ] Emit the follow-up on the timer as `context_compacting` with the elapsed time through `emitBlock` (`:1640-1642`) and `applyStreamReport` (`:558-562`), and prove nothing new was plumbed.
  - Decision: design.md, Decision 7.
  - Verify: a test in `internal/pi` (in-package, with the interval set small) asserts the follow-up arrives once at the interval with a non-zero elapsed, and stops at the end report.
- [ ] Put the measured interval on the end report (`ReportInfo.Elapsed`) so the completion sentence carries what the bridge measured, and make sure the start report carries none.
  - Decision: design.md, Decision 6.
  - Verify: the test asserts the start report's elapsed is zero and the end report's is the armed interval.
- [ ] `sendPrompt` consults the session's clock: while a compaction is in flight, the recycle does not fire, whatever the send's error says — this is the sentence that keeps the incident from coming back through the three released identities.
  - Decision: design.md, Decision 8.
  - Verify: a test in `internal/pi` sets the clock by feeding the session a compaction-started report, wedges the client, and shows the client was not replaced while the clock ran and was replaced after it cleared.
- [ ] Commit with a message saying the clock is pi's event, not the bridge's request timer.

## 6. `sendPrompt` reacts to causes, not to the clock (Decisions 4 and 8)

- [x] `internal/pi/manager.go` `sendPrompt`: keep the recycle and its single re-send, narrow its condition to the three released identities — `ErrProcessGone`, `ErrStopped`, `ErrAwaitingCeiling` — and log which one it saw. No second delivery path is added. Do not add a re-send: an in-flight prompt is not re-queued (`telegram-bridge`, "Do not re-queue prompts in flight at death"), and a give-up returns through the existing failed-send path (design.md Decision 4). `ErrAwaitingCeiling` reports the give-up and does not recycle.
  - Decision: design.md, Decisions 4 and 8.
  - Verify: `grep -n "ErrRPCTimeout" internal/pi/manager.go` shows the identity nowhere in the recycle condition. Done in the same commit as group 3, because the class split is what made the old condition meaningless.
- [ ] Tests in `internal/pi`: a session whose compaction clock is running is never recycled; a released wait with a running clock still is not; a released wait with no clock recycles once and logs its cause.
  - Decision: design.md, Decision 8.
  - Verify: all green under `go test ./internal/pi/ -race`; each test names its cause in its own name.

## 7. Close the change

- [ ] Run the full gate: `gofmt -l` on every touched file, `go vet ./...`, `go test ./...`.
  - Verify: all three clean.
- [ ] Rebuild and restart directly — `go build -o ~/.local/bin/pibot . && systemctl --user restart pibot.service`, then `systemctl --user is-active pibot.service` — and read the journal afterwards rather than adding tricks (AGENTS.md, "After editing code"). Expect the restart to take minutes and to cut the call that asked for it, because the drain window is 240 s.
  - Verify: `is-active` prints `active`, and the journal shows a clean start.
- [ ] Field observation, the only proof that matters. Drive one chat past the compaction threshold and read the journal and the chat together: `⏳ Готовлю сжатие контекста` appears at the start; either the end report with a measured interval arrives, or a follow-up with elapsed minutes and `/stop` appears after three minutes; and no `sendPrompt` recycle is logged with a ceiling as its reason while the clock ran.
  - Verify: journal lines for the chat, quoted in the closing report, with no recycle whose reason is a ceiling.
- [ ] `openspec archive the-bridge-waits-out-a-compaction` so both spec deltas land in the main specs.
  - Verify: `grep -c "^- \[ \]" openspec/changes/the-bridge-waits-out-a-compaction/tasks.md` prints `0`, and the archive names the change.
