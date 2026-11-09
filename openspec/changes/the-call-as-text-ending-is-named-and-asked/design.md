# Design

## D1. The reader's line is chosen from the ending that arrived

`StreamFinaliseHandler` already reads the markup out of the text it is about to deliver
(`harnessCallIsWhole` → `contract.CallAsTextToolName`) and then throws the text away. It chooses the closing
line from `classifyRunStop(stopReason, answerText)` before looking at what it read: for the live 18:17:38 and
18:56:56 endings `stopReason` was pi's raw `"stop"`, so the outcome was `outcomeNormal` and the line was
`RunClosedWithoutAnswer`. The fix is one line of precedence: an ending whose whole text is a request the
harness never took is `outcomeCallNotExecuted` even when the cause crossed the boundary unnamed, because the
text is the fact and the stop word is a spelling. The classification stays a pure function of (cause, text),
so the existing `closing_cause_test.go` cases keep their meaning.

## D2. The budget refills on the reader's message, whichever door it came through

`closingAskUsed` is refilled in exactly two places today: the branch of `deliver` that starts a run, and
`finish` for a run that wrote answer words. Reader text that is steered into a run in flight
(`steerReaderMessageLocked`) or parked for it (`s.queue.Park`) passes neither — measured 18:46:09, where the
run carried the trace of the 18:46:05 `/new` update, not of the Master's own message, and the 18:56:56
call-as-text ending was refused its ask by a budget spent at 18:17:24 and 18:24:29. Both doors refill the
same counter the starting door refills: the reader speaking is the event, the branch he happened to take is
not. `closingAskChainLimit` stays 2, so the anti-loop guard the 2026-11-03 comment asks for is unchanged.

## D3. The 🏁 sentence drops the count it cannot keep true

The sentence says «It has been asked once to write it». That claim was true of the run the wording was written
for and is false of the run that received it at 18:56:59. Making it true would mean carrying the ask count
across three layers to reach a chat that does not read numbers; the sentence therefore stops claiming it. The
flag prefix stays — `AnswerWords` skips lines beginning with 🏁, so a run must not be counted as answered by
its own outcome line — and the sentence still never asks the Master to resend.

## D4. What this change does not claim about run-guard

The extension was shipped today and every row of its change was closed on unit and wiring tests. The journal
of 18:56:56 shows the ending its core names `written-out-call`, no injection producing a turn, and none of
the lines it writes for a second silence. That is an open finding, not a row here: a row whose Verify can
only be satisfied by a live occurrence is not a row. It goes to NOTES.md with the timestamps, and the Master
hears it in the report.
