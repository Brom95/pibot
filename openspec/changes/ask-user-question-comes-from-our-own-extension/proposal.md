# Proposal

## Why

The reader has been answering the agent's questions by typing. Measured on 2026-11-09, three of his answers
arrived as text he had to compose ("4 variant, but the buttons did not reach me", then "yes"): the question was
carried to the chat as a **text** question, and a text question has no choices to tap.

The cause is in the package that owns the tool today, `npm:@juicesharp/rpiv-ask-user-question` v2.15.0, named in
`~/.pi/agent/settings.json` under `packages`. Its own source says what it does when the host is not a terminal
(`rpc-fallback.ts`, header lines 4-18): the TUI path mounts `ctx.ui.custom()`, which in RPC mode "resolves
`undefined` without rendering anything"; the RPC walk uses `ui.select` and `ui.input`, and states its own trade-off -
"multi-select is a free-text numbers input instead of checkbox rows". So:

- a `multiSelect` question is asked as `ui.input` - our bridge carries an `input` dialog as a text question, exactly
  as specified, and the reader gets a numbered list to type into. Measured 13:45:12 (`sendMessage status=200`, the
  bundle question) and again 14:13:29 (the archive question, `token="86"` re-asked). The journal holds no
  "cannot be answered by tap" line: nothing broke, the asking side chose no choices.
- for a single-select question it builds each option as `"N. label - description"` (line 119) and hands that whole
  line to `ui.select`. Our bridge lays one option per button, and a button is not a paragraph: today's longest such
  line was about 280 characters.
- the questionnaire text the reader reads is the third party's own, English instruction line included ("Enter the
  numbers of all that apply..."), so the reader is told to type numbers by a tool that has controls for tapping.

Writing our own tool is smaller than patching over a package we do not hold, and the shape it needs is already in
this repository: `select`, `confirm`, `input` are the dialog methods pi carries over RPC (docs/rpc-extension-ui.md),
and this bridge already renders a `select` as one button per choice and resolves a tap by position
(`internal/bot/dialogs.go`, `internal/ui/telegram/question.go`).

## What Changes

- `tools/agent-extensions/user-ask.ts` plus `user-ask-core.js`: our own question tool, registered under the name the
  agents already speak - `ask_user_question` - so `.pi/skills/ask-the-master` and the muscle memory of every run keep
  working.
- Every question is asked as a dialog the reader can answer with one tap: single choice through `ui.select` with the
  short labels as options, several choices through one `ui.confirm` per option, a typed answer through `ui.input` only
  after the reader tapped the entry that asks for one. The tool never calls `ctx.ui.custom`.
- The descriptions and the preview of a choice live in the question text the reader reads; the labels live in the
  controls he taps. Bound named here and tested: a label at most 60 characters, so the sentence he taps is the whole
  sentence.
- The third-party package leaves `~/.pi/agent/settings.json`, the previous file kept under `~/.pi/backups`. Two tools
  answering one name is not a state to ship.
- `install.sh` installs the new extension and its core module, as it already does for the other two.

## Out of scope

- A multi-toggle keyboard (several choices in one message with a submit control). It needs a dialog kind pi's RPC does
  not have; the row-by-row confirm walk is the honest form of the same decision until that exists.
- The `sendRichMessage` 400 `RICH_MESSAGE_BLOCK_UNSUPPORTED` before a question. Measured today: four occurrences, and
  four times the draft text arrived by the following send within one second. Logged, recorded in NOTES.md, not the
  thing that cost the reader his taps.
