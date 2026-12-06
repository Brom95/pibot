# Tasks

Every row names the measurement that closes it. The runner is `go test ./internal/ui/telegram/` and, for the
whole tree, `go test ./...`; the extension's own assertions run under `node --test
tools/agent-extensions/*.wiring.test.mjs`. Rows whose measurement is a test are worked in that order: the test
is written, run, and read failing for the reason the Verify line expects - a sentence that still says «rows», a
figure that did not move, a code that does not exist yet - and only then is the code written that turns it
green; the note under the row names that first failure beside the sentence that closed it.

Nothing in these rows changes what is counted: the closed, open and total figures come from the checklist and
move nowhere. Only the word spoken beside them moves.

## 1. The sentences the reader is shown

- [x] 1.1 Does the footer's progress element say what it counts? The element that carries the share of a
  change's closed work names its figure as tasks: for 12 closed of 40 the text reads `12/40 tasks`.
  Verify: `TestTheProgressElementCountsTasks` asserts the footer element's text for a change with 12 closed of
  40 carries `12/40 tasks` and carries no word `row` anywhere in it.
  Measured 2026-11-16: Red first: TestTheProgressElementCountsTasks printed `the progress element reads "12/40 rows", want it to read 12/40 tasks` - the sentence in wording.go was "%d/%d rows". Green after: the same test asserts the mint point reads "12/40 tasks", and that the footer block of a delivered message carries "12/40 tasks" with no substring "row" anywhere in the line it is shown. Runner: go test ./internal/ui/telegram/ - ok; go test ./... - ok, whole suite including the architecture guards (2026-11-16).
- [x] 1.2 Does the `/status` answer count the same thing the same way? The answer about a project's work says
  `12 of 40 tasks closed (30%)`, and a change whose checklist holds no entries says that no tasks are written
  yet. Verify: `TestTheStatusAnswerCountsTasks` asserts both sentences, and asserts that neither of them
  contains the word `row`.
  Measured 2026-11-16: Red first: TestTheStatusAnswerCountsTasks printed `the work part of the status answer reads: Work stands on: status-line-names-its-count-as-tasks / 12 of 40 rows closed (30%) / want it to say 12 of 40 tasks closed (30%)`. Green after: the answer reads «12 of 40 tasks closed (30%)» and carries no substring "row"; a change whose checklist is not written yet is answered «No tasks written yet.», the sentence that was «No task rows written yet.». The pinned test that held the old word moved with the wording rather than being deleted: TestTheStatusAnswerNamesTheChangeItsRowsAndItsGoal asserted `strings.Contains(got, "row")` and is now TestTheStatusAnswerNamesTheChangeItsTasksAndItsGoal asserting `task`; and the quiet-project test at status_work_answer_test.go, which forbids a share appearing where no change is open, now forbids "tasks" where it forbade "rows". Runner: go test ./internal/ui/telegram/ - ok; go test ./... - ok, whole suite (2026-11-16).
- [x] 1.3 What does a goal that cannot go on say it waits on? The line naming the blocked entry of a change
  names it a task, with the number and the title the checklist holds it under. Verify:
  `TestABlockedGoalNamesTheTaskItWaitsOn` asserts the line reads `The task it waits on: 4.1 <title>` for a
  record whose blocked entry is 4.1, and asserts the sentence names no row.
  Measured 2026-11-16: Red first: TestABlockedGoalNamesTheTaskItWaitsOn printed `a goal that waits does not name a task:` followed by the answer it was given, whose last line read `The row it waits on: 4.1 What does the resolver owe before anything else?`. Green after: that line reads `The task it waits on: 4.1 What does the resolver owe before anything else?`, with the number and the title the checklist holds it under, and the test walks every line of the answer it asserts names no row. The goal's own reason text is the record's prose and travels as the record wrote it, which the test says out loud rather than rewriting. Runner: go test ./internal/ui/telegram/ - ok; go test ./... - ok, whole suite (2026-11-16).

## 2. The names behind the sentences

- [x] 2.1 Do the codes of those sentences still contradict the words they carry? The codes that carry a share
  of a checklist are renamed to what the reader is told, and the comments that explained them say tasks too.
  Verify: measurement, not a test - `grep -n 'Rows\|rows' internal/ui/telegram/wording.go` prints no line
  where a code or its comment names the checklist in the reader's hearing, and the count of such lines before
  and after the rename is quoted in the note.
  Measured 2026-11-16: Measurement, not a test - a grep read before and after. Before: `grep -n 'Rows\|rows' internal/ui/telegram/wording.go` printed 12 lines, among them the three codes that carry a share of the checklist and their comments: `StatusLineRowsProgress Code = "status-line-rows-progress"`, `StatusWorkRowsLine Code = "status-work-rows-line"`, `StatusGoalRowLine Code = "status-goal-row-line"`, and comments reading "the share of that change's task rows that are closed". After the rename the same grep prints 2 lines, and neither names the reader's checklist: line 38 and line 807 are comments citing another change's work by its row numbers ("Two rows", "rows 2.2 and 3.1 of name-what-a-refused-delivery-lost"). The codes are now StatusLineTasksProgress / StatusWorkTasksLine / StatusGoalTaskLine with the table ids status-line-tasks-progress, status-work-tasks-line, status-goal-task-line, and the completeness test that pins those id values by their strings - TestTheStatusWorkSentencesAreInTheWordingTableAndNotInTheRenderer - was moved with them, which is the read that shows the rename reached the table and not only the identifiers. Runner: go test ./... - ok, whole suite (2026-11-16).
- [x] 2.2 Does the answer the agent is handed count the same thing the reader is counted with? The status
  entry and the change answers built by the workbench extension speak of tasks. Verify: the wiring test
  `tools/agent-extensions/workbench.wiring.test.mjs` asserts the change line reads `<n> open of <total> tasks
  (<done> closed)` and the session's status entry line begins `tasks: `, with the old `rows:` wording named in
  the note as the failure seen first.
  Measured 2026-11-16: Red first: with the six assertions moved to the new word, `node --test tools/agent-extensions/workbench.wiring.test.mjs` failed 5 of 94, the first as `changes: every active change comes back with its open and closed row counts` and its reason `the counts come from the rows, not the CLI: alpha-change: 6 open of 23 rows (17 closed)`; the other four were `the active-change answer carries each change's own words about itself (7.2)`, `rows: the open rows arrive with their Verify lines`, `the rows answer carries a wrapped criterion whole (1.3)`, `a limited rows answer lists the rows it was asked for and keeps the whole counts (6.1)`, each shown with the same `23 rows` line. Green after: the two change-count lines of workbench.ts read `6 open of 23 tasks (17 closed)`; the session entry of openspec-core.js reads `tasks: 14/28 (50%) closed, 14 open of 28.` and its active and archived briefing lines read `- tasks: `; internal/openspec/workstate.go ShareText now says "no tasks" where it said "no rows" - and that method is measured to have no caller today (`grep -rn ShareText internal/ tools/agent-extensions/` prints only its own declaration), which is said here rather than left to look like a fixed path. A line of tasks.md stays a row in the code and in the artifacts: the word that moved is the word spoken to the reader and to the agent. Runners: node --test tools/agent-extensions/workbench.wiring.test.mjs - 94 tests, 0 fail; node --test tools/agent-extensions/openspec-core.test.js - 63 tests, 0 fail; go test ./... - ok, whole suite (2026-11-16).

## 3. The spec says what the code says

- [x] 3.1 Does the change validate, and do its two spec files quote the same sentences the code speaks?
  Verify: measurement, not a test - the strict validation answer for this change is quoted in the note, and
  `grep -rn 'rows' openspec/changes/status-line-names-its-count-as-tasks/specs/` prints the lines where the
  word is kept on purpose (a line of `tasks.md` as such) and none where a sentence shown to the reader is
  described.
  Measured 2026-11-16: Measurement, not a test. Validation: openspec_query ran `openspec validate status-line-names-its-count-as-tasks --type change --strict --json` and the CLI answered valid=true, issues=[], summary passed 1 of 1 (0 failed). Grep over the delta: `grep -rn 'rows' openspec/changes/status-line-names-its-count-as-tasks/specs/` prints 3 lines, and each keeps the word on purpose. One is `#### Scenario: The change the work stands on and how far its rows have come` in the message-footer-statusline delta, and its pair is the heading `A closed row moves the figure on the next message`: a MODIFIED requirement must copy the current spec's scenario headings unchanged, which this change learned from the CLI's own refusal earlier today - `ERROR message-footer-statusline/spec.md: MODIFIED "Statusline text reflects agent state and context" omits scenario(s) the current spec still has: "The change the work stands on and how far its rows have come", "A closed row moves the figure on the next message"` - the WHEN and THEN under both headings speak of tasks now. The other two lines are the ADDED requirement's own sentences, which state the rule by naming the word it refuses ("not as holding no rows"). The two spec files quote the sentences the code now speaks: `12/40 tasks`, `12 of 40 tasks closed (30%)`, `No tasks written yet.`, `The task it waits on:`. Runner: the strict validation answer above (2026-11-16).
