# Proposal

## Why

A question that allows several answers reaches the reader as a queue of yes/no messages, because pi gives
the bridge only single-choice dialogs and the ask tool asks one per option. The reader's own words on
2026-11-13, when the daemon was asked a `multiSelect` question with three options: "вопрос дошел криво, я
не могу ответить на вопросы" — plural, several questions where one was asked. Each extra message also loses
the context of the question it belongs to: by the time the third yes/no arrives, the first has been rewritten
as an accepted answer and the reader is counting buttons across three messages to remember what he was asked.

Telegram offers nothing to take instead. The Bot API is at 10.4 (9 November 2026) and its tap primitive is
still the inline keyboard button: `InlineKeyboardButton` has no `select` field, no checkbox, no board;
`KeyboardButton` has none either; rich messages (10.3) add layout, tables and buttons, not inputs. So the
selection state stays ours, and the only question left is which of our two components holds it.

## What Changes

- A `multiSelect` question is asked once: one message, one control per option carrying its mark, a
  "done" control, and the typed row the tool already offers. A tap on an option moves its mark and keeps the
  question open; only the done control, a typed answer, or the reader's refusal ends it.
- The bridge learns to redraw a question instead of adding one: a question that arrives in the shape of the
  question just closed in that chat rewrites that same message rather than sending a new one. This is what
  makes the tool's loop invisible to the reader, and it holds for any question of the same shape, not only
  for a multi-select.
- Several chosen options return to the agent as one answer line, naming them in the order the tool gave them,
  so the agent's next step reads the same as it does for a single choice.
- The single-choice path is unchanged: one tap, one answer, the message rewritten to the accepted answer as today.

## Capabilities

- `agent-questions`: a question that allows several answers is asked and answered as one question.
- `telegram-bridge`: a question asked again in the shape of the one just answered is redrawn in its message.

## Impact

- `tools/agent-extensions/user-ask-core.js` (the tap loop, the marks, the answer line) and its test file.
- `tools/agent-extensions/user-ask.ts` (one question walked once instead of one dialog per option).
- `internal/bot/dialogs.go` and its tests (a redrawn question keeps its message; the answer notice of the
  question it replaced is not left behind).
- Installed surfaces: the workbench/user-ask extension and the daemon, both by the repository's own installers.
- Nothing in Telegram's shape is new, so no client-version floor is added. The fresh field
  `InlineKeyboardButton.disabled` (Bot API 10.x) is used only if a later row decides to grey out the controls
  after the answer; this change does not depend on it.
