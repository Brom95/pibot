# Tasks

The door is already there: `deliverDraftBlocks` turns what a draft carried into a message for every path that
closes a draft - the block boundary, the mid-run answer, the buffer window, the reader's stop, the run's closing -
and the closing already writes one record of its own. The rows below put the retry, the outcome and the loss
account inside that door, and give the reader the sentence the table will hold. No row of this change waits on a
refusal happening: the stub transport answers `400 RICH_MESSAGE_BLOCK_UNSUPPORTED` on cue.

## 1. The closing names the outcome, not the intent

- [ ] 1.1 `delivered=` in the closing record answers the transport, not the intention to send. Verify:
  `go test ./internal/bot -count=1 -run TestTheClosingRecordStatesTheTransportsOutcome -v` green, both branches
  from the stub: a refusal leaves `delivered=false` on that closing and no record of the same closing claims the
  content was delivered; a taken message leaves `delivered=true` and the closing holds exactly one record.
- [ ] 1.2 A refused delivery records the kinds of block its payload held. Verify: `go test ./internal/bot
  -count=1 -run TestARefusedDeliveryNamesTheBlockKindsItCarried -v` green, naming every kind present in the
  refused payload, including the kinds the statusline laid over it.
- [ ] 1.3 The delivery is retried once, and an attempt that then succeeds costs the reader nothing. Verify:
  `go test ./internal/bot -count=1 -run TestARefusedDeliveryIsRetriedOnce -v` green, asserting two send calls, one
  message the chat keeps, and no loss recorded; and a delivery the transport's own 429 loop brought through
  records no loss and is sent once.

## 2. The reader is told what he did not get

- [ ] 2.1 Twice refused content is kept as a loss of the run, not of the draft that noticed it. Verify: `go test
  ./internal/bot -count=1 -run TestATwiceRefusedDeliveryIsKeptAsALossOfTheRun -v` green, with the loss still held
  after the draft that noticed it was replaced at a later boundary.
- [ ] 2.2 The run's answer carries one line naming how many messages were lost and which kinds of block they
  held. Verify: `go test ./internal/bot -count=1 -run TestTheRunsAnswerSaysWhatTheReaderDidNotGet -v` green,
  asserting the table's sentence, the count, the kinds, and the whole run's notifying count still equal to one.
- [ ] 2.3 A stopped run carries that line in its acknowledgement, and the run still notifies once. Verify:
  `go test ./internal/bot -count=1 -run TestAStoppedRunNamesWhatWasLostInItsAcknowledgement -v` green.
- [ ] 2.4 A run that lost nothing says nothing about loss. Verify: `go test ./internal/bot -count=1 -run
  TestARunThatLostNothingSaysNothingAboutLoss -v` green, and the existing finalise and stop tests -
  `TestFinaliseDeliversTheOpenDraft`, `TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce` - pass with their
  own expectations unchanged, named by their diff hunks in the note.

## 3. The words and the whole run

- [ ] 3.1 The loss sentence is a wording-table row under its own code, and no word of it is spelled where the loss
  is recorded or where the answer is composed. Verify: `go test ./internal/ui/telegram -count=1 -run
  'TestEveryDetailWordingCodeCarriesWords|TestWording' -v` green with the new code carrying its sentence, and
  `go test ./internal/contract -count=1 -run TestVocabularyGuard -v` green.
- [ ] 3.2 The battery is spent on the tree that names refusals: `gofmt -l internal/` empty, `go vet ./...` clean,
  `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
- [ ] 3.3 Order is proven not to matter: shuffled runs of `internal/bot` at three seeds with `-count=2`. Verify:
  three runs named by seed in the note, all green.
- [ ] 3.4 The change validates and every row carries its measurement. Verify: the note quotes the validation line
  the tool returns and the open/closed row counts it reports before this row is ticked.
