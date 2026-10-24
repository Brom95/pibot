# Proposal

## Why

The Telegram bridge treated the inline directory browser as the source of truth for projects: `/project new` listed directories from a configured filesystem root and registered the picked path, while the underlying pi agent already persists a flat per-directory session store (`~/.pi/agent/sessions/<encoded-cwd>/<session>.jsonl`) that records which directories sessions actually ran in. The bot's in-memory project registry and pi's durable session history answered different questions, and neither covered registered-but-not-run projects or per-chat last-session state.

## What Changes

- Treat the pi session store as the source of truth for the set of project directories surfaced by the Telegram project list.
- Merge that source of truth with the bridge manager's overlay (registered projects, chat -> session bindings) at startup into a single working set.
- Persist a per-chat last-session reference (`chatId -> sessionPath`) captured from the pi RPC `get_state` response (`sessionFile` / `sessionId`), replacing in-memory-only state.
- Stop relying on the `new_session` response payload for session identity (it only returns `{cancelled}`); capture the session reference via `get_state` / `switch_session`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `telegram-bridge`: the requirements for adding and creating projects through Telegram shift from filesystem browsing to source-of-truth-backed project selection, with persisted last-session behavior.

## Impact

- `internal/pi`: manager reads pi session store / RPC state; overlay merge at startup.
- `internal/bot`: project registration and last-session handling.
- `internal/pi/client`: expose `get_state` data (`sessionFile`, `sessionId`) for last-session capture.
