# Proposal

## Why

The reader's word of 2026-12-04 06:05:42 (journal update id=988564708, chat 123456789) asked for four things at once: delivery of his bot messages to become smoother and faster, the project moved completely to English, the escaping problems in some system messages and their double delivery fixed, and the reboot message stripped of its extra and already outdated information and advice. The delivery half was worked and archived the same day as `2026-12-04-the-run-stream-stays-live-and-each-block-is-sent-once`. This change is the other three halves.

What the explore measured on 2026-12-04, in this checkout:

- **Cyrillic sits across the whole project.** 540 Cyrillic lines in 126 `.go` files (`grep -rP '[\x{0400}-\x{04FF}]' --include='*.go' .` over the whole checkout): 143 lines in 17 non-test files and 397 lines in 109 test files. The non-test files are `internal/agent/live.go`, `internal/agent/pi/{sessions,live,protocol}.go`, `internal/app/restart.go`, `internal/contract/run_ending.go`, `internal/manager/{manager,ports,selfwake,warm_commands}.go`, `internal/ui/telegram/{bot,render_blocks,tool_result_shape,menu_screen,session_keys,layout,wording}.go`. The installer carries 28 Cyrillic lines and `tools/agent-environment/agent-env.sh` 6. Under `openspec/specs/` only `agent-message-streaming/spec.md` holds Cyrillic.
- **The wording table is already mixed, so the language is not one decision already taken.** `internal/ui/telegram/wording.go` carries 84 Cyrillic lines. `DaemonRestarted` (line 433) is English; `RebootIssued` and `RebootAlreadyUnderway` (500-501), the menu controls (510-511), the file and question sentences (517-539), the statusline phrase `передано в ран` (544) and the four self-restart sentences (561-565) are Russian.
- **Escaped text reaches a rich block at two sites.** `internal/ui/telegram/bot.go:5719` puts `ToTelegram(line)` straight into a `paragraph` block, and `internal/ui/telegram/render_blocks.go:334` puts `ToTelegram(line)` into `ReportFooterBlock`. Every other rich path wraps the escaped text in `ProseRichText`, whose last step is `UnescapeRichText` (`internal/ui/telegram/render_prose.go:46`), so those take the escapes back out. The repository already records the upstream fact those two sites ignore: the rich API reads no MarkdownV2 inside a rich block (`render_blocks.go:415`, `rich_inline.go:11`); no reading of the Bot API was taken in this explore, because this session carries no web-reading tool and the fact is already written in the code it ignores.
- **A system message went out twice, live.** In the journal window 2026-12-04 05:40:00-06:12:00 UTC, chat 123456789 carries `bot: send chat 123456789 method=sendRichMessage notify=false outcome=taken` twice at 06:07:41 and twice at 06:09:06. The reader named the same shape on his own messages 42 seconds before his word (`id=988564709`: this is especially visible in the message saying the session will be rebooted).
- **A journal line is written twice by two hands.** `self-restart: armed: the host ends at this run's settle ...` stands twice at 2026-12-02 15:08:48: once bare, and once as `pibot: pi stderr pid=1866871: self-restart: armed: ...` - the unit's own line and the bridge's record of the same error stream.
- **The reboot message carries what the reader cannot act on.** `RebootIssued` promises `всё, что он успел написать, придёт`; `ReportSelfRestartWakeOwed` says the unit name and the control are 'in the journal', and `ReportSelfRestartWakeBlocked` names the control itself. `ReportSelfRestartEnded` (561) stands in the table with no sender found outside the table (`grep -rn 'ReportSelfRestartEnded' internal/`, 2026-12-04) - a row of this change confirms or refutes that before anything is rewritten.

## What Changes

- Every word this project writes - source comments, journal and log lines, tool and installer text, its own specs, and the sentences a reader reads in his chat - is English. **BREAKING** for the reader's chat: the bridge's system sentences, menu controls and statusline phrases he reads today in Russian become English. His own messages stay whatever he writes, and the answer-to-reader translation feature is not touched by this change - retiring it is a separate ask, and the mixed chat that follows is named in `design.md` rather than left to be discovered.
- The words a reader reads stop being scattered: they are composed where the interface adapter already composes them, and no Cyrillic literal is left standing in a path of `bot.go`, `menu_screen.go`, `layout.go`, `render_blocks.go`, `tool_result_shape.go` or `session_keys.go`.
- A delivered rich message carries no MarkdownV2 escaping: the two sites that escape text the rich API reads as plain text stop escaping it, and the escaping stays exactly where a MarkdownV2 message is actually sent.
- A system sentence reaches the chat once. The door that sent the second copy measured on 2026-12-04 is named from the journal first, then stopped.
- An agent-side fact reaches the daemon journal once, not once from the unit and once again from the bridge's record of the same error stream.
- The reboot and wake-up sentences say the fact and the reader's own next step, and carry nothing he cannot act on.

## Capabilities

### New Capabilities

None. Every behaviour above is already owned by a capability this project has.

### Modified Capabilities

- `telegram-bridge`: the language of the sentences a reader reads in his chat becomes a stated requirement (today `Dialog wording and keys belong to the interface` says who composes them, not in which language they are); a rich block carries plain text and `Escape Telegram MarkdownV2 special characters` is bounded to the messages actually sent as MarkdownV2; a restart sentence a reader reads carries only what he can act on.
- `diagnostic-journal`: one agent-side fact reaches the daemon journal once (`An agent-side journal line is written where a reader of the stream exists`).

## Impact

- `internal/ui/telegram/wording.go` and the wording tests over it; 109 test files carry 397 Cyrillic lines, 143 Cyrillic lines stand in 17 non-test files (`internal/agent/**`, `internal/app/restart.go`, `internal/contract/run_ending.go`, `internal/manager/{manager,ports,selfwake,warm_commands}.go`, `internal/ui/telegram/{bot,render_blocks,tool_result_shape,menu_screen,session_keys,layout,wording}.go`).
- `install.sh` (28 Cyrillic lines) and `tools/agent-environment/agent-env.sh` (6) - their usage text and refusal messages are read by a person at a terminal.
- `openspec/specs/agent-message-streaming/spec.md` (the only spec file holding Cyrillic), and the deltas this change writes into `telegram-bridge` and `diagnostic-journal`.
- The live journal of `pibot.service`: its line language changes for anyone grepping it in Russian, and the duplicated `self-restart` line stops being duplicated.
- Nothing else: no transport API change, no cadence or window figure, no change to the drain constants or to the systemd unit.