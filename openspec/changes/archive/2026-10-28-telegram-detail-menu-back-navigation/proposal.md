# Proposal

## Why

Telegram users could open the detail-levels settings menu from the start screen,
but the settings menu offered no working way back to the main menu: its back
button re-rendered the settings menu itself, so users got stuck inside the
settings flow and could not return to the main menu afterwards.

## What Changes

- Point the top-level detail-levels settings menu back button at the main menu
  navigation action so it returns to the start screen instead of re-rendering
  the settings menu.

## Capabilities

### New Capabilities

### Modified Capabilities

- `chat-detail-settings`: add the requirement that the detail-levels settings
  menu SHALL provide a way to return to the main menu.

## Impact

- `internal/bot/bot.go`: `detailMenuKeyboard` back button callback data.
- `internal/bot/bot_test.go`: keyboard and navigation expectations.
