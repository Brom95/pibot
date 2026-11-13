# Design

## 1. Continuation is indentation, and nothing else

A Verify that wraps is a wrapped sentence, and the file already says so by indenting it deeper than the label.
**Chosen:** a Verify line stays open while the following lines are indented deeper than the line the label sat
on, and any line that is not deeper closes it. No new syntax, no change to any `tasks.md`.
**Rejected:** joining every indented line under a Verify - the "Measured" note a closed row carries sits at the
same indent, and swallowing it would put last run's evidence into the criterion the next run must satisfy.
**Rejected:** asking the writer to keep Verify on one line. The wrapped form is what the repository's own files
hold, including the archived ones this tool reads today.

## 2. The join is a space, and the text is otherwise untouched

The Verify arrives as one line because the caller prints it inside one line - the rows answer, the linked
answer, and the refusal of a close without evidence all put it after a label. **Chosen:** join the wrapped
lines with a single space and change nothing else of the text: no re-wrapping, no punctuation added, so the
words the agent quotes are the words the file holds, which is what a report is judged against.

## 3. What this does not claim to fix

The analysis of 2026-11-13 counted 6 shell reads of `tasks.md` out of 440 calls. Reading the whole criterion
is what makes those reads unnecessary; the count is the next run's measurement, not this change's claim.
