# Design

## Context

See proposal.md - Why. The measured shape of the two sides:

- The ask tool composes the card the reader reads in `questionTitle()` / `multiTitle()`: the header part, the question, then every option as its own line, then the preview. The bridge composes the same card again in `renderQuestion` (`internal/ui/telegram/dialogs.go`): its own heading line, the prompt, then `N) option` lines, and sends it as **one** message through `SendMessageWithMarkup` with the inline keyboard attached. Nothing in that path splits or measures the text.
- The transport's budget is declared once - `MessageTextMaxLen = 4096` in `internal/telegram/limits.go` - and Decision 15 of `layered-module-architecture` with `TestTelegramImposedBudgetsAreDeclaredHere` refuses a copy of a Telegram-imposed number anywhere else. Answer text is already chunked with that constant in `internal/ui/telegram/bot.go`.
- A question the interface cannot carry already has a named path: `agent.DialogUnsupported`, `DeclineUnsupported`, `contract.QuestionUncarried`, `renderUncarriedQuestion`, and the bridge's own release of the asking side (`refuseDialog`).

## Goals / Non-Goals

**Goals:**
- A questionnaire is refused only for something the reader could not be shown: the shape of the questions and options, the bounds of the controls, a card that would not fit one message.
- Every bound that remains is written where a run reads it before the call, and every bound that refuses is named with the number that went over.
- The card the reader is shown keeps the line structure the asking side wrote.

**Non-Goals:**
- Raising or lowering the control bounds (16 / 60 / 200 / 1200) - they are the project's wording decisions, pinned by the live spec and by tests.
- Splitting a question over two messages: its controls ride one message, and two messages read to the reader as two questions (the redraw rule of `one-question-several-answers`).
- Giving the JavaScript tool a copy of a Telegram-imposed number.
- Asking-side style rules - they stay in the asking skill, as `agent-questions` already requires.

## Decisions

1. **The invented question bound is removed, not renamed.** `LIMITS.questionChars` (600) leaves `user-ask-core.js` and `questionsProblem()` stops measuring the question text. It was never a transport limit, it is named in no spec, no parameter description and no test, and it refuses a question the chat can show. *Rejected:* keeping 600 and only writing it into the tool's description - that fixes only the surprise, and leaves a question the reader could answer unaskable.

2. **The transport's ceiling is measured where the card is composed.** `renderQuestion` measures the text it has just built against `telegram.MessageTextMaxLen` - the same constant the same layer already uses to chunk answers - before it draws anything. Over the budget: no message is sent, no controls are offered, the asking side is released, and the log names the card length beside the budget. *Rejected:* measuring it in the extension (a copy of a Telegram-imposed number outside the transport, which Decision 15 and its test refuse); *rejected:* letting Telegram refuse the send and reading the API error back afterwards - the reader would see nothing while a run waits, which is the failure the existing `question ... failed to reach the reader` log line already shows today.

3. **The release travels as a refusal, not as an answer and not as an uncarried notice in the chat.** The asking side is released on the identity the question arrived on, and `ask()` answers it as a refusal that names the card length and the budget it went over - the same shape the questionnaire refusal has today. The reader's chat gets no half-question and no notice about a mistake the agent can fix in the next call. *Rejected:* the `QuestionUncarried` path - that sentence exists for a question this interface can never answer (a method it does not speak), and using it for a card the agent can shorten would tell the reader something he cannot act on.

4. **What the model is told is what the tool does.** The `question` parameter description states the rule without copying the number - the question, its header and its numbered options are drawn as one message, and a card over the message budget comes back refused with its length named - and the tool's long description stops naming only two of the five bounds. `ask-tool-shape.test.mjs` is the place that pins such sentences in both the skill and the description, so the sentence is pinned there.

5. **Lines survive the card.** `questionTitle()`, `multiTitle()` and `typedLine()` keep line breaks and collapse only runs of spaces inside a line. The preview is markdown and is meant to be read as blocks; the reader's typed answer is his own text. *Rejected:* leaving `clean()` in those three places - a multi-paragraph question currently arrives as one line, which is both harder to read and measured as one long line.

6. **The bounds that stay are stated as what they are.** The header, label, description and preview bounds are the wording and control bounds of this tool - the label bound exists so the control he taps reads whole - and they stay in the spec sentence that already lists them.

## Risks / Trade-offs

- A run can now write a card the bridge will not draw and learns it only from the refusal → the refusal names the card length and the budget, the parameter description says the card is measured as one message, and the asking skill names the same rule; the reader is never left with a half-question or a waiting run.
- Moving the measurement into `renderQuestion` puts a decision in the drawing path → the draw already refuses there when the callback payload would overflow (`QuestionRows` returns an error and the question is logged as unanswerable), so the shape of "refuse before drawing" is the shape this function already has.
- The line-structure change alters the text every existing question card is built with → the existing card and redraw tests in `internal/ui/telegram` and the ask wiring tests are run whole, not only the new ones.
