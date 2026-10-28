# Design

## Context

Status is shown as a plain text message by `/status` (`"Status: running"` /
`"Status: idle"`) and `/stop` replies with `"Stopping agent..."`. Run control is
by command only (`/stop`); there are no inline buttons while a run is in flight.
`internal/bot/bot.go` builds inline keyboards for the start screen, project
list, and detail levels, so the plumbing for inline buttons already exists.

## Inline run-control buttons

While a run is in flight, the bot edits the streamed draft (or sends the first
draft) with an inline keyboard offering a single stop action. The stop action
fires the existing `Abort` path (the same handler `/stop` uses), so behaviour is
unchanged — only the delivery gains a button. On finalise, the keyboard is
removed (`removeInlineKeyboard`).

The button is private-chat only, matching the Draft API constraint. For the
plain-message path (non-private chats), the run is delivered without the button
and `/stop` remains the control.

## Emoji status cues

Status and section labels gain emoji so their state is legible at a glance:
running `⏳`, idle `✅`, stopped `🛑`, project `📁`. The emoji decorate the
existing labels; no new label is introduced.

## Compact status line

`/status` replies with a single compact line instead of `"Status: running"`:
`<emoji> <state> · <project>` (for example `⏳ running · /a/b`), falling back to
`<emoji> idle` when there is no bound project. The detail the user can already
request via `/status` is not duplicated inline; this only makes the one-line
answer compact and visual.

## Interaction with other phases

This change is presentation only. It builds on the status section headings of
the rendering phase and the crash-safe stream of the reliability phase without
altering either. It is the last phase precisely because it has no dependencies.

## Tests

- The inline keyboard is attached while running and removed on finalise.
- `/status` returns a compact `<emoji> <state> · <project>` line.
- Emoji are present on the status and section labels.
