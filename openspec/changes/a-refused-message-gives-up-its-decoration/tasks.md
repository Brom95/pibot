# Tasks

The door that sends already tries the message twice and records what the transport refused, with the block kinds
named - that is the change archived today as `2026-11-10-name-what-a-refused-delivery-lost`. What is new here is
what the second offer carries: the same content without the statusline structure the bridge added to it. The rows
below are that shape, the doors that inherit it, what the journal says about it, and the battery.

## 1. The second shape

- [ ] 1.1 The message a boundary sends gives up its decoration rather than its content. Verify: `go test
  ./internal/bot -count=1 -run TestADeliveredMessageGivesUpItsDecoration -v` green, with the stand-in transport
  refusing the decorated payload and taking the undecorated one: 2 send calls for that content, the payload the
  transport took carrying the block's prose and holding no `divider` and no `footer` block, no loss recorded, and
  the run notifying once.
- [ ] 1.2 Every door that sends the run's content inherits the second shape, not only the boundary. Verify:
  `go test ./internal/bot -count=1 -run TestEveryDoorThatSendsRunContentTakesTheUndecoratedShape -v` green,
  driving the boundary, the buffer window's emit, the batch flush and the run's answer, each ending with its
  content in the chat and no `divider` or `footer` on the payload the transport took, named per door in the note.
- [ ] 1.3 A payload with nothing to give up is offered as it was built. Verify: `go test ./internal/bot -count=1
  -run TestAMessageWithNothingToGiveUpIsOfferedAsItWasBuilt -v` green, in a chat whose statusline is off: two send
  calls carrying the identical payload, and afterwards the loss line the archived rule already states.
- [ ] 1.4 The live draft keeps what the message had to give up. Verify: `go test ./internal/bot -count=1 -run
  TestTheLiveDraftKeepsWhatTheMessageHadToGiveUp -v` green: after a refusal and a taken undecorated message, every
  draft push of that run still carries the decoration the chat configured.

## 2. What the journal says

- [ ] 2.1 The record names what was taken off. Verify: `go test ./internal/bot -count=1 -run
  TestTheJournalNamesTheDecorationItTookOff -v` green, naming the kinds taken off - for the shape measured live at
  15:16:11 that is `divider` and `footer` - in the same run's records as the refusal.
- [ ] 2.2 The record says which shape arrived, and a healthy send says nothing of the kind. Verify: `go test
  ./internal/bot -count=1 -run TestTheJournalSaysWhichShapeArrived -v` green: one line stating the undecorated
  shape was taken after the decorated one was refused, and on a run whose every send was taken, zero such lines and
  one record per send.
- [ ] 2.3 A lost message names its content, not the decoration. Verify: `go test ./internal/bot -count=1 -run
  TestALostMessageNamesItsContentNotItsDecoration -v` green: both shapes refused, the run's answer still saying
  what the reader did not get, and the kinds it names drawn from what was last offered.

## 3. Words and the whole run

- [ ] 3.1 No word is added to the interface table: what changed is the shape sent and the daemon's record of it.
  Verify: `go test ./internal/ui/telegram -count=1 -run 'TestEveryDetailWordingCodeCarriesWords|TestTheLossSentence
  NamesTheCountAndTheShapes' -v` green with no code added by this change, and the note naming the grep that shows
  the sentence table untouched by its diff.
- [ ] 3.2 The battery is spent on the tree that gives up decoration: `gofmt -l internal/` empty, `go vet ./...`
  clean, `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
- [ ] 3.3 Order is proven not to matter: shuffled runs of `internal/bot` and `internal/ui/telegram` at three seeds
  with `-count=2`. Verify: three runs named by seed in the note, all green.
- [ ] 3.4 The change validates and every row carries its measurement. Verify: the note quotes the validation line
  the tool returns and the open/closed row counts it reports before this row is ticked.
