# Tasks

## 1. Make the bus loss visible

- [ ] 1.1 Log the output bus's dropped count when it moves, naming the chat and the event kind, so a dropped
  question is a journal line instead of silence. Keep the log bounded — it fires on a change in the count, not
  on every publish.
- [x] 1.2 The bus delivers everything it accepted before a reader unsubscribes: the drain flushes the rest of
  the subscriber's queue instead of dropping it, and FlushDone lets a reader wait for that delivery before it
  closes its own channel. Nothing the bus took is thrown away on the way out.
  Measured 2026-12-11: The drain flushes the subscriber queue on unsubscribe and FlushDone signals when the flush is done, so nothing the bus accepted is dropped on the way out. go build ./... clean; go test ./... all eleven packages pass; go test ./internal/ui/telegram/ -race passes with no data race.

## 2. Carry an open question until the reader has it

- [ ] 2.1 Settle the carry cadence and where its clock lives (a short-interval carry in the centre, or a carry
  the bridge asks the dialog door for), recorded in design.md before the code lands.
- [ ] 2.2 The centre carries an open question again until it is answered or the run that asked it ends, each
  carry being the same QuestionAsked report.
- [ ] 2.3 A carried question stops being carried once the reader answers or refuses it, and once the run that
  asked it ends, so a settled question is not carried forever.

## 3. Do not draw a question twice

- [ ] 3.1 At the head of the bridge's QuestionAsked handling, before the stream is closed and the batch is
  flushed, ignore a report whose token is already in the chat's drawn-question memory.
- [ ] 3.2 A carried report for a question not yet drawn is drawn exactly as the first report is, controls and
  all.

## 4. Tests

- [ ] 4.1 A test that a question whose first report is dropped is drawn on the carry, and that the reader is
  asked it.
- [ ] 4.2 A test that a carried report for an already-drawn question draws nothing a second time and re-delivers
  no run content.
- [ ] 4.3 A test that a bus drop is written to the journal.
- [ ] 4.4 The architecture guard still passes: no new dependency edge is introduced by the carry or the dedup.
