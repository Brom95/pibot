# Tasks

## 1. Measure before touching anything

- [x] 1.1 Quote the hour's counts as the reason for the change: total lines and bytes for 12:00-13:00 on
  2026-11-06, the per-statement line counts, the share of `message_update`, the disk use of the user journal, and
  the fact that no test depends on the strings being changed.
  - Verify: the numbers are in proposal.md and a reader can reproduce each with one bounded command.
  - Measured 2026-11-06: `38 448` lines, `3,1M` for 12:00:00-13:00:00; per statement `18 912 agent event`,
    `18 881 agent bus event`, `67 emit run_block` (29 966 bytes), `255 telegram raw response` (119 315 bytes),
    one `incoming telegram update` line beside one `raw update id=` line for the same update; of the event pair
    `18 614` are `message_update`, then `tool_execution_update` 74, `message_end` 55, `message_start` 54,
    `tool_execution_start` 31, `tool_execution_end` 30, `turn_start` 27, `turn_end` 27; user journal takes
    `3.8G` on disk; `grep -l` for the five strings over `internal/**/_test.go` answers nothing.

## 2. Three red tests, one per behaviour

- [x] 2.1 A test that a streamed delta writes no journal line while the events that open and close a turn do, with
  the switch turning every event back on. Red before the fix: today each delta writes two lines.
  - Verify: the test fails on the tree as it stands, quoting the delta lines it caught, and passes once the
    default level and the switch exist.
  - Measured 2026-11-06 13:59, `internal/pi/journal_noise_test.go`: red quoting
    `agent event chat=71 type="message_update"` and `…type="tool_execution_update"` for the delta rule, and
    `agent bus event chat=72 type="agent_settled"` beside `agent event chat=72 type="agent_settled"` for the duplicate.
    Because the delta rule's assertion is written against the keeper method, the red was taken by putting the old two
    statements back into the new tree (13:57, copies kept in `/tmp/pibot_keep/`) rather than by checking the old tree
    out; the same four statements' red captures are in 2.2 and 2.3.
- [x] 2.2 A test that a successful raw API answer is summarized and a failed one is not. Red before: every answer,
  successful or not, is dumped in full.
  - Verify: the test asserts the successful answer's body does not reach the log and the failed answer's body does.
  - Measured 2026-11-06 13:58, `internal/telegram/journal_noise_test.go`: red quoting
    `telegram raw response.Method=setMyCommands body={"ok":true,"result":{"marker":"…"}}`. The failed half is a guard
    and is green on both trees: it keeps `description=` in the record, which is the reason Telegram names and the
    thing a reader greps for.
- [x] 2.3 A test that a run block is named (kind, length, first line) rather than printed, and that one update line
  is written per Telegram update rather than two.
  - Verify: the test asserts the block text is absent, the kind and length present, and exactly one update line for
    an update carrying text.
  - Measured 2026-11-06 13:59: the block half red quoting the struct dump across three journal lines with the whole
    thinking text inside it (`run_block … block=&{Kind:thinking Text:… вторая строка размышлений …}`), the update half
    red quoting `pibot: telegram update id=531 …` beside `pibot: raw update id=531`.

## 3. Land it

- [x] 3.1 Implement the keeper, the level and the switch (D1, D2).
  - Verify: 2.1 green, and `grep -c` of the fan-out statement in `internal/pi` answers 0.
  - Done: `worthJournaling` and the switch in `internal/pi/journal.go`, the guard on the decision record in
    `handleEvent`, the fan-out loop moved into `Session.drainAgentBus` which writes no record of its own.
    `grep -c "agent bus event" internal/pi/manager.go` answers 0; `go test ./internal/pi/` green (19 s).
- [x] 3.2 Implement the raw-answer summary (D3).
  - Verify: 2.2 green.
  - Done: `callEnvelope` records `telegram call ok: method=… status=… answer=… bytes` and,
    for a failure, `telegram call failed:` with the same shape plus `error_code=` and `description=`. The re-marshal
    of the answer into the log is gone with it. `go test ./internal/telegram/` green (2.5 s).
- [x] 3.3 Implement the block line and the single update line (D4).
  - Verify: 2.3 green.
  - Done: the run block record names kind, length and a one-line summary through `blockSummary` (a thinking block's
    first line plus `(+more)`, inside 120 runes); `handleUpdate` writes one record through `updateRecord`, which is
    the old payload line and the kind the `incoming` line used to carry. `go test ./internal/bot/` green (7.1 s).
- [x] 3.4 The switch is stated where the operator reads about switches, beside the drain window and the restart
  project directory (the unit file and `install.sh` own that text today).
  - Verify: the name of the switch and what it restores appear in that place.
  - Done: `install.sh` writes a commented `#Environment=PIBOT_LOG_AGENT_EVENTS=1` under the two `Environment=` lines it
    already writes, with what it restores and when to reach for it. Commented on purpose: the unit the daemon runs under
    is written by `install.sh`, and an uncommented line there would put the stream back by default.

## 4. Clean the logs this change measured

- [ ] 4.1 Vacuum the archived journals and report the disk use before and after in the same command's output.
  - Verify: `journalctl --user --disk-usage` quoted before, the vacuum command with its size, and the same reading
    after. The retention setting across reboots is named for the Master to decide and is not touched.
- [ ] 4.2 Re-measure the rate on the live daemon after the restart that carries the fix, over at least ten minutes
  of ordinary work, and state the new lines/hour beside 38 448.
  - Verify: the new number with its window quoted. Where the window has to be produced by the Master's own work,
    name that the row waits on him.

## 5. Close

- [ ] 5.1 Repo gate: `gofmt -l internal`, `go vet ./...`, `go build ./...`, `go test ./...`, `openspec validate
  --all --strict`.
  - Verify: each silent or green, with the two archived-spec `openspec` failures named as the pre-existing pair.
- [ ] 5.2 Report what the journal now answers that it could not before, naming the greps that got cheaper.
  - Verify: the report quotes the before/after numbers from 1.1 and 4.2.
