# Proposal

## Why

The Telegram bot's project/session selection flow lacked a coherent session lifecycle: detaching meant closing the session, busy handling was absent, and cleanup after completion was undefined. Without managed lifecycle behavior, users could not reliably attach, detach, or create agent sessions through Telegram.

## What Changes

- Add managed session lifecycle handling to the Telegram bridge for project/session selection.
- Detach keeps the manager alive and waits for the agent to settle instead of closing.
- Cleanup after agent completion uses a configurable idle timeout.

## Capabilities

### New Capabilities

### Modified Capabilities

- `telegram-bridge`: session create/attach/detach behavior refined with managed lifecycle semantics.

## Impact

- `internal/bot`: session routing, detach handling, cleanup, busy marking.
- `internal/pi`: lifecycle events (agent_settled).
