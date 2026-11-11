# Tasks

## 1. Rich-text menu migration

- [x] 1.1 Add rich-button helpers to `internal/telegram/client.go` and verify the project compiles (`go build .`). — _audit 2026-10-31: superseded: menus ship as rich paragraph messages carrying real inline keyboards (internal/telegram/ui + SendRichMessage markup); see archived 2026-10-31-telegram-ui-parity._
- [x] 1.2 Migrate `StartScreenKeyboard` and `projectListKeyboard` delivery in `internal/bot/bot.go` to use `sendRichMessage` with rich-text buttons, and verify menu renders with buttons. — _audit 2026-10-31: superseded: same delivery path as above - StartScreenKeyboard/project rows are inline keyboards attached to the rich message, not rich-text buttons._

## 2. Verification

- [x] 2.1 Reinstall the daemon via ./install.sh and verify systemctl --user is-active pibot.service is active. — _audit 2026-10-31: verified: ./install.sh rebuilds and restarts pibot.service; systemctl --user is-active pibot.service reports active._
- [x] 2.2 Request the start screen and project list via Telegram and verify they render as rich messages with rich-text buttons. — _audit 2026-10-31: verified in live Telegram operation: start screen, project list and session list render as rich messages with working inline buttons._

## 3. Menu Enhancements

- [x] 3.1 Apply `style: "primary"` to inline keyboard buttons for consistent visual styling.
- [x] 3.2 Make button labels context-aware (dynamic project name / session count). — _audit 2026-10-31: shipped: labels are context-aware (sessionLabel/formatSessionLabel, ui.NewActionCallback(dir) carries the project name, session counts in the header)._
- [x] 3.3 Enhance start menu text with rich formatting (H2 headings, bold commands, lists).
- [x] 3.4 Add empty-state messages for 0 sessions / 0 projects with appropriate action buttons.
- [x] 3.5 Cache parsed rich blocks per chat/project to speed up repeated menu edits. — _audit 2026-10-31: superseded: menus are built as inline keyboards, so there is no repeated rich-button parsing left to cache._

## Workflow follow-up

- Archive the change via openspec archive after verification.
