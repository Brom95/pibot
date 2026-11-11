# Proposal: a cut run comes back on its own

## Why
The reader reads "Agent error: This operation was aborted" and has to decide what it means. Measured in the
journal of 2026-11-09: run_error with text "This operation was aborted" at 16:08:36, 16:30:46 and 16:34:09 -
every one of them within seconds of a restart the bridge was asked for, and the sentence in front of it is
ours (internal/bot/bot.go:4168 and :4170 send "Agent error: " + text).

So the bridge aborts the run it is draining, reports that as an error, and leaves the reader holding a
failure he did not cause and cannot act on. The settle guard (tools/agent-extensions/run-guard.ts) does not
help here: it catches a run that ended quietly, not one that was cut.

## What changes
- Name the kind of an abort before reporting it: the bridge's own doing (drain, restart, /reboot, /stop), a
  cancel from pi, or no cause at all. The cause belongs to the event; today the error path prints the text
  and nothing else.
- When the cause is the bridge's own drain, resume the same conversation once the new process is up, with a
  bounded number of attempts - the work continues and the reader reads one status line, not an error.
- When the cause is not ours, report it as what it is, in a sentence that never asks him to resend (the rule
  row 4.1 of the-bridge-continues-a-silent-run applied to the no-answer ending).

## Impact
- internal/contract (a third ending name), internal/agent/pi (the cause the event carries), internal/manager
  (who owns the resume and its bound), internal/bot (the error path at bot.go:4168),
  internal/ui/telegram/wording.go (new codes and sentences).
- Related, not the same: the existing requirement "A reinstall does not cut the reply in progress" is about
  a stop signal reaching the process; this is about the run the drain already cut.
