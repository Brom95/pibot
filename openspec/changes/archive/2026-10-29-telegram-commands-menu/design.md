# Design

## Context

The `telegram-bridge` capability surfaces bot commands via `menuCommands` and `setMyCommands`. Currently, agent commands fetched from the `get_commands` RPC are normalized via `telegramCommandName` for registration, but `runAgentCommand` dispatches the normalized name back to the harness, breaking round-trip for commands like `skill:log-diagnosis` and `/blackhole`.

## Goals / Non-Goals

**Goals:**
- Fetch and register pi slash commands in the Telegram `/` menu during active sessions.
- Normalize command names for Telegram registration and denormalize on dispatch.

**Non-Goals:**
- Exposing pi commands in the non-session (home) menu.
- Creating new pi slash commands; only surfacing existing registered ones.

## Decisions

**Decision: Store a normalization→denormalization lookup**
- **Why**: Telegram commands must be `[a-z0-9_]` (max 32 chars), but pi commands contain `:`, `-`, and spaces (e.g. `skill:log-diagnosis`). The round-trip requires mapping the Telegram-safe name back to the harness name.
- **Alternatives considered**: (a) Send the raw name to `setMyCommands` — rejected because Telegram rejects invalid characters. (b) Normalize and re-normalize on dispatch — rejected because normalization is lossy (`skill:log-diagnosis` → `skill_log_diagnosis` cannot be reversed deterministically).
- **Implementation**: Maintain a map keyed by the normalized Telegram command name, storing the original harness name. When `runAgentCommand` receives a callback, it looks up the original name and dispatches `/<original>`.

**Decision: Fetch from `get_commands` RPC**
- **Why**: pi's `get_commands` already returns extension commands (invocationName), prompt templates, and skills (`skill:<name>`). Reusing this avoids a new RPC.
- **Implementation**: Consume the existing `agentCommands()` flow; the RPC returns the full set.

## Risks / Trade-offs

- [Risk] Telegram command names exceed 32 characters after normalization. → [Mitigation] Truncate in `telegramCommandName` and skip duplicates; fallback to source name when normalization is empty.
- [Risk] `get_commands` returns an empty list for some users. → [Mitigation] The menu gracefully falls back to base commands; no crash.

## Migration Plan

No database or config migration. Redeploy the daemon (`install.sh`) after code changes. Verify `setMyCommands` includes normalized pi commands and that tapping a command dispatches the denormalized name.

## Open Questions

- Should prompt templates be included in the `/` menu alongside skills and extension commands? (Assumption: include all `get_commands` entries; refine if needed.)
