# Tasks

## 1. The line, red first

- [x] 1.1 A test proves the defect: an agent process that writes two lines to its error stream has those lines in the
      daemon's log, named by the process, while the process is still alive.
  - Verify: the test is named in the change's evidence and quoted red (the assertion it fails, in its own words) before
    any fix lands.
  - Measured 2026-11-09: Test: `TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives` in `internal/agent/pi/stderr_journal_test.go`. Red, before any fix (the child writes `openspec-pointer: block line` and `openspec-pointer: pass line` to its error stream and then sleeps, so the lines are alive-process lines): `stderr_journal_test.go:85: the child wrote two lines to its error stream while it stayed alive, and the daemon journal holds: ""` - the assertion fails on an empty journal, measured with `-v` at 2026-11-09 23:40. The cause is in the bridge, exactly as the proposal states: `internal/agent/pi/client.go` pointed `cmd.Stderr` at a `bytes.Buffer` nothing read. Green after row 1.2: `go test ./internal/agent/pi/ -count=1` ok, and the line carries the process name the scenario asks for - `pibot: pi stderr pid=2682409: openspec-pointer: block line`.
- [x] 1.2 The error stream is drained as it arrives: one log record per line with the prefix naming the process, and the
      last 4 KiB kept for the exit answer.
  - Verify: the same test green; the exit-answer test still asserts the tail; `go test ./... -timeout 90s` totals
    quoted.
  - Measured 2026-11-09: The stream is drained as it arrives: `stderrSink` (`internal/agent/pi/client.go`) splits the child's error stream into lines, logs each as `pibot: pi stderr pid=<pid>: <line>` outside its own lock, keeps the last 4 KiB (`stderrTailBytes = 4 << 10`) for the exit answer, and flushes a trailing line the child left without a newline. The exit answer carries the tail: when the wait ends the adapter writes `pibot: pi stderr pid=<pid> ended; its error stream tail follows: <tail>`, only when the child wrote something. Same tests green: `TestTheAgentProcessOwnErrorStreamReachesTheDaemonJournalWhileItStillLives`, `TestTheTailOfTheErrorStreamRidesInTheAnswerThatReportsTheProcessGone` (asserts `line 10 of the tail` in the journal and in `Client.StderrTail`, and the 4 KiB bound), `TestTheQuietProcessAddsNothingToTheJournal` (the plumbing writes no line for a silent child). Totals: `go test ./... -timeout 90s` - 13 packages ok, 0 FAIL (`internal/pi` 21.8s, `internal/bot` 7.6s, `internal/agent/pi` 8.8s); `go vet ./...` clean; `go test -race ./internal/agent/pi/ -count=1` ok with 0 `WARNING: DATA RACE`; `gofmt -l internal/` empty.

## 2. It is seen live, and written down

- [ ] 2.1 The pointer's two lines are visible in the journal of a live process.
  - Verify: the run and its time, and the `journalctl --user -u pibot.service | grep openspec-pointer` output quoted -
    the block line and the pass line, both from one process, with its MainPID.
- [x] 2.2 `NOTES.md` records where the invisible lines were going and what reads them now, and the `log-diagnosis`
      skill is checked against that answer.
  - Verify: the dated line in `NOTES.md` quoted, and the skill's commands named as still correct or corrected.
  - Measured 2026-11-09: NOTES.md, the dated section `1020:### 2026-11-09, late - where an extension's own lines were going, and what reads them now`, quoted from it: "Until tonight that stream went into one `bytes.Buffer` in the adapter (`internal/agent/pi/client.go:204-205`, kept on the client at 212) that **nothing read** ... So every one-line message the extensions in this repository write was discarded: the OpenSpec pointer's block line and its pass line, `run-guard`'s 'the run settled with no answer and the guard did not speak', `repo-index`'s warm-state notices, `user-ask`'s refusals." and "What reads them now: `stderrSink` in the adapter (`internal/agent/pi/client.go`) drains the stream as it arrives and writes one daemon log record per line, `pibot: pi stderr pid=<pid>: <line>`". The `log-diagnosis` skill was checked against that answer: its commands (`journalctl --user -u pibot.service -n 100 --no-pager`, the error-signature scan, the binary-state guardrail) are still correct and it gained one step - "Scan the child's own voice. The agent process writes its extensions' one-line messages to its error stream, and the bridge copies them into the journal as `pibot: pi stderr pid=<pid>: ...` ... an absent extension line means nothing until the binary is checked." - because the old procedure would read a missing extension line as evidence the extension was silent.
