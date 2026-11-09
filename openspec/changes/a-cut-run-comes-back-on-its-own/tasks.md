# Tasks

## 1. Name the cut before reporting it

- [x] 1.1 A third ending name in internal/contract/run_ending.go for a run cut by a signal, and the adapter
      gives it that name from the event it already receives. Verify: a Go test over the recorded run_error
      shape (text "This operation was aborted", cause unknown) asserts the new name, and an ordinary error
      keeps its own handling.
  Measured 2026-11-09: Red first, in the words the compiler printed: `aborted_ending_test.go:22:85: undefined: contract.RunEndingAborted` - the name did not exist, four references, build failed. Named now: internal/contract/run_ending.go declares `RunEndingAborted = "run_aborted"` (the third name beside RunEndingWithoutAnswerWords and RunEndingCallNotExecuted), and the adapter names it: `CutRunEnding(stopReason, text)` in internal/agent/pi/protocol.go returns that name for pi's stop reason "aborted" when the run left no answer words, and the empty string otherwise. Held by internal/agent/pi/aborted_ending_test.go: 4 assertions on the shape ("aborted" with no text and with blank text give the name; "stop" and a text with words do not) and 5 more in TestTheCutNameDoesNotEnterTheOwedWordsVocabulary (an ordinary `error` stays unnamed in both vocabularies; EndedWithNoWords still refuses to read a cut as "nothing to say" and still accepts its own case). Where the first attempt was wrong, and what the gate taught: naming the cut inside EndingKind broke three existing tests, quoted - turn_ending_test.go:111: the last turn of the record reached "run_aborted", want "" (a turn the reader stopped owes nothing) run_ending_cause_test.go:73: run_end carried cause "run_aborted", want "aborted" vocabulary_test.go:372: internal/contract declares const (RunEndingAborted) at run_ending.go:37:2, which task 2.1 does not list The first two are the rule this row must not break: EndingKind answers "does this run owe the reader its final words", and a cut run does not - it owes a resume (rows 1.2, 2.1). So the cut got its own function instead, the manager guard I had added was removed as unreachable, and the inventory test (internal/contract/vocabulary_test.go:348) now lists the new shared name alongside the other two. Gate: `gofmt -l internal` quiet, `go vet ./...` quiet, `go test ./... -timeout 90s` exit code 0, 0 FAIL lines.
- [x] 1.2 The bridge distinguishes its own drain (restart, /reboot, /stop) from an abort it did not cause.
      Verify: named tests - the drain marks the conversation before the signal goes, and the run-error path
      reads that mark instead of guessing from the text.
  Measured 2026-11-09: Red first, in the line the test printed: `a run this bridge's own drain ended sent 1 message(s) [Agent error: the daemon restarted with an answer still in flight]: the Master asked for that restart, an error line is not his to decode`. The mark was already in place and is made before the signal goes: internal/bot/drain.go:174 calls `markDrainCut(chatID)`, and internal/bot/bot.go:1147 records it plus `MarkStopNote(chatRef(chatID), drainCutLedgerReason)` ("the daemon restarted while this run was working") in the bridge's own record. What was missing was the run-error path reading it: internal/bot/bot.go:682 `case contract.RunError` called `b.StreamErrorHandler(ctx, chatID, ev.Text)` - the writer of "Agent error: " - whatever the cause was. Now the branch asks who ended the run: `if b.takeDrainCut(chatID)` the event is spent here, with one journal line (`bot: run_error chat=... spent on this bridge own drain, the reader is told nothing: ...`) and no chat message, because the record already carries the reason, the resume director (internal/manager/resume.go) continues that conversation in the new process and speaks to the chat only when it gives up; otherwise `StreamErrorHandler` keeps the line. A foreign abort therefore stays distinct - it has no mark and still reports. Holding tests, internal/bot/our_own_drain_says_no_error_test.go: TestARunOurOwnDrainEndedSendsNoErrorLineToTheChat (marked chat, RunError -> 0 messages) and TestAnAbortThisBridgeDidNotCauseKeepsItsErrorLine (unmarked RunError with the journal's own sentence -> exactly 1 message containing it). The existing TestHandleStreamEventRunErrorSendsPlainText and TestARunTheDrainEndedAtShutdownIsToldToItsAgentAtTheNextStart still pass beside them. Gate: `gofmt -l internal` quiet, `go vet ./...` quiet, `go test ./... -timeout 90s` exit code 0, 0 FAIL lines.

## 2. Resume it, with a bound

- [ ] 2.1 The manager continues the same conversation after the new process is up, up to a bound that arrives
      as an argument. Verify: a test over a faked start seam counts 1 resume for a drained conversation and
      stops at the bound; no wall clock is waited on.
- [ ] 2.2 A conversation the reader stopped himself is never resumed. Verify: a named test asserts zero resumes
      and the report says he stopped it.

## 3. Say it in the reader's words

- [ ] 3.1 New wording codes: continued (with the bound left), stopped by the reader, stopped for a cause the
      bridge cannot name; none asks for a resend. Verify: tests in internal/ui/telegram assert the three
      sentences differ from each other and carry no "send your message again".

## 4. Gate, service, live

- [ ] 4.1 go vet quiet, go test ./... -timeout 90s exit 0 with the counts quoted; rebuild and restart,
      is-active and the journal line of the new start quoted.
