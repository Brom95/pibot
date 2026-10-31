# Proposal

## Why

The Telegram `/` command menu currently only exposes the bot's manager commands (`/start`, `/status`, `/dir`, etc.) but not the pi harness's registered slash commands (skills like `skill:log-diagnosis`, `skill:openspec-explore`, and extension commands like `/blackhole`). Users cannot invoke these commands directly from the Telegram input menu, and the draft implementation that fetches them via `get_commands` fails to surface them because the normalization of command names for Telegram breaks the round-trip dispatch back to the harness.

## What Changes

- Fetch registered pi slash commands from the `get_commands` RPC (extension commands, prompt templates, and skills prefixed with `skill:`).
- Normalize command names to Telegram-safe identifiers for the `/` menu display and registration via `setMyCommands`.
- Store a normalization→denormalization lookup so `runAgentCommand` maps the Telegram menu command back to the harness-accurate command name before dispatching `/name` to the agent.
- Surface all registered pi slash commands in the session-scoped `/` menu when a session is active.

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

- `telegram-bridge`: The "Provide Telegram bot commands" requirement is extended to include pi harness slash commands (skills and extensions like `blackhole`) surfaced via `get_commands`, with normalization/denormalization for Telegram command names.

## Impact

- `internal/bot/bot.go`: `menuCommands`, `telegramCommandName`, `runAgentCommand`, and the agent command fetch flow.
- `internal/pi/client.go`: `get_commands` RPC handling (no change required, just consumption).
- Telegram `/` menu behavior: now includes pi slash commands during active sessions.
