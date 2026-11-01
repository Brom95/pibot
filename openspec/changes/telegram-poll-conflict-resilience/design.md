# Design

## Decision 1: the poll loop survives a failed poll, and only a shutdown ends it

A failed poll is not a reason for the bridge to stop existing: it is one request that did not
work. The loop logs what the failure means, waits (base 1s, doubling, capped at 15s), and polls
again. A drain still stops fetching immediately, and a cancelled shutdown context still returns
nil — the behaviour the drain change relies on is untouched, it is tested again in
`internal/bot/drain_test.go`.

The alternative — handling 409 alone and letting every other failure panic — was rejected: it keeps
the crash for every other transient condition (a DNS blip, a 5xx from Telegram, a connection reset),
which are the same class of event and were never the point.

## Decision 2: the reason is named, because the fix belongs to the operator

A 409 "Conflict: terminated by other getUpdates" is not a network problem. It means something else
is polling this same bot, and the two real causes are actionable by whoever is reading the journal:
a second `pibot` started by hand (AGENTS.md already says it must be killed), or the overlap between
the process being replaced and the one replacing it. The log line says which of the two it most
likely is, so the next occurrence is diagnosed from the journal instead of guessed at.

`pollFailureReason` is a pure function so the naming is testable without a fake Telegram.

## Decision 3: no retry hidden inside the transport

`internal/telegram` already retries 429 inside the client. 409 was deliberately left out of that
path: silently retrying inside the transport would hide the fact that a second consumer exists,
which is the one thing the operator needs to see. The retry lives in the bridge, where it is logged.

## Decision 4: `main` reports, it does not panic

A panic in `main` prints a goroutine dump and looks like a defect even when the cause is external.
The bridge now logs why it ended and exits with status 1, so systemd still sees a failure and can
restart it, while the journal keeps a sentence instead of a stack.
