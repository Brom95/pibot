# Design

## D1. Drain the stream, keep the tail

`cmd.Stderr` becomes a writer that splits lines and logs each one as it arrives, with the prefix `pi stderr:`, and
keeps only the last 4 KiB in memory for the exit message that today has the whole buffer. The alternative - keep the
buffer and dump it at exit - keeps the failure this change is about: a long-running healthy process is exactly where a
pointer line matters and exactly when nothing exits.

## D2. The seam is the child, not a fake writer

`internal/agent/pi` already starts a real child in its tests. The test starts one that writes two lines to stderr and
then exits, and asserts the slog sink (captured in the test) holds those two lines with the prefix before the exit
error is composed. That is the same shape as the `ErrProcessGone` tests: a real process, a captured answer, no clock.

## D3. Red first, because this is a defect

Behaviour that differs from what a spec says, proved by a live run and by reading the code: the `openspec-workflow-access`
scenario "the journal carries one line" is not met. The repository's rule is a red test before the fix, so the first
commit of this change carries the failing test and the second carries the drain.
