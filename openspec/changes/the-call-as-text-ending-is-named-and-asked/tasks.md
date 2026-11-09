# Tasks

## 1. The reader's line comes from the ending

- [ ] 1.1 Red first: a Go test in `internal/bot` delivers a run-end whose whole text is the markup recorded
      live at 18:56:56 (`<tool_call>\n<function=tools.read>…\n</tool_call>`) with the cause carrying pi's raw
      `"stop"`, and asserts the chat is told the line that names `tools.read`. Watch it fail with the 🏁
      sentence quoted back.
  - Verify: the named test, its red line quoted before the fix and its green name after it.
- [ ] 1.2 `classifyRunStop` (or the one place that decides the closing line) treats an ending whose whole
      text is an unexecuted request as `outcomeCallNotExecuted` whatever the cause carried, and the cause
      still wins whenever it names an ending.
  - Verify: the new test is green, `closing_cause_test.go` and `harness_toolcall_test.go` stay green, and a
      named case shows a cause that does name an ending still beating the text.

## 2. The ask budget belongs to the reader's message

- [ ] 2.1 Red first: a Go test in `internal/pi` spends the whole ask budget with two silent endings, then
      hands the session a reader message that joins a run in flight, then delivers a silent ending, and
      asserts the `run closed with no answer` line appears for it. Watch it fail with the ending closing
      silently.
  - Verify: the named test, its red line quoted before the fix and its green name after it.
- [ ] 2.2 Reader text that is steered into a live run and reader text parked for one both refill the same
      budget the starting door refills; `closingAskChainLimit` stays what it is.
  - Verify: the new test is green, `closing_ask_journal_test.go` and `closing_ask_settle_test.go` stay green,
      and the bound is asserted as an existing named case rather than a new number.

## 3. The sentence says what was measured

- [ ] 3.1 The `RunClosedWithoutAnswer` sentence stops claiming a count of asks. It keeps the flag prefix and
      keeps never asking the reader to resend.
  - Verify: `run_closed_without_answer_notice_test.go` extended to refuse any claim about asking or its count,
      the new sentence quoted whole in the evidence, and the tests that hold the prefix and the no-resend rule
      still green.

## 4. Record what this change refuses to claim

- [ ] 4.1 `NOTES.md` carries the dated diagnosis: the two timestamps, the four markup messages, the probe
      measurement that named the ending correctly, the steered message that never refilled the budget, and
      the silence of `run-guard` at 18:56:56 as an open finding with its own name.
  - Verify: `grep -n` in NOTES.md names the dated line, and the line carries all five facts by number.

## 5. Gate and live service

- [ ] 5.1 `go vet ./...` quiet, `go test ./... -timeout 90s` exit 0 with no `FAIL` line, the test count
      quoted against the baseline taken before the edit.
  - Verify: the three numbers in the evidence — the baseline count, the count after, and the wall time.
- [ ] 5.2 Rebuild and restart once, the service reported active with its new MainPID and the journal line of
      the new start quoted.
  - Verify: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`,
      `systemctl --user is-active` answering `active`, and the new `MainPID` with its timestamp quoted.
