# Design

## Context

See proposal.md - Why. The bridge currently keeps project state in an in-memory registry (`projects[chatID]`) and manager-level `lastDir[chatID]`, while pi persists sessions under `~/.pi/agent/sessions/<encoded-cwd>/<session>.jsonl`. The pi RPC exposes `new_session` (response only `{cancelled}`) and `get_state` (response includes `sessionFile`, `sessionId`).

## Goals / Non-Goals

**Goals:**

- Single source of truth for project directories that have sessions.
- Manager overlay merged with source of truth at startup.
- Persisted per-chat last-session reference.

**Non-Goals:**

- Changing Telegram rich message formatting or delivery behavior.
- Introducing new external storage beyond the existing state file.

## Decisions

### Decision 1: pi session store is the source of truth

- Rationale: the store is durable, flat per-directory, and self-describing (session files carry `id` and `cwd`).
- Alternatives considered: bot registry alone; filesystem browse rooted at a configured directory.
- Chosen: pi session store.

### Decision 2: Manager holds overlay merged at startup

- The manager reads the pi session store, merges with its overlay (registered projects, chat -> session bindings), and operates on the merged working set.

### Decision 3: Last-session reference via pi RPC `get_state`

- `new_session` returns only `{cancelled}`, so the session reference must be captured via `get_state` (`sessionFile` / `sessionId`) and persisted as `chatId -> sessionPath`.

## Risks / Trade-offs

- [Risk] pi session store layout changes -> Mitigation: prefer `sessionFile` from `get_state` over derived paths.
- [Risk] manager overlay lost on restart -> Mitigation: persist overlay in state file.
- [Risk] merge conflicts -> Mitigation: deterministic precedence.

## Migration Plan

1. Manager reads pi session store at init.
2. Merge with overlay.
3. Capture last-session refs via `get_state`; persist.
4. Telegram flows operate on merged set.

## Open Questions

- Conflict precedence when overlay and source of truth disagree.
