# Session analysis of the apply step (2026-11-18): counters-name-what-they-count, six rows worked end to end

This note analyses the run that worked the rows, not the run that explored the defects (that reading is in
`research-session-analysis-2026-11-18.md`, kept beside this one). Every number here was printed by a command in
this repository during the work, and the commands are named so a later review can re-take them.

## What the run did, measured

- Six rows closed, each with its evidence: 1.1, 1.2, 1.3, 2.1, 2.2, 3.1. The door answers read back
  `0 open of 6 tasks`; the preflight answered `ready - nothing is open`; strict validation reports
  `valid: 1 of 1 item(s)`.
- Ten commits from the propose step to the last fix, working tree clean (`git status --porcelain` = 0 lines).
- Tests at the end of the run: `node --test tools/measure/` 42 / 42, `node --test tools/agent-extensions/`
  300 / 300, `go test ./internal/manager/` ok.
- Red runs written first, by row: 1.2 four (count check, in-flight call, other-document class still counted as
  waste, harness trailer hiding the zero); 1.3 three (cross-sentence chain, one-sentence pair, the mismatch
  phrase); 2.1 three (blank line stolen from the next heading, mismatch accepted, `3.2 2.2 ...` glued);
  2.2 one (the refusal did not name the lost chained command); 3.1 one (no session-wide histogram).
- One red run was self-inflicted: an assertion written with a colon the printed header does not have. It was
  caught in the same row and is recorded in that row's evidence rather than hidden.

## What the run reached for, and the verdict

| What the session used | Verdict | What would change in it |
| --- | --- | --- |
| `openspec_row_close` | kept | It refused nothing wrongly, and its answer (before line, after line, diff, counts, the goal line it moved) is what the report quoted. No change wanted. |
| `openspec_work` with `note` | kept, and it earned its keep | The context carried into row 2.1 (which helper to split, what the real defect was) was read straight from the record in the next turn: no re-discovery. |
| `openspec_query` actions `rows`, `validate`, `linked` | kept | `rows` returns each Verify line whole, which is what the evidence had to answer. One call per question, no shell loop over `tasks.md`. |
| `tools/measure/session-scan.mjs` | kept, widened by this change | Three classes now name what they count; the session-wide histogram makes an old number re-runnable. Two classes are still blunt - see offer 1. |
| `tools/measure/prose-shape.mjs` | kept, widened | Chains stop at a sentence end; the stop list now names the sighting behind each word in a comment, so the next false positive has a place to go. |
| `tools/measure/tool-surface.mjs` (new this row) | kept | The surface figure used to live only in a budget test's assertions, so a note could not re-take it. Counts the same four parts as the test; the two must be kept in step. |
| `tools/measure/callwindow-probe.mjs` (new this row) | narrow into the counter | It prints the calls around one call number, which is how a quoted sighting is checked. It is a second file doing what the counter already knows: fold it into `session-scan.mjs` as an option instead. |
| the shell pointer in `workbench.ts` | widened by row 2.2 | Its answer now says the whole line did not run and lists what was lost. A refusal costs only the run that already made the mistake, so the surface did not move. |
| `edit` (harness tool) | rework of habit, not of tool | Five of the eight wasted moves in the last-80 window were the harness sending an `edit` back: an anchor typed from memory, an expired read record, a two-part submit. |
| `codemode` for the door calls | rework of habit | Three closed rows needed their evidence repaired afterwards, because text meant for a file was assembled inside a script string and a substitution marker went through verbatim. |
| `ask_user_question` | kept | The archive decision was asked once, with the consequence in the option text, and answered in one tap. It was not left in prose at the end of a report. |
| `vcc_recall`, `symbol_search`, `project_report` | not reached in this run | The row record carried the file paths, so navigation was not needed; nothing to change from that. |

## Findings that transfer: the act, not this project's name for it

Each line names an act that repeats in any project of this shape, the tool or rule that would carry it, and the
number a later review re-measures.

1. **A retry counted as a wrong move.** The act: an agent edits a file whose text it read earlier, the harness
   sends the call back, and the session counter books it next to genuine failures. Today the counter prints
   these under `tool reported an error`; the same transcript holds 5 of 8 wasted moves in the last-80 window of
   that kind. Where it sits: `tools/measure/session-scan.mjs`, one more named class. What it improves: a run
   that re-anchors is not punished, and the real failures stop being diluted. Checked by: the same transcript
   printing a line `sent back by the harness: N in the session, M in the window` apart from real errors - today
   M = 5, and no such line exists.
2. **A throwaway script to read one line of the record.** The act: an agent needs to see the calls around one
   numbered event, and writes a new file to print them. This run wrote one such file and used it twice. Where it
   sits: an option on the counter that already walks the record. What it improves: one call, no new file, and the
   reading stays covered by the tests the counter has. Checked by: the sighting quote re-taken with one command
   that names the call number; today it costs a separate script with no test.
3. **Text meant for a file assembled inside a script string.** The act: an agent builds a note, a commit message
   or a report as part of the code that submits it, and a marker (`${'$'}`-style) lands in the artifact. Three
   closed rows needed their evidence repaired afterwards (two in one commit, one in another), and the machine's
   own rule 6 already forbids the shape - it was written for quoting, not for substitution. Where it sits: a
   guard next to the existing shell pointer in the repository's extension, refusing an argument that carries an
   unresolved marker before it reaches a file. What it improves: the artifact a later reader trusts is the one
   that was written. Checked by: 0 closed rows whose evidence holds a marker (today: 3 needed repair), and one
   journal line per refusal.
4. **A fixture written from memory passes before anything is fixed.** The act: an agent writes a test for a
   detector of text shapes using invented wording, and the test goes green against the un-fixed instrument.
   This run met it twice in one row: the first two fixtures passed vacuously, and only the phrase copied out of
   the measured document went red for the right reason. Where it sits: the artifact-writing skill's guidance for
   a Verify line, plus the row's own `notes` (which is where the row record already carries traps). What it
   improves: a red run that names the real defect is what makes a closed row guardable. Checked by: in the next
   detector row, the red run printing the document path the fixture was copied from; today: 2 of 3 first
   fixtures vacuous.
5. **A check that reads the project's unfinished work dies when the work finishes.** The act: a test asks the
   repository's own work files for something that only exists while work is open. This run met it once: the day
   the last row closed, a live check answered `at least one row was read out of a real checklist` because it
   filtered for open rows only. Where it sits: a line in the machine's rules file. What it improves: a finished
   change stops breaking the reader that was written to check it. Checked by: 0 such deaths per closed change
   (today: 1, fixed in the same run by reading the finished change whole).

## Sentences this run would add to the rules file

Both are cheap, both come from a sighting in this run, and neither is about this repository's names:

- A check that reads the project's own work files may not require the work to be unfinished: read the finished
  artifact whole, or say the work is done and pass.
- Text that will land in a file is a value, not part of the script that submits it - including a substitution
  marker, which the rule today describes only as a quoting hazard.

One more belongs to the OpenSpec skill rather than to the rules file: a row that fixes a shape-detector names in
its Verify line the document the failing fixture is copied from, so a vacuous fixture is visible in the red run.
