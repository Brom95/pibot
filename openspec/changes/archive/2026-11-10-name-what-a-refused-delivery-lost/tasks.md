# Tasks

The door is already there: `deliverDraftBlocks` turns what a draft carried into a message for every path that
closes a draft - the block boundary, the mid-run answer, the buffer window, the reader's stop, the run's closing -
and the closing already writes one record of its own. The rows below put the retry, the outcome and the loss
account inside that door, and give the reader the sentence the table will hold. No row of this change waits on a
refusal happening: the stub transport answers `400 RICH_MESSAGE_BLOCK_UNSUPPORTED` on cue.

## 1. The closing names the outcome, not the intent

- [x] 1.1 `delivered=` in the closing record answers the transport, not the intention to send. Verify:
  `go test ./internal/bot -count=1 -run TestTheClosingRecordStatesTheTransportsOutcome -v` green, both branches
  from the stub: a refusal leaves `delivered=false` on that closing and no record of the same closing claims the
  content was delivered; a taken message leaves `delivered=true` and the closing holds exactly one record.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestTheClosingRecordStatesTheTransportsOutcome -v` → PASS, subtests taken and refused both green. Taken half: one record of that send only (`bot: send chat 71 method=sendRichMessage notify=false outcome=taken`, count 1), 1 rich send, no refusal record. Refused half: 2 records `outcome=refused: telegram api error … RICH_MESSAGE_BLOCK_UNSUPPORTED` (the two attempts), 0 records claiming `outcome=taken`, closing line `draft closed chat 72: "1" -> "2" outcome=refused blocks=2 …`. The old field `delivered=` left the journal with it; `TestAClosedDraftNamesBothEndsInTheJournal` reads `outcome=taken` now and passes in the same run. Commit a8d953e.
- [x] 1.2 A refused delivery records the kinds of block its payload held. Verify: `go test ./internal/bot
  -count=1 -run TestARefusedDeliveryNamesTheBlockKindsItCarried -v` green, naming every kind present in the
  refused payload, including the kinds the statusline laid over it.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestARefusedDeliveryNamesTheBlockKindsItCarried -v` → PASS. The refusal record `bot: rich delivery refused chat 73 after 2 attempts: kinds=thinking,details,paragraph …` was compared in both directions against the kinds read out of the captured payload by an independent walk of the same rich message (the test's own `payloadKinds`, not the bridge's `blockKinds`): every kind the payload held is named in the record, and the record names nothing the payload did not carry. The closing line carries the identical list (`kinds=thinking,details,paragraph`). Commit a8d953e.
- [x] 1.3 The delivery is retried once, and an attempt that then succeeds costs the reader nothing. Verify:
  `go test ./internal/bot -count=1 -run TestARefusedDeliveryIsRetriedOnce -v` green, asserting two send calls, one
  message the chat keeps, and no loss recorded; and a delivery the transport's own 429 loop brought through
  records no loss and is sent once.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestARefusedDeliveryIsRetriedOnce -v` → PASS. One refusal queued: 2 `sendRichMessage` calls for the closed content (`… outcome=refused: … 400 … RICH_MESSAGE_BLOCK_UNSUPPORTED`, then the journal line `bot: rich delivery refused chat 74, offering it once more`, then `… outcome=taken`), one message in the chat, no loss record (0 lines `after 2 attempts`), the run's answer free of any loss sentence, notifying count 1. A send the transport's own 429 loop brings through is unaffected - the loop lives in internal/telegram/client.go (max429Retries) and never reaches this door; `TestFinaliseDeliversTheOpenDraft` and `TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce` pass unchanged in the same package run. Commit a8d953e.

## 2. The reader is told what he did not get

- [x] 2.1 Twice refused content is kept as a loss of the run, not of the draft that noticed it. Verify: `go test
  ./internal/bot -count=1 -run TestATwiceRefusedDeliveryIsKeptAsALossOfTheRun -v` green, with the loss still held
  after the draft that noticed it was replaced at a later boundary.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestATwiceRefusedDeliveryIsKeptAsALossOfTheRun -v` → PASS. The first boundary's message was refused twice, the draft that carried it was replaced at the next boundary and that closing was taken, and the run's answer still named exactly one lost message: `One message of this run was refused by the transport twice and never reached this chat: what they held: …`. The account lives on the Bot against the chat (`lostDeliveries`, cleared at StreamStartHandler), not on the Draft - design D1. Commit a8d953e.
- [x] 2.2 The run's answer carries one line naming how many messages were lost and which kinds of block they
  held. Verify: `go test ./internal/bot -count=1 -run TestTheRunsAnswerSaysWhatTheReaderDidNotGet -v` green,
  asserting the table's sentence, the count, the kinds, and the whole run's notifying count still equal to one.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestTheRunsAnswerSaysWhatTheReaderDidNotGet -v` → PASS. Two refusals twice over, and the notifying answer carried `2 messages of this run were refused by the transport twice and never reached this chat: what they held: thinking, details, paragraph.`; the loss was spoken of exactly once across the four messages of the run; `notifyingSends` = 1 for the whole run; no `had no message to ride` line in the journal. That the number arrives whole is held by `go test ./internal/ui/telegram -count=1 -run 'TestALineOpeningWithANumberKeepsItsNumber|TestARealListMarkerIsStillStripped' -v` → both PASS: lines opening with `2 messages`, `2026` and `42 blocks` arrive untouched, `- 3 items` keeps its 3, while `1. `, `2) ` and `- ` are still taken as markers. Found and fixed in `listMarkerLen` (internal/ui/telegram/markdown_entities.go), design D8; commit a8d953e.
- [x] 2.3 A stopped run carries that line in its acknowledgement, and the run still notifies once. Verify:
  `go test ./internal/bot -count=1 -run TestAStoppedRunNamesWhatWasLostInItsAcknowledgement -v` green.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestAStoppedRunNamesWhatWasLostInItsAcknowledgement -v` → PASS. The stop arrives as the control the reader presses (`dispatchCallback(b, "nav:action:stop")` in chat 42), not as a call to the function behind it. One interim message was refused twice before the press; the acknowledgement the stop sent carries both the stop sentence and `refused by the transport twice … what they held: …`; `notifyingSends(ft)` = 1 across the whole stopped run. Commit a8d953e.
- [x] 2.4 A run that lost nothing says nothing about loss. Verify: `go test ./internal/bot -count=1 -run
  TestARunThatLostNothingSaysNothingAboutLoss -v` green, and the existing finalise and stop tests -
  `TestFinaliseDeliversTheOpenDraft`, `TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce` - pass with their
  own expectations unchanged, named by their diff hunks in the note.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestARunThatLostNothingSaysNothingAboutLoss -v` → PASS: 3 messages (two closed blocks and the notifying answer), none of them containing `refused by the transport` or `what they held`, notifying count 1, and 0 lines `rich delivery refused` in the journal. The two earlier tests named in the row were run by name in the same package and pass with their bodies untouched - `go test ./internal/bot -count=1 -v -run 'TestFinaliseDeliversTheOpenDraft|TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce'` → both PASS; the diff of commit a8d953e touches exactly one pre-existing test body, `TestAClosedDraftNamesBothEndsInTheJournal` in internal/bot/cadence_delivery_test.go, and only its reading of the renamed record (`delivered=true` → `outcome=taken`), plus the wording-code list in internal/ui/telegram/wording_centre_scan_test.go.

## 3. The words and the whole run

- [x] 3.1 The loss sentence is a wording-table row under its own code, and no word of it is spelled where the loss
  is recorded or where the answer is composed. Verify: `go test ./internal/ui/telegram -count=1 -run
  'TestEveryDetailWordingCodeCarriesWords|TestWording' -v` green with the new code carrying its sentence, and
  `go test ./internal/contract -count=1 -run TestVocabularyGuard -v` green.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run 'TestEveryDetailWordingCodeCarriesWords|TestWording' -v` → PASS (with `LostOneDelivery`, `LostSeveralDeliveries`, `LostDeliveryKindsLabel` added to the codes the scan requires, and `TestTheLossSentenceNamesTheCountAndTheShapes` PASS: singular, plural, no-shapes and no-decoration readings). `go test ./internal/contract -count=1 -run TestVocabularyGuard -v` → PASS (`TestVocabularyGuardRejectsForeignNames`). The three sentences live only in `sentences` in internal/ui/telegram/wording.go; internal/bot passes the count and the kinds as data (`tui.LostDeliveriesNotice(messages, kinds)`) and spells no word of the sentence - grep for "refused by the transport" in internal/bot/bot.go returns nothing but the log line that quotes the composed notice.
- [x] 3.2 The battery is spent on the tree that names refusals: `gofmt -l internal/` empty, `go vet ./...` clean,
  `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
  Measured 2026-11-10: The battery, run on the tree of commit a8d953e: `gofmt -l internal/` prints nothing; `go vet ./...` prints nothing; `go test ./... -count=1` → 13 packages `ok` (bot, agent, agent/pi, app, config, contract, format, manager, pi, telegram, ui, ui/telegram and the root guard), 0 FAIL; the architecture guard `go test . -count=1` → `ok github.com/brom/pibot 0.078s`; `go test -race ./... -count=1` → 13 packages `ok` and 0 occurrences of `WARNING: DATA RACE` (counted by grep -c, which answered 0).
- [x] 3.3 Order is proven not to matter: shuffled runs of `internal/bot` at three seeds with `-count=2`. Verify:
  three runs named by seed in the note, all green.
  Measured 2026-11-10: Six shuffled runs on the tree of commit a8d953e: `go test ./internal/bot ./internal/ui/telegram -count=2 -shuffle=11` → 2 packages ok, 0 fail; `-shuffle=22` → 2 ok, 0 fail; `-shuffle=33` → 2 ok, 0 fail. Each seed was run twice (once to read the counts, once to read the failure count), so six runs in all, and no test in the two packages needs an order.
- [x] 3.4 The change validates and every row carries its measurement. Verify: the note quotes the validation line
  the tool returns and the open/closed row counts it reports before this row is ticked.
  Measured 2026-11-10: Read before this row was ticked. The validator on the change answers `"valid": true, "issues": []` (items 1, passed 1, failed 0, durationMs 104). The change list answers `name-what-a-refused-delivery-lost: 1 open of 11 rows (10 closed)` - the one open row being this one, and every one of the other ten carries a note naming the command it was measured with and the number it read. Implementation commit a8d953e; the propose artifacts sit on f4a10a5; the two changes finished earlier today are archived as 2026-11-10-send-each-block-as-its-own-message and 2026-11-10-show-tool-calls-whole-while-they-run (commit 06a6451).
