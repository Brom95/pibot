## What actually carries the blocks, read off the tree

The mechanism was read before anything was edited, and it is not where this change first draft guessed. What the tree does today, with file and line named:

- internal/bot/bot.go around 3655-3698 (StreamUpdateHandler): a block that is not an answer is appended to the run draft (ds.blocks) and pushed as a live draft, and a copy of it is accumulated into the chat buffer state for the periodic buffer message. A block whose kind is contract.BlockAnswer returns early: it is held as heldAnswer, and an earlier held answer is released silently. The answer is deliberately kept out of the draft blocks.

- internal/bot/bot.go:3731 (StreamFinaliseHandler): at run end it flushes the batch, calls sendBufferIfActive, deletes the draft, then delivers the held answer through sendAnswerBlocks, and writes noAnswerNotice or interruptionNotice when there is no answer.

- sendAnswerBlocks (internal/bot/bot.go, twelve lines): its blocks are built from the answer markdown alone - richBlocksFromMarkdown(answerText, true) - plus the status line. This path is clean, and the archived decision it comes from (Design: separate the answer from the stream, in archived change 2026-10-26-telegram-stream-answer-delivery) is why it is clean.

- sendBufferIfActive (internal/bot/bot.go, reached from StreamFinaliseHandler at run end and from closeAndRestartDraft): it takes the accumulated buffer blocks, runs each through markProseBlock and collapseWorkingBlocks, composes the status line around them, and sends the whole set as one rich message. That is where the mixing happens: the prose a run streamed as working text and the thinking and tool blocks of the same run leave this function in one message, with collapsed details for the working blocks and a footer around the lot.

So the leak is not that the answer message inherits the draft - the answer path is clean. The leak is that the buffer message, which a reader reads as the run words because it is the message that carries those words at run end, carries the run working blocks beside those words. That is what the raw journal showed on 2026-11-03: a sent rich message whose block list held the answer paragraphs and, inside the same message, details blocks summarised as the thinking marker and the tool marker.

## Decision

### D1. Split at the buffer, not at the answer

The buffer path stops mixing: prose the agent wrote is delivered as its own message, and thinking, tool-call and report blocks are delivered as their own collapsed messages. The answer path stays what it is. Changing the buffer keeps the shape the reader already knows - a run ’s words in a paragraph message, working blocks collapsed - and avoids re-cutting the answer delivery, which two earlier changes already settled.

### D2. The single notifying message is not up for grabs

The notification rule the chat depends on - one message per interaction is allowed to interrupt, the run ’s closing message - is older than this change and is not touched: the split messages are delivered silently, exactly as buffer content is delivered silently now. The row that proves this is a test row, not a claim.

### D3. Nothing is lost by the split

A reader who wants the run ’s reasoning still gets every block, in the same order they finished. The change is about which message they ride on, so the test that guards it asserts presence as well as separation - a fix that achieved cleanliness by dropping blocks fails this change.

## Risks

- Message count grows: one buffer message becomes two or more. Telegram tolerates it, but a run with many working blocks becomes several messages, and the reader ’s scrollback changes shape. This is the cost the Master chose when he chose answer-text-only answers.
- Ordering is load bearing. Working blocks must stay before the prose they produced, or a reader sees a conclusion before the work that reached it.
- Duplication is the trap this area has fallen into before (archived change 2026-10-30-fix-stream-duplicate-sends). The split has to reuse the existing delivery of each block rather than send a second copy of it.

### D4. The delivery order the Master set on 2026-11-03.

He stated the shape in his own words after the measurement was put to him: at the end of a run the stream stops, the 30-second buffer is sent to the chat - it should hold everything that arrived before the final - and then the final arrives. That is the order this change has to make true, in that sequence, with the final message carrying answer text alone.

Read against the code, the order is already the shape of StreamFinaliseHandler: it flushes the batch, sends the buffer, closes the draft, then delivers the answer. What breaks the order today is the last step being *skipped*: `answerAlreadyDelivered(answerText, liveAnswer)` at `internal/bot/bot.go` suppresses the final delivery when the run-end text equals an answer the same run already released mid-run, and the effect in the chat is that the last thing the reader has is an interim message carrying working blocks - which is what he read as a tool call inside an ordinary answer.

The suppression is therefore what this change removes or narrows, and it has to be done without producing the same words twice on screen: when an answer streamed live inside the draft, the draft closes as interim content and the answer arrives once, as the final message. Row 1.2 is the test that a fix did not achieve cleanliness by dropping content, and row 1.4 is the test that the same answer text does not reach the chat twice.

Named consequence: a run whose answer streamed live will now end with the interim content and the final as separate messages. The interim message may repeat words the reader already watched being written. The Master chose that trade-off in the order he named; a design that avoided it by withholding the final is what produced the complaint.
