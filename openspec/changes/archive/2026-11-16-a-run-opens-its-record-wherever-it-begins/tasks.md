# Tasks: a run opens its record wherever it begins

## 1. The record of a run is written when the run begins

- [x] 1.1 A `RunStart` for a chat that holds no open record opens one.
  Verify: `TestARunThatBeginsWithoutAMessageOpensItsRecord` feeds the stream event of a run start with no door
  having written a record, and asserts `HasOpenRun` answers true for that chat afterwards. Written red first: the
  same event today leaves `HasOpenRun` false.
  Measured 2026-11-16: Red first at internal/ui/telegram/woken_run_record_test.go:53: 'the run journal holds no open run for a chat whose run began on the output bus: this is the 11:47:09 closing of a live draft, written here against a fixture'. Green after commit a25bd0d puts 'b.openRunRecordForStream(chatID)' in the contract.RunStart branch of handleStreamEvent: 'go test ./internal/ui/telegram/ -run TestARunThatBeginsWithoutAMessageOpensItsRecord' prints ok. Red re-measured at 12:13:04 by commenting that one call out, which is the proof the test is guarding that write and not the fixture.
- [x] 1.2 A record the message door already opened is left exactly as it was.
  Verify: `TestARecordAlreadyOpenIsLeftAloneByARunStart` opens a record with a named session, feeds a `RunStart`
  after it, and asserts the record still carries that session reference and the start it was given.
  Measured 2026-11-16: 'go test ./internal/ui/telegram/ -run TestARecordAlreadyOpenIsLeftAloneByARunStart' prints ok against the guard in openRunRecordForStream ('if b.runs.HasOpenRun(chatRef(chatID)) { return }', a25bd0d): the single open record still carries session-the-message-named as its session reference and StartedAt equal to the value read before the RunStart event, and OpenRuns() still counts one. Stated honestly: this assertion did not go red before the implementation, because before it nothing wrote a record at run start to disturb the door's record; it guards the guard, and rows 1.1, 1.3 and 2.3 carry the red phase of the write itself.
- [x] 1.3 The pass that keeps a run visible replays the draft of a run that began without a message.
  Verify: `TestTheReplayPassKeepsTheDraftOfAWokenRun` leaves a draft open with no record written by any door, sends
  the `RunStart`, runs the replay pass, and asserts the draft was replayed - its id reaches the transport again -
  and that the pass wrote no "nothing to keep" closing for it.
  Measured 2026-11-16: Red first (woken_run_record_test.go:108): 'the replay pass closed the draft of a run the journal counts as open: it wrote 1 closing line(s): bot: draft closed instead of replayed chat=143 draft_id=1 blocks=2 delivered=true: no run of this chat is open, so the pass that keeps a run visible has nothing to keep' - the 11:47:09 journal line reproduced against a fixture. Green now (a25bd0d): the same test reads one 'draft replayed chat=143' line, zero closing lines and zero rich messages sent, and 'go test ./internal/ui/telegram/' for the whole package prints ok in 7.593s.

## 2. Nothing a live run produces is dropped because a draft is gone

- [x] 2.1 A block arriving for a chat with no open draft opens the live view again.
  Verify: `TestABlockArrivingWithNoOpenDraftReopensTheLiveView` deletes the draft of a chat whose record is open,
  sends a run block, and asserts a draft push went out carrying that block instead of the update being ignored.
  Measured 2026-11-16: Red first (woken_run_record_test.go:137): 'a block of a run the journal counts as open was dropped because no draft was open: the 11:47:38 to 11:52:47 silence of this machine's journal, reproduced' - StreamUpdateHandler returned on ds == nil under the comment 'Ignore updates after the run already finalised (draft gone)'. Green after a25bd0d: that return is now gated by reopenLiveView, the test sees a draft push carrying 'the block that arrived after the view was closed', and a chat with no open record keeps the old silent return (the package suite of 7.593s, including the existing 'late runs should be ignored' test, prints no FAIL).
- [x] 2.2 A run ending for a chat with no open draft delivers its answer.
  Verify: `TestARunEndingWithNoOpenDraftDeliversItsAnswer` sends a run end whose event carries the answer text for
  a chat with no draft, and asserts the text reached the chat as a message and the ledger recorded that delivery
  before closing the run.
  Measured 2026-11-16: Red first (woken_run_record_test.go:163): 'a run ended with no draft open and its answer reached nobody: the 11:52:47 ending of this machine's journal, reproduced' - StreamFinaliseHandler returned under 'Draft gone: the run already finalised; ignore late events'. Green after a25bd0d: for a chat the journal counts open the ending reopens the live view and pays through the usual finalise door, so the test reads one sendRichMessage carrying 'the answer the woken run wrote at the end', HasOpenRun false afterwards and LastDelivery non-empty; a chat with no open record still gets the silent return.
- [x] 2.3 A run that began without a message is something the drain waits for.
  Verify: `TestADrainCountsAWokenRunAsInFlight` records a run opened by the `RunStart` path, asks the drain how
  many chats are unsettled, and asserts that chat is among them; the journal line `drain: nothing was in flight`
  measured at 11:46:35 on 2026-11-16 is the blindness this row closes.
  Measured 2026-11-16: Red measured at 12:13:04 with the run-start write commented out (woken_run_record_test.go:191): 'the drain counts 0 chat(s) unsettled after a run of this chat began with no incoming message: it waits for nothing and cuts a run that is working' - the blindness behind the live line 'drain: nothing was in flight' at 11:46:35. Green with the write in place (a25bd0d): the test drives only the contract.RunStart event, hands manager.NewDrain the bot's own ledger store, and Unsettled() answers 1; restoring the one line printed 'ok github.com/brom/pibot/internal/ui/telegram 0.019s'.

## 3. The change closes itself out

- [x] 3.1 The Go suite runs green and the change validates strictly.
  Verify: `go test ./...` prints no FAIL line and `openspec validate a-run-opens-its-record-wherever-it-begins
  --strict` exits clean - both quoted from their own output.
  Measured 2026-11-16: 'go test ./...' in this checkout at a25bd0d prints no FAIL line and no panic: 'go test ./... 2>&1 | grep -E "FAIL|panic"' returned nothing and the count of FAIL lines measured 0. 'openspec validate a-run-opens-its-record-wherever-it-begins --type change --strict --json' answers "valid": true, "issues": [], summary 1 passed 0 failed. One pre-existing test had to be rewritten on the way: TestTheWiredRootAnswersThePlanningStateOfItsOwnRepository failed with 'the checkout holds [a-run-opens-its-record-wherever-it-begins render-agent-markdown-whole-in-telegram status-line-names-its-count-as-tasks] and the root picked one anyway', because it asserted 'several, picks none' from a checkout whose work records held no active goal; it now reads each change's work.json and asserts the root names the change whose goal is active (ok in internal/app 0.005s), which is the rule the record actually states.
- [x] 3.2 The wake that the deploy itself causes is the live proof.
  Verify: after the service restart, this machine's journal for the wake of this chat carries a
  `bot: draft replayed chat=` line for that run's draft and a delivery for its ending (a
  `bot: send chat= ... outcome=taken` or a `draft closed ... outcome=taken`), and no
  `draft closed instead of replayed` line for a run whose `emit run_block` lines went on afterwards - quoted from
  the journal, not from a test.
  Measured 2026-11-16: The deploy's own wake is the proof, from journalctl --user -u pibot.service. 12:20:01 'emit run_start chat=123456789 draft="1"' followed in the same second by 'bot: the run journal opens a record for chat 123456789 at its run start: no door wrote one (session="…01a1e2ca-c2d8-71e9-ad08-4e5090fd9370.jsonl")' - a line the old binary cannot print, which also says the running binary is the one built at 12:17:44 from a25bd0d. The draft of that woken run was replayed and never closed: 'bot: draft replayed chat=123456789 draft_id=1 blocks=4 quiet=30s' at 12:20:31, draft_id=1 blocks=6 at 12:21:02 and draft_id=2 blocks=5 at 12:21:56. Its ending was delivered: 12:22:05 'emit run_end chat=123456789 draft="1" text="Починено и уже работает…" stop="stop"' then 'bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken', 'bot: draft closed chat 123456789: "2" -> "3" outcome=taken blocks=5 marker=false' and 'bot: send chat 123456789 method=sendRichMessage notify=true outcome=taken' - and the reader's next message at 12:23:10 ('telegram update id=988563140 kind=message chat=123456789 text="Заканчивай работу"') answers the question that message asked him, which is the human half of the proof. No 'draft closed instead of replayed … nothing to keep' line exists for that run: the single grep match since 12:18:40 is the emit run_end line whose text quotes that very phrase from my own report, measured by 'grep -c' returning 1 and read back line by line.
