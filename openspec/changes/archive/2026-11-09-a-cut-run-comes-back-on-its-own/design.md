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

## What the code already does for a cut run (read 2026-11-09, before row 2.1 was written)

The resume machinery exists and is wired; row 2.1 is a gap in what it can see, not a missing feature.

- internal/manager/resume.go builds a ResumeDirector with a per-conversation budget (runs.ChargeResume, runs.BurstSpent), a delay ladder (runs.ResumeDelay -> book -> wake), give-up codes (ResumeSpentBudget, ResumeAdapterGone, ResumeNoSessionRef) and one chat line on give-up (AnnounceResumeGiveUp).
- The adapter can return a conversation to a recorded session: agent.ResumeRun (ports.go:206), implemented at internal/pi/resume.go:39. The centre discovers that capability rather than assuming it.
- The bridge drives it at startup: internal/bot/reconcile.go:28 ReconcileRuns marks every open run as a cut run for its agent, reads back the drain's own stop note (drainCutLedgerReason, bot.go:1141), consumes it, then calls director.ReconcileAll.

The gap, in one line: ReconcileAll (resume.go:174) walks d.runs.OpenRuns(), and ReconcileOne (resume.go:186) answers "nothing is unfinished" unless the record is open - while the drain closes the run it ends (CloseRun at bot.go:695, stop note at bot.go:1155). A drain-cut conversation thus has a session reference in the record, the reason in the record, a budget and an adapter capable of resuming it, and nothing that ever asks for the resume. Leaving the record open is not the fix: an open record is what made a later drain stand still for 1m8.7s over a run that had been over for 74 s (measured 2026-11-07, quoted at bot.go:686-691).

The shape row 2.1 should take: a closed record carrying the drain's stop note is itself the mark that a resume is owed. ReconcileRuns already finds those records (NoteRecords, reason containing "restarted"), so the director needs an entry point that takes a conversation and the session reference read from that record, instead of the OpenRuns predicate, and reuses attempt/book/giveUp unchanged. Row 2.2 lands in the same place: a run the reader stopped himself must never reach that entry point, and /stop already knows which chat it cut.
