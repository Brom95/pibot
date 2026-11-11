# Proposal

## Why

When a Telegram user message produces no reply, the delivery chain
(Telegram update → bot dispatch → manager prompt → agent run → finalise →
Telegram send) has no end-to-end correlation. Logs carry update ids and
`startLocked` markers, but nothing ties a Telegram update to the prompt that was
queued, handed to the agent, finalised and delivered back. Diagnosing where a
message stalls is therefore guesswork.

## What Changes

- Attach a stable correlation identifier to each prompt delivered from
  Telegram to the agent and carry it through queueing, agent handoff, run
  finalisation and final answer delivery.
- Emit stage-level delivery events under that correlation identifier.
- No change to the externally visible delivery behaviour itself; this adds the
  traceability contract that makes stalls diagnosable.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `telegram-bridge`: adds an end-to-end prompt delivery tracing requirement
  that lets a delivered prompt be followed from receipt to final delivery.

## Impact

- `internal/bot/bot.go`: derive correlation id from the Telegram update, log
  dispatch and final delivery events under it.
- `internal/pi/manager.go`: thread the correlation id through
  `SendPrompt`, queue parking and handoff, and log run finalisation.
- `internal/pi/manager.go` session/output bus: carry the correlation id on run
  events so final delivery can be linked back to the originating prompt.
- `openspec/specs/telegram-bridge/spec.md`: delta adding the new requirement.
