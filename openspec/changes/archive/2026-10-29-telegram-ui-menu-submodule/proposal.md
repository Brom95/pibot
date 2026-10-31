# Proposal

## Why

The Telegram bot's inline keyboard UI is currently scattered across ad-hoc
builder functions (`StartScreenKeyboard`, `projectListKeyboard`,
`sessionListKeyboard`, `detailMenuKeyboard`, `manageMenuKeyboard`) with
inconsistent return types, inconsistent callback data schemes, and no unified
navigation or pagination logic. This makes the UI hard to maintain, prone to
Telegram keyboard overflow (max 5 rows × 10 buttons), and inconsistent in
providing back navigation and pagination controls across screens.

## What Changes

- Introduce a unified `internal/telegram/ui/` submodule with:
  - `keyboard.go`: a consistent `map[string]any{"inline_keyboard": ...}` builder.
  - `navigation.go`: stateless callback routing with a unified scheme
    (`nav:back:<screen>`, `nav:forward:<screen>:<id>`, `nav:page:<screen>:<id>:<n>`).
  - `pagination.go`: a reusable pagination component.
  - `layout.go`: layout/wrap logic respecting Telegram's 5×10 limit.
- Consolidate all keyboard builders into the submodule and unify callback data
  handling in `HandleCallbackQuery`.
- Apply pagination everywhere items exceed the threshold: general lists at 5
  items, session list constrained by the 5-row limit (2 per page when >3
  sessions).
- Ensure every screen (except the root start screen) has a consistent single
  back button to its parent screen.

## Capabilities

### New Capabilities

- `telegram-ui-menu`: unified Telegram inline keyboard UI with consistent
  navigation (forward/back), pagination, and layout wrapping that respects
  Telegram's 5-row × 10-button limit.

### Modified Capabilities

- `telegram-bridge`: the Telegram bridge's project/session navigation, session
  list rendering, and back-navigation behavior are refined to use the unified
  menu submodule.

## Impact

- `internal/telegram/ui/`: new submodule (keyboard.go, navigation.go,
  pagination.go, layout.go).
- `internal/bot/bot.go`: consolidate `StartScreenKeyboard`, `projectListKeyboard`,
  `sessionListKeyboard`, `detailMenuKeyboard`, `manageMenuKeyboard`, and unify
  `HandleCallbackQuery` callback routing.
- `internal/bot/bot_test.go`: update keyboard and navigation tests to the unified
  scheme.
