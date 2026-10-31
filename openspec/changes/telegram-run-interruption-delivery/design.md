# Design — telegram-run-interruption-delivery

## Context

`EmitRunEnd` carries the text that ended the run, and the bridge delivers it as
the final message with the run's one notification. On agent death
`onProcessExit` already emits a run end with empty text (manager.go), and the
archived notification policy makes exactly one message per run notify. Neither
path asks whether the ending text is an answer.

Two live failures:

- 17:00:15 — `sendRichMessage ... notify=true` delivered text that was a raw tool
  call, because the model emitted control markup as its last assistant text.
- 17:01:15 run — `systemctl --user restart` at 17:12:45 killed the bridge mid-run;
  no run end was emitted, so nothing was delivered or notified for that work.

## Decision 1: the ending text is classified, not trusted

A final answer must carry prose. A candidate is control markup when it contains
tool-call control markers (`<toolcall`, `<tool_call>`, `<invoke`, `</parameter`)
and has no prose line outside them. Control-markup-only text:
- is delivered silently as a tool-kind block (the existing vocabulary), so the
  user still sees what the agent tried to do,
- never carries the run's notification,
- does not count as the run's answer, so the "no answer" notice applies.

Rejected: dropping such text silently. The user then sees nothing at all for a
run that ended, and a lost tool call is worse than a quiet one.

## Decision 2: no answer is announced, not implied

When a run ends with no prose answer, one short notifying message states that.
It reuses the notification slot the run already owns, so the "exactly one
notifying message per run" rule holds.

## Decision 3: shutdown flushes, then says so

On a shutdown signal the bridge stops polling new updates — an unacknowledged
update is replayed by Telegram to the next process, so the prompt is not lost —
delivers the accumulated content of the in-flight run silently, and sends one
notifying interruption notice naming the reason and that the prompt will be
picked up again. The notice is bounded: it names the interruption, it does not
dump partial content as if it were an answer.

## Risks

- A run that legitimately ends with a short answer containing a code sample that
  looks like control markup would be reclassified. The classification requires
  *only* control markup with no prose, and code fences are prose-carried content,
  so an answer stays an answer.
- An interruption notice plus the replayed prompt means the user sees two
  messages for one work item: the notice, then the restarted run's answer.
