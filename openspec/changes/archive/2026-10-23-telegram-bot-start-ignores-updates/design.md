# Design

## Context

The Telegram bridge bot process was running normally, held an open long-poll connection, used a valid bot token, and did not crash. However, it never processed incoming Telegram updates, so commands such as `/start` had no effect.

## Goals / Non-Goals

**Goals:**

- Make the bot receive and process Telegram updates returned by `getUpdates`.
- Localize user-facing bot messages to English.
- Add an install-time smoke-check for the bot.

**Non-Goals:**

- Redesign the session routing architecture.
- Add new bot commands beyond the existing set.

## Decisions

### Decision 1: Parse the `getUpdates` response envelope explicitly

The Telegram Bot API returns `{"ok": true, "result": [ ...updates ] }`, so `result` is an array. The fix unmarshals the full response envelope in `Client.GetUpdates` and maps the array of updates into the internal update slice, instead of asserting the inner value to a map.

Alternative considered: keep the generic `Call` unwrapping and add branching for array vs map. Rejected because it leaves fragile shape assumptions at the call site.

### Decision 2: Localize user-facing bot strings

Move bot reply texts (help text and related command replies) to English source strings, keeping formatting helpers intact.

### Decision 3: Smoke-check at install time

After starting the service, perform a `getMe` (or equivalent) verification and, if feasible, a lightweight command round-trip check.

## Risks / Trade-offs

- [Risk] Pending Telegram updates may be re-processed after restart. → Mitigation: rely on monotonic offset handling / `drop_pending_updates` policy.
- [Risk] Localization changes user-visible strings that existing tests may assert in Russian. → Mitigation: update tests accordingly.

## Migration Plan

- Deploy fixed binary and restart the systemd service.
- Verify `/start` reply in the running bot.

## Open Questions

- Whether localization should cover all bot strings at once or only the help text.
- Whether the install smoke-check should be fully automated or manual.
