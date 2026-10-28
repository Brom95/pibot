# Design

## Context

The delivery chain is: Telegram update (polling) → bot handler → manager
`SendPrompt` → queue (agent busy) or agent handoff → agent run → output bus →
finalise (`run_end`) → Telegram draft/final delivery.

Diagnostics today rely on loose log lines (`pibot: incoming telegram update`,
`pibot: startLocked`, `pibot: agent_end`) with no correlation between the
Telegram update that triggered a prompt and the run/delivery that followed. When
a user message yields no reply, it is unclear whether it was never dispatched,
parked, dropped, finalised without an answer, or failed at delivery.

## Goals / Non-Goals

**Goals:**

- Give every Telegram-delivered prompt a stable correlation identifier.
- Emit delivery stage events keyed by that identifier.
- Keep the change observability-only: delivery behaviour stays as is.

**Non-Goals:**

- Changing delivery semantics (queueing, finalisation, retries).
- Structured log aggregation or external tracing backends.
- Per-run tracing for internal agent events that already carry draft ids.

## Decisions

### D1: Correlation identifier source is the Telegram update id

The Telegram `update_id` is already unique per update, already available at the
bot boundary and already logged, and is stable across the whole chain once the
prompt reaches the manager. Reusing it avoids a new identifier minting step and
keeps the trace joinable with raw update logs.

### D2: Thread the correlation id through context, not through prompts

The manager receives prompts via `SendPrompt(ctx, chatID, dir, text, ...)`. The
correlation id is placed into the context value, so it flows naturally to the
session/run layer without changing the prompt payload shape. Queued prompts keep
the id they were parked with until delivery.

### D3: Stage events are log lines keyed by correlation id

Each stage (dispatch, park, handoff, finalise, delivery) emits a single
`pibot: trace …` log line carrying the correlation id, chat id and stage. No new
subsystem is introduced; the existing structured log pipeline is reused.

## Risks / Trade-offs

- [Risk] Context value plumbing must not break existing callers. → Mitigation:
  additive `context.Context` value, no signature changes to public behaviour.
- [Risk] Queued prompts re-delivered later must retain their original correlation
  id. → Mitigation: capture the id at park time, not at drain time.

## Migration Plan

Additive logging only; no data or behaviour migration. Deploy by rebuilding and
reinstalling the daemon (`./install.sh`).

## Open Questions

None blocking: the correlation source (Telegram update id) and the stage set
(dispatch, park, handoff, finalise, delivery) are decided above.
