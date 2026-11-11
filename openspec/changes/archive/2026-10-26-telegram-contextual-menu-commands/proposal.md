# Proposal

## Why

The button to the left of the message input in Telegram is the `MenuButton`: it
opens a list of the bot's registered commands. The bot currently never registers
commands programmatically (`setMyCommands`) and never sets a custom menu button,
so the list there is either Telegram's default or whatever was configured earlier
through BotFather. It does not match what the bot actually supports, and it does
not change with what the user is doing. The bot's real navigation lives in inline
keyboards inside messages, but the menu list is the first thing a new user sees
and should show a correct, working set of commands.

## What Changes

- Register the bot's commands on startup through Telegram's `setMyCommands`.
- Make the registered list contextual: a "home" set when the user has no active
  session, and a "session" set when the user currently has a bound session.
- Re-register the appropriate set when the user's session state changes (a
  session is started, stopped, detached, or re-attached), so the menu stays
  contextual without a restart.

## Capabilities

### Modified Capabilities

- `telegram-bridge`: add contextual command registration via `setMyCommands`,
  with a home set (no session) and a session set (in a session), re-applied on
  session state changes.

## Impact

- `internal/telegram/client.go`: a `SetMyCommands(ctx, commands)` wrapper around
  the Telegram `setMyCommands` API.
- `internal/bot/bot.go`: two command sets, a helper that picks the set from the
  user's session state, and calls at startup and after session lifecycle
  transitions.
- `openspec/specs/telegram-bridge/spec.md`: new requirements for contextual
  command registration (delta in this change).
