# Design

## What the journal says today
run_error carries the text and nothing else: "This operation was aborted" three times on 2026-11-09, each one
seconds after a restart. The bridge holds the restart in its own hands (install.sh exports the drain window
and TimeoutStopSec=180; /reboot asks the restart door), so the cause is knowable at the moment the error
arrives - it is simply not consulted before the sentence is printed.

## Where the cause belongs
The adapter already names endings for the centre (internal/contract/run_ending.go: RunEndingCallNotExecuted,
RunEndingWithoutAnswerWords). A cut is a third name in that set, and the bridge reads the name instead of
measuring the ending again from text - one place to name an ending, as AGENTS.md requires.

## Who resumes, and how far
The manager owns process life, so the resume belongs there: a bounded, recorded attempt to continue the same
conversation after the new process is up, keyed by chat, with the bound arriving as an argument
(Milliseconds in tests, seconds in production - the repository's rule against waiting on a wall clock). The
bot only says what happened, through new wording codes, so no pi shape crosses the centre.

## What the reader reads
One line, chosen by the cause: continued (with the bound left), stopped by him, or stopped for a reason the
bridge cannot name. None of them asks him to resend: that is the rule closed in row 4.1 of
the-bridge-continues-a-silent-run, held by internal/ui/telegram/run_closed_without_answer_notice_test.go.
