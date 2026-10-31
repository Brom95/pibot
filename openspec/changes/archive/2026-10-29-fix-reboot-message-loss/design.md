# Design

## Context

The bot polls `getUpdates` with `offset=0` on boot (see `internal/bot/bot.go` `Run`).
When systemd restarts the bot, Telegram's server has already considered the previous
polling session's updates as "delivered", so `offset=0` returns `result:[]` and the
first user message after reboot is lost. See proposal.md for motivation.

## Goals / Non-Goals

**Goals:**
- Persist the last processed Telegram `update_id` (poll offset).
- Resume polling from the persisted offset after a restart.

**Non-Goals:**
- Switch from polling to webhooks.
- Change the polling loop mechanics or timeout behavior.
- Per-chat offset tracking (single-user bot; global offset suffices).

## Decisions

- **Where to persist the offset**: store it as a lightweight field in the `Manager`
  (and restore it on `pm.Init`), matching the overlay-state pattern already used for
  chat bindings. This keeps offset logic near the manager that owns the session state
  and avoids adding a separate global mutex in `Bot`.
- **When to update**: after each update is successfully handed to `handleUpdate`, update
  and persist the offset to `update_id + 1`.
- **Failure handling**: if offset persistence fails, log the error and continue polling
  with the in-memory offset; on boot, fall back to `offset=0` if no persisted offset
  exists.

## Risks / Trade-offs

- [Persisting offset is best-effort] → if persistence fails, the bot may lose the exact
  resume point; mitigated by keeping the in-memory offset authoritative and persisting
  best-effort.
- [Offset could advance past a message that arrives during shutdown] → the shutdown gap is
  ~500ms; messages arriving in that window are not delivered by Telegram to either session,
  so no loss beyond the normal downtime window.

## Migration Plan

No external migration: the offset field is optional and defaults to `0` when absent, so
existing state files continue to work.
