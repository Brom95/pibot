# Design

## Context

Back navigation from the detail-levels settings menu rewrites the current
message to the start screen via `editToStartMenu`, which called the Telegram
client with the raw help text and `parse_mode: MarkdownV2`. The help text contains
`-` (for example `/start - start`), which Telegram MarkdownV2 requires to be
escaped. Telegram rejected the edit with error 400, so the back button never
updated the message and the user could not return to the main screen.

## Goals / Non-Goals

**Goals:**

- Back-navigation edits must send valid Telegram MarkdownV2 text.

**Non-Goals:**

- Rework the Telegram client or formatting pipeline.

## Decisions

- Run edited text through the existing `format.ToTelegram` converter before
  sending, mirroring what `SendMarkup` and `Send` already do.

## Risks / Trade-offs

- [Risk] Error-path texts are still sent raw. → Mitigation: keep the fix
  scoped to back-navigation edits for now.

## Migration Plan

- None.

## Open Questions

- None.
