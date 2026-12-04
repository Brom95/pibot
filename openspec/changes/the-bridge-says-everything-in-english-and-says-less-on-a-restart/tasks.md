# Tasks

## 1. The sentence the chat was shown twice

The measured pair - two `sendRichMessage ... outcome=taken` lines for chat 123456789 at 2026-12-04 06:07:41 and two at 06:09:06 - is first traced to the doors that made the calls, then held by a test that can fail, then stopped at the door. Rows 6.1 to 6.4 do this group.

## 2. A rich block carries the words, not the escapes

Two calls put MarkdownV2-escaped text into rich blocks (`internal/ui/telegram/bot.go:5719`, `internal/ui/telegram/render_blocks.go:334`). They come out; the escaping stays with the MarkdownV2 doors (`bot.go:2158`, `bot.go:5782`, `bot.go:5799`, `menu_screen.go:64`). Whether the repair step `UnescapeRichText` still has a path to repair is measured, not assumed. Rows 6.5 to 6.7 do this group.

## 3. The reboot sentence says what the reader can act on

Each part of today's reboot and wake-up sentences is checked against the live journal before it is kept or cut, `ReportSelfRestartEnded` is checked for a sender, and the rewritten notice carries the fact plus the reader's own control while the unit name and the control text stay in the journal. Rows 6.8 to 6.10 do this group.

## 4. The journal holds one line for one agent-side fact

The line `self-restart: armed: ...` stood twice at 2026-12-02 15:08:48 - bare, and as `pibot: pi stderr pid=1866871: ...`. The unit's own journal path is the extra one; the bridge's record of the error stream stays. Rows 6.11 and 6.12 do this group.

## 5. The project's words are English

540 Cyrillic lines across 126 `.go` files, 28 in `install.sh`, 6 in `tools/agent-environment/agent-env.sh`, and Cyrillic example text in `openspec/specs/agent-message-streaming/spec.md` move to English. The exception is named: a fixture that holds a reader's own words keeps them, because the direction it tests is his language. Rows 6.13 to 6.17 do this group.

## 6. The rows of this change, in the order they are worked

- [ ] 6.1 Write the test the double copy answers: one system sentence of one run reaches the chat once while two doors hold its copy. `go test ./internal/ui/telegram/ -run TestASystemSentenceReachesTheChatOnce -v` fails naming the second message that carries it.
Row 6.18 is the gate over the whole tree: the build, the test suite, the unit's wiring tests, and the Cyrillic count over the checkout with the named exception quoted.
- [x] 6.2 Name from the live journal which doors made the two calls of one measured pair, with the `draft closed` and `emit run_block` lines of the same second as witnesses; the row closes on the quoted lines.
  Measured 2026-12-04: Measured 2026-12-04 against the live journal of pibot.service: both pairs named in the proposal are one door, not two. At 06:07:37 the draft push failed - pibot: telegram call failed: method=sendRichMessageDraft status=400 ... RICH_MESSAGE_TEXT_TOO_LONG, then bot: saveDraft interim chat 123456789 with the same error; at 06:07:40 bot: rich payload split to fit Telegram's budgets chat 123456789: blocks=61 chars=34155 parts=2; at 06:07:41 two sends - answer=28078 bytes and answer=14058 bytes, each followed by bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken - then bot: draft closed chat 123456789: 320 -> 321 outcome=nothing-to-send blocks=10 marker=true. The second pair is the same shape: 06:09:01 RICH_MESSAGE_TEXT_TOO_LONG, 06:09:05 blocks=44 chars=33293 parts=2, 06:09:06 sends of 32280 and 6918 bytes, then draft closed 324 -> 325. Both belong to trace 988564707, this session's own run. The door is sendRichContent splitting one payload over richPayloadParts (internal/ui/telegram/bot.go), not two delivery doors. Aggregate over 2026-12-01T00:00:00 to 2026-12-04: 3836 bot: send chat lines, 78 rich payload split lines, 527 send pairs within one second, 81 of them with a split line within 6 seconds behind them. What the journal cannot answer: bot: send chat names no content, so a pair with no split line behind it is not evidence of one sentence sent twice; the duplicate the reader saw has to be shown by the content a chat holds, not by counting send lines.

- [ ] 6.3 Stop the second copy at the door 6.2 names, so one system sentence of one run reaches the chat once; the test 6.1 wrote goes green and the delivery tests the change archived on 2026-12-04 holds stay green.
- [x] 6.4 Answer whether the pair 6.2 traced is the reboot notice the reader named or a different message, and say which message it was; the row closes on the journal lines and the message it names.
  Measured 2026-12-04: Answered from the same reading that closed 6.2 (2026-12-04): the pairs at 06:07:41 and 06:09:06 are not the reboot notice the reader named (journal id=988564709, 2026-12-04 06:23:41: это особенно видно в сообщении о том, что сессия будет перезагружена). They are one interim delivery of this session's own run (trace 988564707) sent as the two parts of a split payload - 28078 + 14058 bytes after blocks=61 chars=34155 parts=2, and 32280 + 6918 bytes after blocks=44 chars=33293 parts=2 - each pair followed by the draft closing line of the same run (320 -> 321, 324 -> 325). What the reader pointed at is a message whose words carry MarkdownV2 escapes, which is the subject of rows 6.5 to 6.7; whether such a message ever reaches him twice is not answered by these pairs, and row 6.19 names the instrument that can answer it.
- [ ] 6.5 Write the test the escaping answers: a footer line and a paragraph rendered into a rich payload carry `_`, `*`, `~` and `\` unchanged. `go test ./internal/ui/telegram/ -run TestARichBlockCarriesNoMarkdownV2Escapes -v` fails naming the backslash that stands in the block.
- [ ] 6.6 Take the two escaping calls out of the rich paths so a rich block carries plain text; the red test written for this rule goes green, and the doors that really send MarkdownV2 keep escaping.
- [ ] 6.7 Measure whether any path still hands already-escaped text into a rich block once the two escaping calls are out, and either retire the repair step or keep it with the path that needs it named; the row closes on the reading, not on a guess.
- [ ] 6.8 Check each part of today's reboot and wake-up sentences against the live journal - which promise reached a reader, which never did, which sentence has no sender at all - and report the parts that carry no fact the reader can act on.
- [ ] 6.9 Write the test the reboot notice answers: the notice carries the fact and the reader's own next control, and carries no pointer into the journal and no promise the bridge has not kept. `go test ./internal/ui/telegram/ -run TestTheRebootNoticeCarriesOnlyWhatTheReaderCanActOn -v` fails against the table as it stands.
- [ ] 6.10 Rewrite the reboot and wake-up sentences so each carries the fact plus the reader's control, and leave the unit name and the control text where the journal already states them; the red test written for this rule goes green.
- [ ] 6.11 Count the agent-side self-restart line in the daemon journal over one accepted self-restart act, and name which path wrote each copy it finds.
- [ ] 6.12 Take the unit's own journal path out where the daemon already logs the harness process's error stream, and re-count the same line over a fresh act: one copy, with the record of which process wrote it unchanged; the unit's wiring tests pass.
- [ ] 6.13 Move the reader-facing sentence table to English: every wording-table entry a reader reads, its menu controls and its statusline phrases, with the wording tests moved to the new text.
- [ ] 6.14 Move the 143 Cyrillic lines standing in 17 non-test files to English - comments, log lines and sentences the bridge writes for itself.
- [ ] 6.15 Move the 397 Cyrillic lines standing in 109 test files to English, keeping the fixtures that carry a reader's own words where the test names that direction, and report which fixtures were kept.
- [ ] 6.16 Move the installer's own words to English: 28 Cyrillic lines of install.sh and 6 of tools/agent-environment/agent-env.sh, their usage text and their refusals included.
- [ ] 6.17 Move the Cyrillic example text in openspec/specs/agent-message-streaming/spec.md to English, the only spec file of this project that carries Cyrillic.
- [ ] 6.18 Run the gate over the whole tree and the Cyrillic count over the checkout: build, test suite, the unit's wiring tests, and the count with the kept fixtures named. `go build ./... && go test ./...` answers no FAIL line, and `grep -rP '[\x{0400}-\x{04FF}]' --include='*.go' . | wc -l` answers only the kept reader-word fixtures the migration named.
- [ ] 6.19 Make the journal able to answer the duplication question at all: the send line names the method, the notify flag and the outcome but no word of what went out, so a repeated sentence is invisible in it. Worked before the whole-tree gate row. go test ./internal/telegram/ ./internal/ui/telegram/ -run TestTheJournalNamesWhatASendCarried -v fails against the line as it stands.