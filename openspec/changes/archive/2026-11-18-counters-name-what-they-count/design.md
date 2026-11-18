## Context

The session analysis (see `research-session-analysis-2026-11-18.md`) read this session's own transcript and found
three counters reporting classes they did not measure, plus two doors whose behaviour the repository already
promises and does not deliver. The numbers are quoted there, so the decisions below argue only about shape.

## Goals / Non-Goals

**Goals:**
- A quoted number means what its class name says, or the class name changes.
- A check that proves an absence is not counted as a mistake.
- A row written through the door sits under the heading the call named, and the CLI's strict check agrees.
- A refusal says what else stopped.

**Non-Goals:**
- No new tool, no dispatcher, no standing apparatus - the review checklist calls those the expensive answer.
- The reach view of the session instrument: it worked and printed what it was asked to print.
- The prose tell-detector's open sighting (the Russian word «изменение»): it belongs to whoever edits that
  instrument next, and is already recorded in the previous change's work record.

## Decisions

**1. The shell-reading class names planning files, and a second class shows the rest.**
Today one pattern (session-scan.mjs line 41) matches any read of a path under `openspec/changes/` or
`openspec/specs/`. The fix keeps the reading-verb part and requires a planning name: `tasks.md`, `proposal.md`,
`design.md`, `spec.md` under a capability directory, `work.json`. A second class, named for what it is, counts
reads of other documents in those directories: research notes, report files, work records that the doors do not
answer. The instrument already carries a `tasks.md`-specific class (line 49), so naming files in a pattern is
this file's own established practice, not a new idea.
Rejected: dropping the broad class. The requirement of this repository's own spec promises two numbers - doors
called, and shell readings they were to replace - and with the class gone a real planning-file read goes unseen.

**2. An expected absence is its own class, read from the result.**
A bash call that asks for a count (`grep -c`, `test`, a negated `grep`) and returns a stdout naming zero is
reported as an answer of zero, not as a wasted move. The decision reads the tool result, not the author's intent:
the shape is the question ("how many"), the answer is the number.
Rejected: treating any nonzero bash exit as suspicious - that is today's defect and it punishes a run for
checking itself. Also rejected: telling the writer to add `|| true`, which hides real failures.

**3. A written row goes to the end of its group's block.**
The insert point becomes the end of the block belonging to the group the call named: the group heading, its row
lines and their indented continuation lines, up to the next heading or the next row. The tests pin the row's
number and its indent today; nothing pins placement, which is why the defect survived - `renderAddRow` in
`tools/agent-extensions/openspec-core.js` is where the point is computed.
Rejected: appending at the end and then re-sorting the checklist. That rewrites a file the reader may have edited
by hand, and the door's own promise is that the row joins the shape of the checklist it writes into.

**4. The refusal names what else stopped.**
The guard's answer lives in `tools/agent-extensions/workbench.ts`. One sentence is added: the whole command line
was refused, so nothing chained after the guarded verb ran. The existing test that pins that answer is widened to
require the sentence - find it by grepping the refusal sentence in the extension's test files rather than by
adding a new one.

**5. The re-measurement is one row, and it lands in the note, not in a dashboard.**
After the classifiers change, the same transcript is read again and the note gains the corrected numbers beside
the old ones. That is how the next review can compare them without a new instrument.

## Risks / Trade-offs

[A planning-file pattern still misses a read] → a script that walks the directory rather than naming a file is
not counted. The class prints the pattern it used, so a report quotes a bounded claim instead of a total, and the
reach view is not affected.
[Two classes make the output longer] → the output stays one line per class; the added line names documents no
door answers, which is the number a report most often needs to exclude.
[Row placement logic rewrites a file with hand edits] → the door writes only the block it was asked to extend;
the fixture test includes a hand-written comment line inside a group to prove nothing else moves.
[The refusal sentence grows a description that every request pays for] → it goes in the refusal answer, not in a
tool description, so it costs only the run that already made the mistake.
