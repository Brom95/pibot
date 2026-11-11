# Proposal

## Why

The `telegram-bridge` capability is designed to relay agent responses and user prompts between a Telegram chat and the pi agent, but the formalized requirements captured only the outbound relay and the MarkdownV2 formatting behavior. The inbound direction (Telegram -> agent) and the bot commands used to drive session and project management are implemented and discussed, yet they were never codified as requirements, so the spec is not yet complete.

## What Changes

- Add requirements for relaying Telegram user prompts to the agent session.
- Add requirements for the Telegram bot commands used for session and project management.

## Capabilities

### New Capabilities

- None.

### Modified Capabilities

- `telegram-bridge`: add requirements for inbound prompt relay and Telegram bot commands.

## Impact

- Specs: `openspec/specs/telegram-bridge/spec.md` gains inbound relay and bot command requirements.
- Code: no behavior change expected; `internal/bot` already implements inbound prompt handling and bot commands.
