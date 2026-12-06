# Design

## Decision 1. The whole project's words go English, the reader's own words and the translator stay as they are

The reader's ask says «перевести проект полностью на английский язык», and his word of the same day «Продолжай» carries that ask on after the reading was shown to him with its numbers. So the bridge's own sentences - system messages, menu controls, statusline phrases, restart notices - move to English with the source comments, the journal lines, the installer text and the specs. `DaemonRestarted` (`wording.go:433`) already reads English, which shows the table is not holding one language today.

Two things this decision does not reach, and the record says so rather than letting them be discovered: (a) the reader writes in Russian and the answer-to-reader translation (`agent-questions`/`telegram-bridge` translator doors, the change `the-readers-side-of-the-bridge-speaks-his-language` archived 2026-11-25) is left standing - retiring it is a separate ask with its own measurements, and the consequence is named: his chat will read English system sentences alongside translated answers until he says otherwise; (b) the agent's answers to him in this session stay natural Russian, which is the machine's standing rule of 2026-12-04 and not a project string.

Rejected: keep the reader-facing table Russian while the rest moves. It halves the migration and leaves the mixed chat he complained about in the half he did not ask about, and it keeps a second language inside the interface adapter for no measured reason.

## Decision 2. Cyrillic ends up nowhere in the tree except inside a reader's own words quoted by a test

The migration is a count, not a style: the reading `grep -rP '[\x{0400}-\x{04FF}]'` over the checkout has to answer zero lines, with one named exception - fixtures that carry a reader's own message (the translator's reader-to-agent direction, the reply-to-the-reader tests, the questions the reader was asked in his language). Those fixtures are the reader's words, not the project's, and a fixture that stops holding them stops testing the direction it names.

Rejected: migrate only the non-test files (143 lines in 17 files) and leave the 397 Cyrillic lines in 109 test files. Tests are where a future reader of this project learns what the bridge says; a half-migrated tree reads as a migration that stopped.

## Decision 3. Escaping belongs to the door that sends MarkdownV2, not to the text

`ToTelegram` converts markdown-ish text for Telegram's MarkdownV2 (`markdown_entities.go:23`) and is right where a MarkdownV2 message is sent - `bot.go:2158`, `bot.go:5782`, `bot.go:5799`, `menu_screen.go:64`. The two rich paths that call it - `bot.go:5719` and `render_blocks.go:334` - put the escaped string into a rich block, where the API reads plain text and the reader sees the backslashes. Those two calls come out.

The unescape step that today repairs escaped text inside rich prose (`render_prose.go:46 UnescapeRichText`) stays as a guard for text that arrives already escaped from another path, and a row proves whether any such path is left after the two calls are gone; if none is, the guard is retired in the same change rather than kept as insurance.

Rejected: escape at the transport boundary for every message kind, and unescape for rich ones. That is the shape that produced the bug: two doors were made to repair what a third door added.

## Decision 4. The double copy is stopped at the door that sent it, after the journal names it

The pair measured on 2026-12-04 (two `sendRichMessage ... outcome=taken` lines in chat 123456789 at 06:07:41 and two at 06:09:06) is first traced from the journal to the door that made each call, with the surrounding `draft closed` and `emit run_block` lines as the witnesses. Only then is the second copy stopped, by the door's own rule - the account of what a run already delivered, which the change archived the same day (`InterimDelivery`, `BatchRun.Owed`) now makes that possible.

Rejected: a de-duplicating filter over outgoing text. Identical text twice is legitimate for two different blocks of a run, and a filter over text would hide the door instead of naming it.

## Decision 5. What a reader reads in his chat is a stated language, not an accident of where a string was written

The interface adapter already owns the wording (`Dialog wording and keys belong to the interface`, `telegram-bridge`), so the requirement gains the language and a place: a sentence a reader reads stands in the wording table, and a path of the bridge does not carry its own copy of one.

## Decision 6. A reboot sentence carries the fact and the reader's next control

Each part of today's reboot and wake-up sentences is checked against the live journal before it is kept or cut: `RebootIssued` promises that everything the run had written will arrive, `ReportSelfRestartWakeOwed` sends the reader to the journal for a unit name and a control, `ReportSelfRestartWakeBlocked` carries the control text itself. A fact the reader cannot act on from the message leaves the message. Row 6.10 settled which half of the pair travels: the control the reader can pull reaches the chat as the value the centre hands the report (`internal/manager/selfwake.go emitSelfWakeOwedReport`), because the journal line beside the owed report already names it literally and a pointer into the journal is not something he can pull from the message he is reading. The unit name stays where the journal states it (`PIBOT_SYSTEMD_UNIT`, `PIBOT_RESTART_CONTROL` in the unit this installer writes).

Rejected: keep the advice because it was true when it was written. The reader's word of 2026-12-04 is that parts of it are no longer relevant, and this change measures each part instead of trusting the sentence.

## Decision 7. One agent-side fact reaches the daemon journal by one path

Row 6.11 measured the doubling over an accepted self-restart act (2026-12-04, journal of pibot.service) and it is not two writers: both copies are written by the bridge. One is the line as it arrives on the harness process's error stream - the extension writes with deps.log = console.error, the child's stderr is wired to the sink, and the sink logs every line with the prefix that names the process (internal/agent/pi/client.go:242, label at :210-212). The other is a continuation line of the record the bridge prints when that process ends: the same log.Printf re-prints the kept tail of the stream (client.go:355, stderrTailBytes at :181), journald splits the write at its newlines, and every line of the tail after the first arrives without the prefix and without the stamp - which is what read as a second copy of one sentence. The extra path is that re-print of lines the sink already logged, and it goes. The record itself - that the harness process ended, named by its pid - stays, and so does the prefix, which is what tells a reader of the journal which process the line came from.

Rejected: a direct journal write by the harness process as the extra path. That was the reading the explore carried, and the measurement refutes it: only the daemon process holds the unit's stdout stream (a scan of every /proc/*/fd for that socket answers one holder), the harness process's standard descriptors are pipes, and no path in the Go tree writes to the stream outside the log package.

Rejected: strip the bridge's pi stderr prefix instead. The prefix is what tells a reader of the journal which process the line came from, and the archived change kept that reading on purpose.

## Decision 8. The installer's own text moves with the project

`install.sh` words its refusals at a person standing at a terminal (`Перезапуск моста - слово читателя ...`, 28 Cyrillic lines), and `tools/agent-environment/agent-env.sh` carries 6 more. They move in the same change, because a refusal a reader cannot read is a refusal he cannot act on.

## What this change rules out

- No cadence, window, drain-window or unit-constant change: the figures the reader named on 2026-12-04 (15-second windows, no new cadence knob) are not touched, and the installer's drain constants stay as they are.
- No retirement of the translator feature, no change to how a reader's own text reaches the agent.
- No change to the transport API surface: the rich send and the MarkdownV2 send keep their shapes.