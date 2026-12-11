## Why

A question the centre opens can be held open yet never reach the reader. The question's report travels the
output bus, and that bus is deliberately lossy: a subscriber whose buffer is full loses the event instead of
holding the publisher (internal/manager/bus.go). The bridge subscribes with a bounded channel (streamCh, buffer
32, internal/ui/telegram/bot.go). When the bridge's run loop is slow — a Telegram send in flight, a 429 retry —
the buffer can fill and a QuestionAsked is dropped. The centre still holds the question open and the run still
waits on it, but the reader is never shown it, and his next message is then taken as the answer to a question he
never saw.

Measured 2026-12-11: question token 658 was opened at 07:41:12, held open about 16 minutes, and answered at
07:57 by the reader's typed message — while its card was never drawn. No draw line, no refusal line, and no send
for it reached the journal. The drop is silent: the bus counts what it threw away (Hub.Dropped) but never writes
it down, so a lost question is indistinguishable from one still in flight.

The same lossy bus carries the run's prose. A dropped RunBlock or the run's final text is a reader who never sees
part of the answer — the same silent failure, one event over. The loss is not specific to questions: the bus is
the place where any event can vanish without a trace.

## What Changes

The bus stops being lossy. A publisher no longer throws an event away when a subscriber's buffer is full; it
waits for that subscriber to take the event. Delivery becomes reliable for every event on the bus — questions and
prose alike — so nothing the centre publishes can disappear on the way to the reader.

- The output bus's subscription channel grows from a buffer of 32 to a bounded 512, so a slow bridge absorbs a
  deep backlog of run output before the publisher is ever made to wait.
- Hub.Publish blocks on a full subscriber instead of dropping: the event is handed to every subscriber, and a
  subscriber that cannot take it yet holds the publisher until it can. The lock stays held across the hand-off,
  so a subscriber cannot leave and close its channel mid-send.
- The bus no longer needs to count or log drops, because it no longer drops. The dropped counters are retired
  with the behaviour they counted.

The cost is bounded and accepted: while a subscriber is slow, the publisher waits. A 512-deep buffer keeps that
rare for the bridge, and a subscriber that never drains is a bug in the subscriber, not in the bus.

## Impact

- Affected spec: agent-questions (an open question's report is delivered reliably, not lost on the bus), and the
  bus's own delivery contract.
- Affected code: internal/manager (the output bus and its Hub), internal/ui/telegram (the subscription channel's
  buffer).
- No change to the asking tool, the question shape, the answer path, the queue that shows one question at a time,
  or the bridge's question handling — those stay as they are. The question ledger keeps no carry and the bridge
  keeps no dedup, because the bus no longer loses the report to carry or dedup.
