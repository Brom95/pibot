# The answer message carries only the answer text

## Why

Measured in the raw-response journal on 2026-11-03: of the three final answers this daemon sent in the window I could parse - three, because draft payloads are enormous and six thousand journal lines buy only that much - two carried collapsed blocks of the run that produced them. Inside the same message as the answer there were details blocks summarised «🔧 codemode« and «🧠 Thinking«, with tool-call lines like «bash: cd /media/brom/storage/Projects/personal/pibot && grep -rn -« as their body. The reader ’s words for it: «a tool_call landed in an ordinary answer«.

This is not what the specs ask for. Thinking and tool content are specified as stream content kept collapsed by default in `openspec/specs/telegram-bridge/spec.md` lines 120, 125 and 577 - that is, they belong to what the reader watches while the run works. The message that ends a run with its answer is a different thing, and nothing in the specs says it should inherit the run ’s blocks.

The Master decided the shape on 2026-11-03, after the measurement was put to him: the answer carries only the answer text, and the run ’s thinking and tool blocks stay in the stream as their own messages. What he saw is therefore a defect, not a form.

## What changes

- The message that delivers a run ’s answer to a chat carries answer text only. Blocks the run produced for the stream - thinking, tool calls, mid-run reports - are not carried into it.
- The stream keeps what it already keeps: those blocks continue to be delivered as their own collapsed messages while the run works, unchanged by this change.
- Nothing here changes how a run that ends without an answer is worded. That rule is in force in the `telegram-bridge` capability (`noAnswerNotice` in `internal/bot/bot.go`, the requirement at spec line 909 with its scenario at line 934) and is not touched.

## Impact

- Affected specs: `agent-message-streaming` gains a requirement about what the answer message may carry.
- Affected code: the path that finalises a run ’s answer. Read from the current tree, the place where a run draft ’s carried content is handed to the final answer is `internal/pi/manager.go` around 1854-1857 (`finaliseText = liveAnswer`), and blocks reach the draft through `emitBlock` at 1962 with thinking trimmed at 2013 - the row that fixes this has to prove which of those hands the blocks into the answer rather than assume it.
- Affected reading experience: a reader who wants to see what the agent did scrolls the stream, not the answer. An answer becomes shorter.
