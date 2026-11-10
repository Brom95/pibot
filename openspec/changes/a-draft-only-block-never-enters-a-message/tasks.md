# Tasks

## 1. The block vocabulary knows the restriction

- [ ] 1.1 The working marker is taken out of the blocks a message is made of, and nothing else moves.
      Verify: a payload of the marker plus a paragraph, a divider and a footer comes back with no `thinking` block
      and with those three in the order they went, as the blocks that went in; it goes red while the marker survives.
- [ ] 1.2 A block of that type carrying other text keeps what it said, in a shape a message may carry.
      Verify: a block saying prose comes back as a details block under the heading thinking is read under, carrying
      that prose; a block whose text is already rich travels unchanged; an empty one leaves nothing behind; it goes
      red if the text is dropped or the shape is not one a message may hold.
- [ ] 1.3 The marker's words are one name, so the door tells marker from content without repeating a string.
      Verify: the constant is the text the marker builder carries and the text the door drops on; it goes red when
      the two spellings part.

## 2. The door to the transport

- [ ] 2.1 No message the bridge offers carries a block only a draft may carry.
      Verify: with the transport refusing any payload carrying `thinking`, every message of a whole run is taken at
      its first offer and no refusal is recorded; it goes red while the run's first message carries the marker
      (measured red: `send 0 carried the block type only a draft may carry ([details divider footer paragraph
      thinking])`).
- [ ] 2.2 The journal names what the door took out.
      Verify: a record `draft-only block taken out of a delivered message chat N: dropped=… rewritten=… kinds=…`,
      whose kinds list holds no `thinking`; it goes red when the payload is changed without a word about it.
- [ ] 2.3 The two records of one refusal still tell one story.
      Verify: the draft closing's kinds and the refusal's kinds differ only by a block only a draft may carry, and
      between them the taking-out record is there; it goes red if a difference is left unexplained.
- [ ] 2.4 A payload with nothing to change is offered as it was and says nothing about it.
      Verify: one send, the decoration intact, no taking-out record written; it goes red if the door starts telling
      the journal about a payload it did not touch.
- [ ] 2.5 The reader's live view keeps the marker.
      Verify: the same run's draft pushes carry `thinking` at least once; it goes red if the rule reaches the draft,
      which is the one place the block belongs.

## 3. The battery and the binary

- [ ] 3.1 The battery passes on the tree this change leaves.
      Verify: gofmt over `internal/`, `go vet ./...`, `go vet -tags telegram_live ./...`, `go test ./...`, the
      architecture guard, `-race` and shuffled runs, each named with the count it came back as.
- [ ] 3.2 The binary is built from a clean tree and says which commit it carries.
      Verify: `go version -m ~/.local/bin/pibot` reads `vcs.revision=<this change's commit>` and `vcs.modified=false`.

## 4. The live run

- [ ] 4.1 After the restart, a run of the chat shows the rule working where it matters.
      Verify: over a new run, `journalctl --user -u pibot.service` carries a `draft-only block taken out` record for
      that chat and no `rich delivery refused` line for it. The number is read from the restarted instance, so this
      row is closed by the process the restart starts, not by this one.
