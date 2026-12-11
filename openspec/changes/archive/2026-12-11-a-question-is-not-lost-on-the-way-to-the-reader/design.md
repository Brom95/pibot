# Design

## The lossy bus and why it changes

The output bus (internal/manager/bus.go) is a non-blocking broadcast: Publish hands each event to every
subscriber, and a subscriber whose buffer is full loses that event instead of holding the publisher. This was
deliberate — blocking a publisher was thought to stall a run that is producing output. The measured failure
showed the opposite trade is worse: a QuestionAsked lost on the bus leaves the reader waiting on a question he
never saw, and the run waits on an answer that can only come from him. The same bus carries the run's prose, so
the loss is not specific to questions. The bus is made reliable instead.

## Blocking publish

Hub.Publish hands the event to every subscriber and, for a subscriber whose buffer is full, waits for that
subscriber to take it instead of dropping it. The hand-off keeps the Hub's lock held across the send, for the
reason the lock was already held: a subscriber that leaves and closes its channel while a send is in flight would
panic the process. Holding the lock means a leaving subscriber waits for the hand-off to finish, so the send never
touches a closed channel.

The publisher waiting is the accepted cost. A subscriber that is slow holds its publisher until it drains. That
is backpressure, and it is the correct shape for a bus that must not lose events: the alternative — dropping —
loses the event silently, which is the failure this change removes.

## The bounded buffer

The bridge's subscription channel (streamCh) grows from a buffer of 32 to a bounded 512. The buffer is the slack
between a slow subscriber and a publisher that must wait: a 512-deep buffer lets the bridge fall tens of blocks
behind — a 429 retry, a slow send — without the centre ever being made to wait. It is bounded, not unbounded, so
a subscriber that never drains cannot grow memory without end; it holds its publisher instead, which is the
designed behaviour.

The buffer size is a tuning figure, not a correctness figure. Correctness comes from the blocking hand-off: with
blocking, no buffer size loses an event. The 512 only decides how far behind a subscriber can fall before the
publisher waits.

## What is retired

The bus counted what it dropped (Hub.Dropped, Hub.DroppedFrom) and the plan once considered logging that count
to make the loss visible. With blocking publish the bus no longer drops, so those counters and the drop-logging
are retired: there is no loss to count and nothing silent to write down.

The question ledger keeps no carry and the bridge keeps no dedup. Both existed to recover a report the bus had
lost; with a reliable bus the report is delivered once and exactly, so there is nothing to carry again and nothing
to dedup.

## Alternatives considered

- Carry an open question again until it is drawn (a centre timer re-publishing it, with the bridge deduping an
  already-drawn token). It recovers a lost report but leaves the bus lossy for everything else — the prose still
  vanishes — and adds a carry clock, a dedup guard, and a second path for the same report. Rejected: the loss is
  in the bus, so the bus is fixed.
- A separate reliable channel for questions only. It isolates the question from run-content load but leaves the
  prose lossy and adds a second path the bridge must drain. Rejected for the same reason.
- An unbounded subscription channel. It never blocks and never drops, but a subscriber that never drains grows
  memory without end. Rejected: the buffer is bounded, and a non-draining subscriber holds its publisher, which
  is the designed backpressure.
