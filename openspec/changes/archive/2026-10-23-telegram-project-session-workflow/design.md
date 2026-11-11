# Design

## Context

The Telegram bot manages agent sessions through a Manager that spawns `pi --mode rpc` processes. Sessions are keyed per working directory, and routing maps Telegram chats to attached sessions.

The Telegram-driven project/session selection flow needed a coherent lifecycle: what happens on attach, detach, create, busy handling, and cleanup.

## Goals / Non-Goals

**Goals:**

- Coherent session lifecycle for Telegram-driven project/session selection (project → session → attach/detach/create).
- Detach keeps the manager alive and waits for the agent to settle.
- Busy handling and cleanup after agent completion.

**Non-Goals:**

- Persistence of the project catalog beyond existing behavior.
- Rename/delete session UX specifics beyond existing behavior.

## Decisions

- Routing: `routing[chat] = session | null`.
- Attach: no session → spawn; idle → reuse; busy → let run, wait for `agent_settled`.
- Detach: routing → null; manager keeps instance; waits for `agent_settled`.
- Done: `agent_settled` → idle → TTL (10 min, configurable) → kill if not needed.
- Mark: bot-side emoji; real session name untouched.

## Risks / Trade-offs

- Idle instance reuse adds complexity; cleanup timing must avoid killing active work.
