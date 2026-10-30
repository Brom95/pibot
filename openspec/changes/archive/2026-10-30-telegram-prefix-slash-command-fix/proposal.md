# Proposal

## Why

The pibot prepends `[telegram] ` to all messages sent to the pi agent, but the pi agent's prompt-template and slash-command detection requires the message to start with `/`. As a result, OpenSpec slash commands like `/opsx-explore "add project"` sent via Telegram are received as `[telegram] /opsx-explore "add project"`, fail the `startsWith("/")` check, and are treated as regular prompts instead of entering explore mode or executing the OpenSpec workflow.

## What Changes

- In `internal/pi/manager.go`'s `SendPrompt`, only prepend the `[telegram] ` prefix for non-command text (messages not starting with `/`).
- Messages starting with `/` (slash commands) are sent to the pi agent without the `[telegram]` prefix so the pi agent correctly recognizes and expands them as prompt templates / slash commands.

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

- `telegram-bridge`: Telegram messages that are slash commands (starting with `/`) must be forwarded to the pi agent without the `[telegram]` source prefix so the pi agent's slash-command detection works. Non-command Telegram messages continue to carry the `[telegram]` prefix for session labeling and source tracking.

## Impact

- `internal/pi/manager.go`: `SendPrompt` message construction.
- Telegram users: OpenSpec slash commands (`/opsx-explore`, `/opsx-propose`, `/opsx-apply`, `/opsx-archive`, `/opsx-sync`, `/opsx-update`) now work correctly via Telegram.
