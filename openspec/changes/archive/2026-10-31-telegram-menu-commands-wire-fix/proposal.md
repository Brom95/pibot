# Proposal

## Why

Every `setMyCommands` call the bot makes is rejected by Telegram today — `400 Bad Request: can't parse BotCommand: Can't find field "command"` (46 rejections on 2026-10-31 alone, none accepted). The command list the user sees in the `/` menu is therefore whatever an older build registered (live `getMyCommands` still returns the 44 commands from before today), and no contextual or agent command has reached the menu since. The cause is a wire-shape regression in commit `595eabf`: the payload key for a command was changed from `command` to `name`, which is not a field of Telegram's `BotCommand` object.

## What Changes

- Send each menu command as a `BotCommand` object with the fields Telegram defines — `command` and `description` — so the registration is accepted again (fix the payload key).
- Make the wire contract explicit and testable: the client test asserts the objects inside the `commands` array (field names and values), not just that a `commands` key exists. The current assertion `len(commands) != 2` measures the caller's own slice and can never fail, which is why the regression shipped green.
- Normalize command names to Telegram's real limits: 1–32 characters, lowercase letters/digits/underscore, no leading or trailing separator, and a collision left by truncation is resolved instead of silently sending two identical commands.
- Fit descriptions to Telegram's limit by characters, not bytes, so a non-Latin or emoji description is not cut in the middle of a multi-byte sequence.
- Stop swallowing a rejected registration: the contextual-menu cache currently records the command set as applied *before* the API call, so a rejected set is never retried for that state. A registration is recorded only when Telegram accepts it.
- No user-visible command renames: the names already in the live menu (`/start`, `/skill_openspec_apply_change`, `/opsx_propose`, …) stay byte-identical.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: the command-menu registration requirements state the wire contract with Telegram (`BotCommand` fields and limits), that a rejected registration is not treated as applied, and that a command name/description the bot derives is shaped to fit those limits.

## Impact

- `internal/telegram/client.go` — `SetMyCommands` payload.
- `internal/telegram/client_test.go` — `TestSetMyCommandsDelivery` asserts the wire shape instead of the caller's slice length.
- `internal/bot/bot.go` — `telegramCommandName` (name limits and collision handling), `menuCommands` (description limit by characters), `applyMenuCommands` (cache updated only on success).
- Live Telegram state: the bot's command menu becomes updatable again; the menu list changes only when a name normalization actually changes a derived name.
- No change to inbound command routing (`agentCommandLookup` keeps mapping the presented name back to the agent's own command name).
- Reference for the contract: Bot API `BotCommand` (`command`: 1–32 characters, lowercase English letters, digits and underscores; `description`: 1–256 characters) and `setMyCommands`.
