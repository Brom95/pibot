# Design

## Context

See proposal.md - Why. The Telegram bridge client sends Bot API method payloads as raw JSON maps, and the callback answer request was built with an incorrect payload key.

## Goals / Non-Goals

**Goals:**

- Correct the callback answer payload so Telegram accepts the answer.

**Non-Goals:**

- Redesign callback routing, session state, or the inline keyboard layout.

## Decisions

### Decision 1: Use the `callback_query_id` payload key

The `answerCallbackQuery` request SHALL use the `callback_query_id` key with the identifier taken from the received `CallbackQuery`.

- Rationale: the Telegram Bot API requires the `callback_query_id` parameter; the bridge client previously hardcoded a different key, causing every answer to be rejected.
- Alternatives considered: switching to the typed Bot API client method; retrying on failure. Both deferred - the raw payload map is used consistently across the bridge.

## Risks / Trade-offs

- [Risk] Telegram may still reject the answer if the identifier does not match a live callback query. -> Mitigation: validate the identifier at receipt and surface answer errors.

## Migration Plan

No data migration required. The change is a server-side payload correction; the `pibot` systemd service must be restarted after deployment.

## Open Questions

None blocking.
