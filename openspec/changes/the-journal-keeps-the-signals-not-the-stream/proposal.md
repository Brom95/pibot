# The journal keeps the signals, not the stream

## Why, measured

`journalctl --user -u pibot.service --since 12:00:00 --until 13:00:00` - one hour of an ordinary working day on
2026-11-06: **38 448 lines, 3.1 MB**. The reader's own unit journal is part of the reason the user journal has grown
to **3.8G** (`journalctl --user --disk-usage`).

Two statements account for almost all of it:

| lines in the hour | statement |
|---|---|
| 18 912 | `agent event chat=%s type=%q` (manager.go:1619) |
| 18 881 | `agent bus event chat=%s kind=%v type=%q` (manager.go:1022) |
| 67 (30 KB) | `emit run_block ... block=%+v` - the whole block, thinking text included (manager.go:2117) |
| 255 (119 KB) | `telegram raw response.Method=%s body=%s` - the whole HTTP body, `getUpdates` payloads included (client.go:255) |
| 2 | `incoming telegram update id=%d kind=%s` beside `raw update id=%d kind=message chatID=%d text=%q` - the same update twice (bot.go:1026 and 1019) |

Inside the pair, **18 614 of 18 912 are `message_update`**: one line for every streamed delta, written twice, once of
them with an empty `kind=` (`kind=%v` over a nil-valued field). That is 37 228 lines, 96.8% of the hour, and it names
nothing a reader could act on.

No test depends on any of these five strings: `grep -l` over `internal/**/_test.go` for `emit run_block`,
`agent event chat`, `agent bus event`, `incoming telegram update`, `raw response.Method` returns nothing.

## Why it matters now, twice over

- Diagnosis got slower than the bug. Row 4.2 of `command-menu-carries-this-project` needed one line
  (`menu registered ... total=18`), and finding it in 38 448 lines of deltas meant grepping a 3.1 MB hour, twice, and
  one of those greps ran long enough that the Master stopped it (Master, 13:0x: «кажется на такие задачи надо ставить
  таймаут» - the timeouts are in place now, and the noise is what made them necessary).
- The noise lies by omission. The duplicate pair made `kind=` look like a field the adapter never fills; the
  `run_block` dump buried the one thing worth reading (the block kind) inside thousands of characters of thinking text
  that the reader already receives in the chat.

## Direction

One record per signal, and the signal is the thing that changed. A streamed delta is not a signal. A raw API answer
that succeeded is not a signal; one that failed is. What the reader is told in the chat is not repeated in the
journal in full. When a human needs the stream, one switch turns it back on.

## Not in this change

- The journald retention setting belongs to the reader's machine, not to this repository. The archived journals get
  vacuumed once (`journalctl --user --vacuum-size=...`), and the number to keep is named for him to set.
- The held-back extension chrome was left under `foreign-chrome-flood-is-quiet` when this change was written; that change
  is withdrawn (2026-11-06) with its cause removed from the machine, and the two obligations it left alive are recorded in
  `layered-module-architecture` row 13.7. This change stays about the lines pibot writes itself.

## Impact

- New capability `diagnostic-journal`: the journal is an observable this project owns, and it has had no spec.
- `internal/pi/manager.go` (two event log statements, the `run_block` statement), `internal/telegram/client.go`
  (raw response), `internal/bot/bot.go` (the duplicated update line).
- Tests: red-first for each of the three behaviours below (AGENTS.md: behaviour that already differs from what the
  reader expects is a bug, and this is the journal answering a question nobody asked).
- What the operator reads changes shape, so it is stated here rather than left to be discovered: a successful interface
  call answers `pibot: telegram call ok: method=… status=… answer=… bytes` where its whole body used to sit; a failed
  one answers `pibot: telegram call failed:` with the method, the answer size, `error_code=` and `description=`; a run
  block is kind, length and one line instead of the Go struct; and one Telegram update is one record naming the chat
  and the text, not two.
