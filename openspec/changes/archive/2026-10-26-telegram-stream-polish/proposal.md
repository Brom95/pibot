# Proposal

## Why

The bot works end to end, but the surface is plain: status is a wall of text,
there are no inline controls while a run is in flight, and the visual cues that
make a Telegram feel native (emoji, buttons) are absent. These are low-risk
presentation changes that make the bot easier to read and control without
touching the streaming, reliability, or reuse logic.

## What Changes

- **Inline run-control buttons.** While a run is in flight, send (or edit) the
  streamed draft with an inline keyboard offering a stop action, so the user can
  cancel a run with one tap instead of typing `/stop`. The button is removed on
  finalise.
- **Emoji status cues.** Add emoji to status and section labels (running, idle,
  stopped, project) so their state is legible at a glance alongside the compact
  status line.
- **Compact status line.** Replace the verbose status text with a single compact
  one-line status (state + project), keeping the detail the user can already
  request via `/status` rather than duplicating it inline.

## Capabilities

- `telegram-bridge`: the bot adds inline run-control buttons, emoji status cues,
  and a compact status line.
