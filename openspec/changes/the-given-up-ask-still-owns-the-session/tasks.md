# Tasks: the ask the bridge gave up on still owns the session

## 1. Write the red tests first (these are bugs, not new behaviour)

- [x] 1.1 A test that the grace expiry of a closing ask leaves the session busy: drive a call-as-text ending,
  let the grace expire with a millisecond bound, and assert the abandoned turn is ended through the cut the
  bridge already has. Red until the grace-expiry branch ends its own request.
  - Verify: `internal/pi` test names the cut seam call, and a companion case with the compaction clock running
    asserts no cut is asked for.
- [x] 1.2 A test that two saves of the run record do not collide on the temporary file: hold one save inside
  its write, run a second, release, and assert neither rename failed.
  - Verify: `internal/manager` test asserts the file exists with one of the two contents and the captured log
    carries no `cannot replace` line. Red while both spellings share `path + ".tmp"`.

## 2. Close the two

- [x] 2.1 End the abandoned ask's turn from the grace-expiry branch, guarded by the compaction valve, journalled
  with the verdict the cut reported, and with the reader's outcome line untouched.
  - Verify: the 1.1 tests pass, and the bound they assert on is the value the test supplied.
- [x] 2.2 One writer at a time in `RunLedgerStore.Save`, with a temporary name that belongs to the write. The
  dialog ledger is measured already serialised - `save` holds its lock across the write and the rename - so it
  keeps its own spelling and is not folded into this row.
  - Verify: the 1.2 test passes, and the run-ledger save serialises its writers and names its temp file per write.
- [ ] 2.3 State the measurement in the chat the defect bit: the reader's message of 20:17:07 reached the agent at
  20:20:52 only after his own `/stop`, and the record of 20:20:52 was not written.
  - Verify: the report quotes both journal timestamps and the pid they came from.

## 3. Close the change

- [x] 3.1 `go test ./... -timeout 90s` and `go vet ./...` clean.
  - Verify: exit 0 for both, quoted as numbers.
- [ ] 3.2 Rebuild and restart the service the way `AGENTS.md` prescribes.
  - Verify: `systemctl --user is-active pibot.service` answers `active`.
- [ ] 3.3 Archive the change.
  - Verify: the requirement headings above appear in `openspec/specs/run-interruption/spec.md` and
    `openspec/specs/telegram-bridge/spec.md`.
