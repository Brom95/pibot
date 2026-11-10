# Tasks

The door that sends already tries the message twice and records what the transport refused, with the block kinds
named - that is the change archived today as `2026-11-10-name-what-a-refused-delivery-lost`. What is new here is
what the second offer carries: the same content without the statusline structure the bridge added to it. The rows
below are that shape, the doors that inherit it, what the journal says about it, and the battery.

## 1. The second shape

- [x] 1.1 The message a boundary sends gives up its decoration rather than its content. Verify: `go test
  ./internal/bot -count=1 -run TestADeliveredMessageGivesUpItsDecoration -v` green, with the stand-in transport
  refusing the decorated payload and taking the undecorated one: 2 send calls for that content, the payload the
  transport took carrying the block's prose and holding no `divider` and no `footer` block, no loss recorded, and
  the run notifying once.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestADeliveredMessageGivesUpItsDecoration -v` → PASS. The stand-in transport answers 400 RICH_MESSAGE_BLOCK_UNSUPPORTED for a payload carrying `divider` or `footer` - the live posture of 15:16:11, not a scripted queue: 2 send calls for that content, the first payload holding both `divider` and `footer`, the payload the transport took holding neither and carrying the block's prose ("the prose the reader was nearly denied"); the run's answer arrived; 0 messages speaking of a loss; 0 records `after 2 attempts`; notifying sends 1. Commit 49b2cb6.
- [x] 1.2 Every door that sends the run's content inherits the second shape, not only the boundary. Verify:
  `go test ./internal/bot -count=1 -run TestEveryDoorThatSendsRunContentTakesTheUndecoratedShape -v` green,
  driving the boundary, the buffer window's emit, the batch flush and the run's answer, each ending with its
  content in the chat and no `divider` or `footer` on the payload the transport took, named per door in the note.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestEveryDoorThatSendsRunContentTakesTheUndecoratedShape -v` → PASS, four subtests, each driven by its own door and each ending with the same prose in the chat carrying no `divider` and no `footer` on the payload the transport took: `the_block_boundary` (StreamUpdateHandler after the floor passed), `the_buffer_window` (window backdated 31 seconds, `emitBufferMessages`), `the_batch` (draft last refreshed 31 seconds ago so the safety net is the delivery, batch Start backdated 31 seconds, `flushExpiredBatches`), `the_run's_answer` (`StreamFinaliseHandler`, notifying sends 1). The doors themselves were rewired to one place - `sendRichContent` at internal/bot/bot.go, called by the boundary, `emitBufferMessages`, `sendBufferIfActive`, `flushBatch`, `closeStreamForQuestion` and `sendAnswerBlocks` - so no door carries the rule. Commit 49b2cb6.
- [x] 1.3 A payload with nothing to give up is offered as it was built. Verify: `go test ./internal/bot -count=1
  -run TestAMessageWithNothingToGiveUpIsOfferedAsItWasBuilt -v` green, in a chat whose statusline is off: two send
  calls carrying the identical payload, and afterwards the loss line the archived rule already states.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestAMessageWithNothingToGiveUpIsOfferedAsItWasBuilt -v` → PASS, in a chat whose statusline is off (the fixture wires no statusline, so nothing of the bridge's own making is in the payload): the two offers of the refused message carry the identical payload - the same kinds list and the same text, compared in the test - the journal carries `offering it once more`, and the run's answer states `One message of this run was refused by the transport twice`. D4 kept: the second knock happens even when stripping would change nothing, so the loss sentence never speaks of two offers that were not made. Commit 49b2cb6.
- [x] 1.4 The live draft keeps what the message had to give up. Verify: `go test ./internal/bot -count=1 -run
  TestTheLiveDraftKeepsWhatTheMessageHadToGiveUp -v` green: after a refusal and a taken undecorated message, every
  draft push of that run still carries the decoration the chat configured.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestTheLiveDraftKeepsWhatTheMessageHadToGiveUp -v` → PASS: the run delivered that content undecorated (a taken send carrying the block's prose with neither `divider` nor `footer`), and every draft push of the same run - read off the transport's own `sendRichMessageDraft` records, 2 of them or more - still carried the decoration the chat configured (a `divider` or a `footer` on each push). The degradation touches messages only; the reader's live view is untouched. Commit 49b2cb6.

## 2. What the journal says

- [x] 2.1 The record names what was taken off. Verify: `go test ./internal/bot -count=1 -run
  TestTheJournalNamesTheDecorationItTookOff -v` green, naming the kinds taken off - for the shape measured live at
  15:16:11 that is `divider` and `footer` - in the same run's records as the refusal.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestTheJournalNamesTheDecorationItTookOff -v` → PASS. The record read: `bot: rich delivery refused chat 82, offering the same content without its statusline decoration: kinds_offered=… taken_off=divider,footer error=telegram api error: … 400 … RICH_MESSAGE_BLOCK_UNSUPPORTED` - the test reads `taken_off=` off that line and requires both `divider` and `footer`, and requires `kinds_offered=` to be there so the refused payload's own shapes are named beside them. Commit 49b2cb6.
- [x] 2.2 The record says which shape arrived, and a healthy send says nothing of the kind. Verify: `go test
  ./internal/bot -count=1 -run TestTheJournalSaysWhichShapeArrived -v` green: one line stating the undecorated
  shape was taken after the decorated one was refused, and on a run whose every send was taken, zero such lines and
  one record per send.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestTheJournalSaysWhichShapeArrived -v` → PASS, both readings in one test. The degraded half: the line `bot: undecorated message taken chat 83: the decoration the transport would not take was divider,footer` is written after the decorated shape was refused and the bare one taken. The clean half: a run whose every send was taken writes 0 lines about shapes, and the count of `bot: send chat 84 method=sendRichMessage` records equals the count of rich sends the transport was given (one record per send). Commit 49b2cb6.
- [x] 2.3 A lost message names its content, not the decoration. Verify: `go test ./internal/bot -count=1 -run
  TestALostMessageNamesItsContentNotItsDecoration -v` green: both shapes refused, the run's answer still saying
  what the reader did not get, and the kinds it names drawn from what was last offered.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestALostMessageNamesItsContentNotItsDecoration -v` → PASS. The transport is set to refuse the `details` kind, so both shapes of the interim message fail while the answer, which carries no `details`, still gets through: the journal holds `after 2 attempts`, the answer carries `refused by the transport twice … what they held:`, and the kinds after that colon name neither `divider` nor `footer` - the decoration given up for the last offer is not counted among what the reader lost. D5 held. Commit 49b2cb6.

## 3. Words and the whole run

- [x] 3.1 No word is added to the interface table: what changed is the shape sent and the daemon's record of it.
  Verify: `go test ./internal/ui/telegram -count=1 -run 'TestEveryDetailWordingCodeCarriesWords|TestTheLossSentence
  NamesTheCountAndTheShapes' -v` green with no code added by this change, and the note naming the grep that shows
  the sentence table untouched by its diff.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run 'TestEveryDetailWordingCodeCarriesWords|TestTheLossSentenceNamesTheCountAndTheShapes' -v` → both PASS, and no code was added by this change: the scan requires the codes as they stand, and the loss sentence is the one the change archived today already wrote. `git show --name-only --format= 49b2cb6` lists four files - internal/bot/bot.go, internal/bot/bot_test.go, internal/bot/cadence_stop_switch_typing_test.go, internal/bot/decoration_refusal_test.go - and `git show --stat 49b2cb6 -- internal/ui/telegram/wording.go` prints nothing, so the sentence table was not touched. What changed is the shape sent and what the daemon's journal says about it.
- [x] 3.2 The battery is spent on the tree that gives up decoration: `gofmt -l internal/` empty, `go vet ./...`
  clean, `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
  Measured 2026-11-10: The battery, run on the tree of commit 49b2cb6: `gofmt -l internal/` prints nothing; `go vet ./...` prints nothing; `go test ./... -count=1` → 13 packages `ok`, 0 FAIL; the architecture guard `go test . -count=1` → `ok github.com/brom/pibot 0.072s`; `go test -race ./... -count=1` → 13 packages `ok` and 0 occurrences of `WARNING: DATA RACE` (grep -c answered 0).
- [x] 3.3 Order is proven not to matter: shuffled runs of `internal/bot` and `internal/ui/telegram` at three seeds
  with `-count=2`. Verify: three runs named by seed in the note, all green.
  Measured 2026-11-10: Six shuffled runs on the tree of commit 49b2cb6: `go test ./internal/bot ./internal/ui/telegram -count=2 -shuffle=11` → 2 packages ok, 0 fail; `-shuffle=22` → 2 ok, 0 fail; `-shuffle=33` → 2 ok, 0 fail. Each seed was run twice, once to read the ok count and once to read the failure count, so six runs in all, and no test in the two packages needs an order.
- [x] 3.4 The change validates and every row carries its measurement. Verify: the note quotes the validation line
  the tool returns and the open/closed row counts it reports before this row is ticked.
  Measured 2026-11-10: Read before this row was ticked. The validator on the change answers `"valid": true, "issues": []` (items 1, passed 1, failed 0, durationMs 189). The change list answers `a-refused-message-gives-up-its-decoration: 1 open of 11 rows (10 closed)` - the one open row being this one, and each of the other ten notes names the command it was measured with and the number it read. The propose artifacts are commit 1e3dac5, the implementation commit 49b2cb6.
