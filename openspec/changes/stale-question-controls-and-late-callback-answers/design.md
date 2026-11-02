# Design

## Context

Measured, not assumed. The chat is a single private chat; the daemon answers it from one process. `GetUpdates` is called from `Bot.Run` (internal/bot/bot.go:1207) and each update reaches `HandleCallbackQuery` (internal/bot/bot.go:1537) through `HandleUpdate` (internal/bot/bot.go:2846 -> 2851) on the same serial path, so a callback waits behind whatever the loop was doing: 150 seconds of a held loop produced two `getUpdates` calls, and every one of the eight `answerCallbackQuery` calls that eventually ran was refused by Telegram as too old.

`HandleDialogCallback` (internal/bot/dialogs.go:57) already answers the callback first, then parses the control key, then asks the centre (`AnswerDialogIndex` / `RefuseDialog`). When the centre resolves, `markQuestionTaken` (same file, line 163) rewrites the question message with `EditMessageTextWithMarkup` and `tui.ClearInlineKeyboard()`; that clearing works live - the 19:14:34 edit of message 16148 returned a message with no `reply_markup`. When the centre does not resolve, the code sends a word and leaves the message untouched, guarded by `TestATapThatAnsweredNothingLeavesTheQuestionMessageAlone`.

Telegram side, read today: `editMessageReplyMarkup` documents `reply_markup` as the way to change the attached markup of a message, and the Bot API answers a callback only while its query is fresh - the observed failure text is "query is too old and response timeout expired or query ID is invalid". The daemon edits text and markup in one call today, and the live response shows that combination does remove the buttons.

## Goals / Non-Goals

**Goals:**
- Dead controls die on the first tap that proves them dead, with the reason still said.
- The callback answer goes out as early as the daemon can manage it, so the reader control stops spinning.
- One empty-keyboard helper instead of two identical ones.

**Non-Goals:**
- Answering a query Telegram had already expired before delivering the tap - only the bridge own delay is in scope.
- Rebuilding the update loop into a different architecture beyond what the measurement shows is needed.
- Changing how an answer, a refusal, or a closed question reaches the asking side.

## Decisions

- **Reuse the clearing that already works** rather than invent a second path: the closed branch of `HandleDialogCallback` calls the same edit with the same cleared keyboard, keeping the question text and adding the reason line where the answered branch puts its mark. Alternative considered: delete the whole question message - rejected, it erases what the reader was asked and what the chat already recorded.
- **The existing test expectation changes on purpose.** `TestATapThatAnsweredNothingLeavesTheQuestionMessageAlone` today asserts the message is not touched; it is rewritten to assert the controls are gone and the reason is present. That is a behaviour decision, not an accident, and it is written here so the red test is the point rather than an obstacle.
- **Measure the loop before reshaping it.** Candidates: answer the callback in the poll path before dispatching the update; or move dispatch of callback updates off the loop and keep arrival order for the taps of one chat. Which one is chosen is decided by the timestamps the measurement produces, and the measurement is a task, not a hunch.
- **Consolidate `EmptyKeyboard` and `ClearInlineKeyboard`** (internal/ui/telegram/keyboard.go:37 and :67 return the identical payload) into one helper, with both call sites kept honest.

- **Take the controls off when the dialog closes, not only when a tap proves them dead.** The measured case is a run that ended with its question open (`conversation_closed` at 19:23:54) and controls that outlived it through eight taps. Cleaning at closing prevents the wrong taps instead of apologising to them; the tap-time cleanup stays as the safety net for controls a restart or an older binary left standing. Alternative considered: leave the message alone and only answer politely - rejected, that is exactly what produced the eight dead taps on 2026-11-02.

## Decision: closing a stream is what a question does to the chat that is streaming

The Master stated the rule twice and in the same words: before a question is sent, the stream is closed and the
buffer sent. The archived dialog-bridge change enforced it for a chat that had gone quiet - the safety-net buffer
is drained when the question event arrives - and left the live case untouched. In the live case the delivery skips
itself on purpose: while a draft is being edited, the bridge treats the stream as the delivery and the buffer flush
returns without sending, so a question event found a chat whose stream stayed open and was edited after the question
was presented. What the reader then sees is the run own text arriving after the question that interrupted it, which
is exactly the confusion the Master named.

The chosen shape reuses the run-end closure rather than inventing a second one: the open draft is finished with the
content it carries, the answer text the stream was holding and the accumulated blocks are delivered, all silently
because the question is the one message allowed to interrupt the reader, and the stream is then restarted under a
fresh draft id. Restarting matters: the run that asked the question goes on producing content, and dropping the draft
outright would make a bridge ignore everything that follows - the stream handler treats a chat with no draft as a run
that already finished.

What this does not claim: closing a draft delivers its content as a message the way a run end does, so a live read of
the same chat still has to show that interim content is not shown twice. That is recorded as an open question rather
than assumed, and it is the proof the live half of this row owes.
## Risks / Trade-offs

- Editing a message the reader is currently looking at can surprise: a tap on a closed question now changes that message under their fingers. Mitigated by keeping the question text and adding one line naming the reason.
- Moving callback handling off the loop risks reordering taps. Mitigated by keeping the per-chat order and asserting it in a test.
- The answer window is Telegram side, so some expired queries stay unanswerable whatever this daemon does; the honest claim is a shorter own delay, and the row says so.
## Decision (added 2026-11-02, after the live attempt of row 4.2): how a question survives its run

The Master was given three shapes and chose the third: a question still belongs to the run that asked
it and dies with that run, but a new run of the same chat presents an unanswered question again instead
of leaving dead controls standing on the old message.

*Why this one and not the other two.* Keeping a question open past its run makes the centre hold state
no process owns - the asking side is gone, and an answer arriving for it has nowhere to resume. Leaving
the question dead and silent is what the reader actually experienced: three taps, one closing sentence
repeated, and no way to tell whether any tap counted. Re-asking costs no new centre state and gives the
reader a control that can still resolve.

*The open design question row 4.4 has to settle before implementation.* The memory of which message a
question rode on is in-process (`questionMessages`) and is lost on a restart, and this daemon restarts
for every code change. So either the memory is persisted (which package owns that storage, and in which
file, is a concept-ownership question this change has not answered), or a re-ask is limited to
questions this process rendered and a restart silently drops the rest. Recorded as open rather than
chosen by default.
