# Tasks

## 1. Name the cut before reporting it

- [ ] 1.1 A third ending name in internal/contract/run_ending.go for a run cut by a signal, and the adapter
      gives it that name from the event it already receives. Verify: a Go test over the recorded run_error
      shape (text "This operation was aborted", cause unknown) asserts the new name, and an ordinary error
      keeps its own handling.
- [ ] 1.2 The bridge distinguishes its own drain (restart, /reboot, /stop) from an abort it did not cause.
      Verify: named tests - the drain marks the conversation before the signal goes, and the run-error path
      reads that mark instead of guessing from the text.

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
