# Tasks

## 1. Rich-text menu migration

- [ ] 1.1 Add rich-button helpers to `internal/telegram/client.go` and verify the project compiles (`go build .`).
- [ ] 1.2 Migrate `StartScreenKeyboard` and `projectListKeyboard` delivery in `internal/bot/bot.go` to use `sendRichMessage` with rich-text buttons, and verify menu renders with buttons.

## 2. Verification

- [ ] 2.1 Reinstall the daemon via ./install.sh and verify systemctl --user is-active pibot.service is active.
- [ ] 2.2 Request the start screen and project list via Telegram and verify they render as rich messages with rich-text buttons.

## 3. Menu Enhancements

- [x] 3.1 Apply `style: "primary"` to inline keyboard buttons for consistent visual styling.
- [ ] 3.2 Make button labels context-aware (dynamic project name / session count).
- [x] 3.3 Enhance start menu text with rich formatting (H2 headings, bold commands, lists).
- [x] 3.4 Add empty-state messages for 0 sessions / 0 projects with appropriate action buttons.
- [ ] 3.5 Cache parsed rich blocks per chat/project to speed up repeated menu edits.

## Workflow follow-up

- Archive the change via openspec archive after verification.
