# Proposal: a failed poll does not end the bridge

## Why

Three times on 2026-11-01 the daemon died like this:

```
08:11:49 pibot[413068]: panic: telegram api error: method=getUpdates ok=false error_code=409
                         description=Conflict: terminated by other getUpdates r…
08:12:36 pibot[423237]: panic: … same …
08:15:44 pibot[423532]: panic: … same …
```

`Bot.Run` returns any `GetUpdates` error, and `main` answers with `panic(err)`. Telegram returns
409 Conflict precisely when a second consumer of the same bot starts polling — which is exactly
what a restart produces: the process being replaced is still sitting in its 30-second long poll
while the new one begins polling. So every restart that overlaps its predecessor ends in a panic,
systemd counts it as a failure (`NRestarts` reached 3), the run in flight is cut, the ledger reopens
it, the resumed agent is killed by the next panic, and the Master's chat fills with resume notices.
A transient Telegram condition, or a second bridge started by hand, is enough to bring the daemon
down, and a goroutine dump is what is left in the journal instead of an explanation.

## What changes

- The poll loop treats a failed poll as what it is: transient. It logs what the failure means —
  naming a 409 as a collision with another consumer of the same bot, and saying what to check —
  waits with a bounded backoff, and polls again. Only a drain or a cancelled shutdown context ends
  the loop.
- A failure to set the menu commands at startup is reported and does not refuse to run: the menu is
  set again on the next delivery, and a bridge that refuses to start serves nobody.
- `main` says why the bridge ended and exits with a status, instead of panicking and dumping
  goroutines into the journal.

## Impact

- `internal/bot` (the poll loop, a new `pollFailureReason`, one Bot field for the retry delay),
  `main.go`.
- No new surface for the agent, nothing changes in what the chat sees. Restart behaviour the Master
  asked for stays as it is; what stops is the crash that follows it.
