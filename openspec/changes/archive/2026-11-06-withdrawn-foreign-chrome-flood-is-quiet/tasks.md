# Tasks

The numbers in the proposal are measured on this machine on 2026-11-06, window 04:00-07:10, and every row below
either adds a number or changes behaviour that a number already shows. The measurement is kept in this file, not in
the reader's chat.

## 1. Prove the shape of the noise before changing anything

- [ ] 1.1 Record the rate the reader installed. Quote the `pi-background-tasks` lines that produce the tick -
      `const STATUS_INTERVAL_MS = 1000;` (line 75), `ctx.ui.setWidget('background-tasks', undefined)` (line 516),
      `setStatus` (lines 518, 536), `setInterval` (lines 720-722) - and the `packages` entry in
      `~/.pi/agent/settings.json` that loads it.
  - Verify: those five quotes with their line numbers, and the count of `extension_ui_request` records per minute the
      daemon wrote while no run was going, taken from the journal.
- [ ] 1.2 Attribute the journal volume by kind, the way the proposal did, before and after in the same units.
  - Verify: this row holds the table (kind, lines, bytes) for a fixed window before the change - the 2026-11-06
      numbers being `message_update` 419,703 lines / 53,302,286 bytes, `extension_ui_request` 45,644 lines /
      6,070,652 bytes, the window total 476,605 lines / 62,509,356 bytes, longest line 30,186 bytes,
      `journalctl --disk-usage` 3.8G - and the same table taken over a comparable window after the change, plus
      `journalctl --user -u pibot.service --disk-usage` again.
- [ ] 1.3 Count what the reader actually received from the one-way channel. Over the same window, count the chat
      messages that carried a one-way notice or status, and confirm or refute that the per-second label reached him.
  - Verify: the count with the ids of the messages that did arrive, or the statement that none did, with the method
      counts behind it.

## 2. Make the record counted, with the transcript kept behind a switch

- [ ] 2.1 Pick the interval by measurement, not by taste, and write the number and the reason here.
  - Verify: the interval, the shortest bug-hunt wait it gives, and the rate it costs at the one-second tick.
- [ ] 2.2 Collapse the duplicate write. One record of a fact, at the point that knows the conversation and the kind.
  - Verify: a test that one agent event produces exactly one journal record, and `grep -n "agent bus event\|agent
      event chat=" internal/pi/manager.go` showing the surviving site named in this row.
- [ ] 2.3 Write the interval summary: per conversation, the event kinds with counts, the chrome refusals inside the
      window, and the one-way notices carried and collapsed.
  - Verify: a test that asserts the summary line for a window fed a known event mix, and that the summary is absent
      for a conversation that saw nothing.
- [ ] 2.4 Put the per-event record behind a named switch, default off, and say the switch name in the summary line so
      a reader of the journal learns how to turn the transcript on.
  - Verify: a test that the switch on restores the per-event form byte-for-byte as today's shape (kind and
      conversation on one line per event), and that the default state writes no per-event line.

## 3. The refusal and the repeat

- [ ] 3.1 The chrome refusal names where the request came from, when the record carries the provenance, and stays a
      refusal: no chat message, no invented value.
  - Verify: a test feeding a `setWidget` request with the `sourceInfo` fields the live answer carries
      (`npm:pi-background-tasks`) asserts the method, the count and the source in the record, and asserts nothing
      reached the chat.
- [ ] 3.2 A `notify` repeated verbatim inside one interval is carried once, with the repetition carried as a count.
  - Verify: red-first test - three identical notices in a window produce one concept onward and a count of three; a
      fourth with different text is carried on its own.
- [ ] 3.3 Keep the `setStatus` behaviour the capture proved, now under test rather than under observation.
  - Verify: a test that an unchanged status text produces nothing, a changed one produces one concept, and clearing
      it produces nothing and forgets the key.

## 4. Ask the reader about his own agent environment

- [ ] 4.1 Put the question through the bridge, with the numbers: keep `npm:pi-background-tasks@latest` loaded and the
      bridge refuses it every second quietly, or he drops it from `~/.pi/agent/settings.json`. One question, his
      words, no invented third option.
  - Verify: the question as put and his answer recorded here, and the state of `packages` in
      `~/.pi/agent/settings.json` after his answer, read back rather than assumed.
- [ ] 4.2 Whatever he answers, the behaviour is this change's, not the package's. With the package loaded: chrome
      refused, counted, attributed, quiet. Without it: the summary line stops naming `setWidget`, and nothing in this
      repository assumed the package was there.
  - Verify: the interval summary of a live window in whichever state he chose, quoted here, plus the other state
      proved by a test that feeds the chrome request directly.

## 5. Bring the other change into line, then land it

- [ ] 5.1 Write a pointer in `layered-module-architecture` next to `One-way extension requests reach the chat as
      concepts` (`specs/layer-boundaries/spec.md`): the requirement stands, and the daemon's own record is now owned
      by this change, so a later pass does not re-add the per-event shouting.
  - Verify: the pointer is in that change's file, and `openspec validate layered-module-architecture --strict` passes.
- [ ] 5.2 Repo gate.
  - Verify: `go build ./...`, `go vet ./...`, `gofmt -l` silent, `go test ./...` every package `ok` and no `FAIL`,
      `openspec validate --all --strict` clean; the counts quoted here.
- [ ] 5.3 Land it and read the journal back on the live daemon.
  - Verify: `go build -o ~/.local/bin/pibot .`, `systemctl --user restart pibot.service`, `systemctl --user
      is-active pibot.service` answering `active`, then a fixed window of a real run quoted here: the interval
      summary line, the count of `extension_ui_request` lines (expected: none per request), and the byte total for
      the window beside the number from row 1.2.
- [ ] 5.4 Say what the quiet does not fix. The chat stall and the slow stop belong to `reader-text-steers-the-run` and
      `emergency-stop-for-runs`; this change's close names the byte totals it removed and states plainly that no
      stall was proved to be caused by the noise.
  - Verify: the sentence is in this row, and the two other changes are named by row number, not by mood.
