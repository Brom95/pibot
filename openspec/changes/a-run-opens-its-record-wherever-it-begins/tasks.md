# Tasks: a run opens its record wherever it begins

## 1. The record of a run is written when the run begins

- [ ] 1.1 A `RunStart` for a chat that holds no open record opens one.
  Verify: `TestARunThatBeginsWithoutAMessageOpensItsRecord` feeds the stream event of a run start with no door
  having written a record, and asserts `HasOpenRun` answers true for that chat afterwards. Written red first: the
  same event today leaves `HasOpenRun` false.
- [ ] 1.2 A record the message door already opened is left exactly as it was.
  Verify: `TestARecordAlreadyOpenIsLeftAloneByARunStart` opens a record with a named session, feeds a `RunStart`
  after it, and asserts the record still carries that session reference and the start it was given.
- [ ] 1.3 The pass that keeps a run visible replays the draft of a run that began without a message.
  Verify: `TestTheReplayPassKeepsTheDraftOfAWokenRun` leaves a draft open with no record written by any door, sends
  the `RunStart`, runs the replay pass, and asserts the draft was replayed - its id reaches the transport again -
  and that the pass wrote no "nothing to keep" closing for it.

## 2. Nothing a live run produces is dropped because a draft is gone

- [ ] 2.1 A block arriving for a chat with no open draft opens the live view again.
  Verify: `TestABlockArrivingWithNoOpenDraftReopensTheLiveView` deletes the draft of a chat whose record is open,
  sends a run block, and asserts a draft push went out carrying that block instead of the update being ignored.
- [ ] 2.2 A run ending for a chat with no open draft delivers its answer.
  Verify: `TestARunEndingWithNoOpenDraftDeliversItsAnswer` sends a run end whose event carries the answer text for
  a chat with no draft, and asserts the text reached the chat as a message and the ledger recorded that delivery
  before closing the run.
- [ ] 2.3 A run that began without a message is something the drain waits for.
  Verify: `TestADrainCountsAWokenRunAsInFlight` records a run opened by the `RunStart` path, asks the drain how
  many chats are unsettled, and asserts that chat is among them; the journal line `drain: nothing was in flight`
  measured at 11:46:35 on 2026-11-16 is the blindness this row closes.

## 3. The change closes itself out

- [ ] 3.1 The Go suite runs green and the change validates strictly.
  Verify: `go test ./...` prints no FAIL line and `openspec validate a-run-opens-its-record-wherever-it-begins
  --strict` exits clean - both quoted from their own output.
- [ ] 3.2 The wake that the deploy itself causes is the live proof.
  Verify: after the service restart, this machine's journal for the wake of this chat carries a
  `bot: draft replayed chat=` line for that run's draft and a delivery for its ending (a
  `bot: send chat= ... outcome=taken` or a `draft closed ... outcome=taken`), and no
  `draft closed instead of replayed` line for a run whose `emit run_block` lines went on afterwards - quoted from
  the journal, not from a test.
