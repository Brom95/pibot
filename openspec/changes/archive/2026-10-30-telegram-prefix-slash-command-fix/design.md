# Design

## Context

The pibot forwards Telegram messages to the pi agent via `internal/pi/manager.go`'s `SendPrompt`/`SendPrompt`. The pi agent's prompt-template and slash-command detection (in `prompt-templates.js`, `expandPromptTemplate`) requires the incoming message to start with `/`. Currently, `SendPrompt` unconditionally prepends `[telegram] ` (the `TelegramPrefix` constant), so slash commands arrive as `[telegram] /opsx-explore ...` and are treated as regular prompts.

## Goals / Non-Goals

**Goals:**
- Telegram slash commands (messages starting with `/`) are forwarded to the pi agent without the `[telegram]` prefix so the pi agent recognizes and expands them.
- Non-command Telegram messages continue to carry the `[telegram]` prefix for session labeling and source tracking.

**Non-Goals:**
- Changing the pi agent's slash-command detection logic.
- Removing the `[telegram]` prefix entirely (it is still needed for non-command messages).

## Decisions

- **Conditional prefixing in `SendPrompt`**: In `SendPrompt`, construct the agent-facing message starting with the raw `text` when `text` begins with `/`, and with `[telegram] ` + `text` otherwise. This is minimal and localized to `manager.go`'s `SendPrompt`, preserving existing behavior for non-command messages.

**Alternatives considered:**
- Stripping `[telegram]` in the pi agent before template expansion: rejected because the pi agent is an external binary and the prefix is pibot-specific.
- Removing the prefix entirely: rejected because non-command messages rely on the prefix for session labeling (`firstUserMessageText`/`parseSessionMeta`).

## Risks / Trade-offs

- [Risk] A Telegram message that starts with `/` but is not a valid slash command could be misinterpreted by the pi agent as a slash command.
  [Mitigation] The pi agent's template expansion gracefully ignores unrecognized templates and treats them as regular prompts; valid OpenSpec commands are the only `/`-prefixed messages expected from Telegram users.

## Migration Plan

- Deploy the rebuilt `pibot` daemon (`./install.sh`). No spec or schema changes; existing sessions and labeling behavior are preserved for non-command messages.
