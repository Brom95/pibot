# Proposal

## Why

The question tool refuses a question text the chat demonstrably carries. Measured live 2026-12-03: a questionnaire whose only fault was a question of 612 characters answers `question 1: question is 612 characters, the bound is 600` from `questionsProblem()` in `tools/agent-extensions/user-ask-core.js`, nobody is asked, and the run is charged the call. The bound is named nowhere a run can read it - not in `openspec/specs/agent-questions/spec.md`, not in the `question` field's own parameter description, not in the tool's long description (which names only the label and the description bounds), and no test pins it - while the chat that would have shown the question holds one message to `telegram.MessageTextMaxLen` (4096, declared once in `internal/telegram/limits.go`) and `internal/ui/telegram/bot.go` splits answer text at that ceiling instead of dropping it. The live spec already says the tool SHALL refuse "what this transport cannot render"; 600 is not that.

## What Changes

- `LIMITS.questionChars` (600) leaves the question tool: the tool stops refusing a question text on a number of its own, and keeps the bounds that belong to the controls and the wording - 1 to 4 questions, 2 to 4 options, a header at most 16, a label at most 60, a description at most 200, a preview at most 1200 characters.
- The transport's own ceiling is measured where the question card is composed: `renderQuestion` in `internal/ui/telegram/dialogs.go` holds the card - the heading, the question, the numbered option lines - against `telegram.MessageTextMaxLen`, the budget the transport declares. A card that would not fit is not drawn: nothing reaches the reader as a half-question, the asking side is released with a refusal, and the log names the card length beside the budget.
- What the run is told is rewritten to the truth it can act on: the `question` parameter description and the tool's long description say that the card is drawn as one message and that a card over the budget comes back refused and names its length, instead of leaving the question length unbounded in words and capped in code.
- The card keeps its lines. `questionTitle()`, `multiTitle()` and `typedLine()` stop collapsing the question, its markdown preview and the reader's own typed answer into one line: line breaks survive, runs of spaces inside a line still collapse.
- `openspec/specs/agent-questions/spec.md` and `openspec/specs/telegram-bridge/spec.md` are modified so the requirement that names the tool's bounds names the ones the tool actually holds, and a question card too long for one message is a named refusal rather than a silent draw.
- The asking skill's line about bounds is corrected to what the tool now enforces.

Nothing here changes the bounds of the controls: 16 / 60 / 200 / 1200 keep their values and their tests.

## Capabilities

### New Capabilities

None. The work belongs to the two capabilities the question tool already lives in.

### Modified Capabilities

- `agent-questions`: what the ask tool refuses is what this transport cannot render - the question text is no longer refused at a bound the tool invented, and a question the reader can be shown is not refused at the tool.
- `telegram-bridge`: the bounds a malformed-questionnaire refusal names are the ones the tool holds; a question card too long for one message is refused with its length named and the reader left unasked.

## Impact

- `tools/agent-extensions/user-ask-core.js` - `LIMITS`, `questionsProblem()`, `questionTitle()`, `multiTitle()`, `typedLine()`.
- `tools/agent-extensions/pibot-integration.ts` (installed as `~/.pi/agent/packages/pibot-agent/units/pibot-integration/index.ts`) - the `question` parameter description and the tool description, and the words the ask call answers with when the bridge will not draw the card.
- `internal/ui/telegram/dialogs.go` - `renderQuestion` measures the card it composes against the transport budget and refuses the draw.
- `tools/agent-extensions/skills/ask-the-master/SKILL.md` - the bound sentence a run reads before asking.
- Tests: `tools/agent-extensions/user-ask-core.test.js`, `tools/agent-extensions/ask-tool-shape.test.mjs`, a card-budget test in `internal/ui/telegram`, plus the full `node --test tools/agent-extensions/`, `tsc` and the Go suite.
- Not touched: the third-party provider of the tool name (already withdrawn), the callback payload ceiling, the answer wording of a tap, the control bounds themselves.
