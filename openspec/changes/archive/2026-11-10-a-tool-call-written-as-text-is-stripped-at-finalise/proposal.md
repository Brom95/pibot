# A tool call written as text is stripped at finalise

## Why

The streaming path recognized long ago that the harness sometimes writes a tool call into the answer text
instead of reporting it as an event, and it strips that markup before the draft reaches the reader. Finalise
never learned the second half of that rule: it strips only when the whole answer is markup
(`harnessCallIsWhole` in `internal/bot/bot.go:3863`), so an answer of prose plus a call is delivered with
the raw block. Measured 2026-11-10 04:51:00-04:51:03 in chat 123456789: the journal logged
`bot: harness tool call written inside prose chat 123456789: tools.ask_user_question`, and the reader
received a 22889-byte message whose last paragraph was the block itself. He read it as a broken answer
(«снова ответ с tool_call, видимо это был вопрос»), and the question the run meant to ask never arrived.

## What Changes

- The strip moves into `sendAnswerBlocks`, the one function where answer text becomes a delivered message, so
  the run's final answer, the held interim answer and a partial answer are all stripped by the recognizer the
  streaming path already uses (`harnessCallStripFromAnswer` in `internal/bot/bot.go`).
- The finalise path records in the journal the names it swallowed, the way the streaming path already does.
- When an ending's answer carried such a call, the reader gets one silent line naming the tool and saying the
  bridge executed nothing - wording written for this shape, because the existing no-answer sentence contradicts
  an answer that did arrive.
- The `ask-the-master` skill names the calling form a session can take: where direct tool calls are not
  available to the run, the question is asked through the script-callable form. That is what happened here: the
  run is codemode-only, a direct call became prose, and no tool executed it.
- No requirement is dropped: an answer whose text is only markup keeps its existing ending.

## Capabilities

- **New capabilities**: none.
- **Modified capabilities**:
  - `telegram-bridge` (`openspec/specs/telegram-bridge/spec.md`): an ending whose answer carries prose around
    a tool request is recognized the same way as one whose text is only markup - no markup delivered, the name
    in the journal, the reader told.
  - `agent-questions` (`openspec/specs/agent-questions/spec.md`): the asking skill names the calling form the
    session can take, so a question never depends on a calling convention this run does not have.

## Impact

- Code: `internal/bot/bot.go` (`StreamFinaliseHandler`, the strip helpers it already calls),
  `internal/ui/telegram/wording.go` (one new sentence for this ending),
  `.pi/skills/ask-the-master/SKILL.md`.
- Tests: `internal/bot/harness_toolcall_test.go` grows; new wording covered in `internal/ui/telegram`.
- No protocol change, no storage change, no migration. The daemon needs a rebuild and a restart to carry it.
