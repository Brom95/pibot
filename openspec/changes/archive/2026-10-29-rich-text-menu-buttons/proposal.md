# Proposal

## Why

Menus currently use legacy `InlineKeyboardMarkup`, which is inconsistent with the rich-message system now used for streaming messages (thinking, tools, answer). Telegram API 10.1+ supports `RichMessageButton`/`RichTextButton`/`RichBlockButtons`, allowing menus to use rich-text buttons with styling consistent with the rest of the bot.

## What Changes

- Migrate menu delivery from `EditMessageTextWithMarkup` (InlineKeyboardMarkup) to `sendRichMessage`/`editMessage` with rich-text buttons.
- Render menu text as rich blocks and attach buttons via the rich-button API.

## Capabilities

### New Capabilities
- `rich-menu-buttons`: capability for rendering menus with Telegram rich-text buttons.

### Modified Capabilities
- `telegram-ui-menu`: menu UI now uses rich-text buttons instead of legacy inline keyboards.

## Impact

- Affected code: `internal/bot/bot.go` (menu edits, StartScreenKeyboard, projectListKeyboard), `internal/telegram/client.go` (rich button helpers), `internal/format/` (rich menu text).
- No new dependencies; uses existing Telegram rich-button classes.
