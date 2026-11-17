# Tasks

## 1. The record says who set the goal state

- [x] 1.1 The goal entry carries the hand that set it and the moment it was set.
  Verify: `go test ./internal/openspec/ -run TestAGoalStateCarriesTheHandThatSetIt` is red first with a compile
  failure against the record shape as it stands, which holds the state, its reason and its holder but no setter;
  green once a state set by `openspec_work` carries both, and a cleared state leaves its trail in the record.
  Measured 2026-11-17: Measured 2026-11-17. Red first exactly as the criterion names it: go test ./internal/openspec/ -run TestAGoalStateCarriesTheHandThatSetIt failed to build at workstate_test.go:293 with "alpha.Goal.SetBy undefined (type openspec.Goal has no field or method SetBy)", plus SetAt undefined and "alpha.GoalTrail undefined (type openspec.Change has no field or method GoalTrail)" - the record held state, reason and holder and no setter. Green once the record decoded them: "--- PASS: TestAGoalStateCarriesTheHandThatSetIt", "ok github.com/brom/pibot/internal/openspec 0.003s", and a record written before the hand existed reads back with SetBy/SetAt empty and no trail rather than an invented hand. The state openspec_work sets carries both: the wiring test was red with the hand empty - {"state":"blocked","reason":"the transport is not merged","at":"2026-11-17","set_at":"2026-11-17T04:33:46Z","set_by":"","holder":"test-session","history":[]} - and now names set_by "agent" and a moment to the second (^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$), with the replaced state left in the record as a trail entry carrying its state, reason, hand and moment. The writer in the core was red first too, at "the hand that set the state is written": actual undefined, expected "agent". 256 of 256 extension tests pass, go test ./internal/... ok, commit b71d5bd.
- [x] 1.2 The work door's answer quotes the setter and the moment for a blocked or paused goal.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` red first, because today's answer names the
  reason and nothing else; the test asserts one answer for an agent-set block and one for a reader-set pause, and
  each carries its setter and its moment.
  Measured 2026-11-17: Red first, twice, both naming what today's text leaves out. In the core: node --test tools/agent-extensions/openspec-core.test.js failed with "TypeError: core.goalLine is not a function" - no answer had a speaker for the goal, each composed its own line with state, reason and holder. In the door's text: workbench.wiring.test.mjs failed at "the next answer names the hand that set the state: next task in speak-change - 1/4 (25%) closed, 3 open of 4", where the goal line as it stood quoted the state and the reason only. Green with one goalLine in the core speaking the line and the four places that had composed their own handing it over: the answer reads "goal: blocked - the transport is not merged (set by agent on 2026-11-17T04:33:46Z), held by session test-session", next/state/ready all quote it, and a record written before the hand existed says so in words instead of inventing one - "set by a hand this record does not name on 2026-11-15 (the day the record holds, no second)", so the day it does know is still quoted and an age is not read out of a stamp that cannot carry one. openspec-core.test.js 77 of 77 pass, workbench.wiring.test.mjs 102 of 102, the whole extension set 258 of 258. The reader's status line is left to row 4.1, which asks for it beside the work answer. Commit fff3021.

## 2. A reader's message carries the row that is next

- [x] 2.1 A message in a conversation with an active goal and open rows carries that row and its context.
  Verify: `go test ./internal/manager/ -run TestAReadersMessageCarriesTheRowThatIsNext` red first with an empty
  carry against the code as measured, where only the boundary between runs carries a row; the test reads the number,
  the Verify line whole and the attached files and notes out of the prompt the run receives.
  Measured 2026-11-17: Red first twice, both in the words the criterion asks for. Build red against the seam as measured: go test ./internal/manager/ -run TestAReadersMessageCarriesTheRowThatIsNext failed to compile with "reader_carry_test.go:25:4: unknown field Next in struct literal of type struct{Name string; Closed int; ...}" and "undefined: WorkRow" - the seam carried the counts, the goal and the holder, and no row at all. Then the empty-carry red, measured by taking the carry back out of the sender's door with the anchor read from manager.go itself: "--- FAIL: TestAReadersMessageCarriesTheRowThatIsNext ... the prompt the run received does not carry \"row 1.2\"; the run received: fix the port binding", and the same sentence for the title, the Verify line, the file and the note. Green with the seam carrying the row (WorkRow: number, title, Verify line, files, notes) and CarryText speaking it in front of the reader's sentence: the run receives "change: alpha-change - 1/4 (25%) closed, 3 open.", "the task to work now is row 1.2: 1.2 Bind the port the reader chose", the Verify line as one sentence, "files: internal/manager/manager.go, internal/manager/chatwork.go", "notes: one carry per run, or the session reads the same row twice", and the reader's own words last, once: strings.Count(got,"row 1.2") == 1, so the carry is not doubled with the boundary push. A tapped command keeps its leading slash and is met with no carry at all. go test ./internal/manager/ -run TestAReadersMessageCarriesTheRowThatIsNext ok, go build ./... clean, go test ./internal/... with no failures, gofmt clean, commit d84227c.
- [x] 2.2 The carry survives a run whose process died.
  Verify: the same command, a second test, red first: the fixture ends the previous run by the death of its process
  (the shape measured at 20:39:08 and 20:50:44 in the live journal) rather than by its boundary, and the message's
  run still carries the row.
  Measured 2026-11-17: The second test named by the criterion is TestTheCarrySurvivesARunWhoseProcessDied in the same command. The fixture ends the previous run by the death of its process, not by its boundary: the session is left Status "running" with a run in flight and m.onProcessExit(s) is the only event - the shape the live journal of pibot.service wrote at 20:39:08 and 20:50:44 on 2026-11-16 (`onProcessExit ... detached=false status="running"`), with no boundary or settle event for that run at all. The message the reader then writes reaches a host the death raised, and its prompt carries row 1.2, the Verify line whole, the attached file and note, and "3 open", with his own words last and the row named once. STATED PLAINLY because the criterion asked for a red this row did not produce: go test ./internal/manager/ -run TestTheCarrySurvivesARunWhoseProcessDied was ok on its first run - 0.012s - the carry reads the work state at the moment the prompt leaves the centre, so it was never a thing the dead run held, and row 2.1 had already closed the gap. The red this test is guarded by was measured by removing the carry from the sender's door with the anchor read from manager.go itself: "--- FAIL: TestTheCarrySurvivesARunWhoseProcessDied ... the run the dead host raised does not carry \"row 1.2\"; it received: and use the port I chose", same for the Verify line, the file and the note; then the anchor was put back and the run answered ok 0.012s. The reader's direction of 2026-11-17 (move the reasoning into the extension) makes this bridge-side composition temporary: the guarantee is to be re-homed at before_agent_start in the extension, and the Go test rewritten to assert the reader's prompt arrives as his own words alone. go test ./internal/manager/ ok 17.058s for the whole package, commit 8225c56.
- [x] 2.3 A message with nothing open carries nothing, and a stopped run is not begun again.
  Verify: the same command, two further tests, red first against an unconditional carry: every row closed adds no
  row, and a run the reader stopped is not resumed by his next message.
  Measured 2026-11-17: Red measured the way the criterion words it: against an unconditional carry. With the open-rows half of the gate taken out of chatwork.go - the anchor read from that file at line 102, and the measurement refusing outright if the guard were not where it was read from - the first of the two further tests went red in these words: "--- FAIL: TestAReadersMessageCarriesTheRowThatIsNextWithNothingOpenCarriesNothing ... a change with every row closed carries the reader's message alone, and no row is offered; it received: the task to work now is row 4.1: 4.1 A row the seam should not have offered / Verify: a stale row / To close the row when it is measured: openspec_row_close { change: \"alpha-change\", row: \"4.1\", ... }". The fixture deliberately lets the seam hand over a row for a change whose four rows are all closed, because the gate is the open rows and a row that arrives by mistake must not become a task. Green with the gate as written: the run receives "the work is done, write the summary" and nothing else, and a seam that names no open row (a nil next row) is met the same way - "ship it" alone. STATED PLAINLY about the second test: TestAReadersMessageCarriesTheRowThatIsNextDoesNotReopenARunTheReaderStopped was ok on its first run and stayed ok under that mutation. It is the guard this row's own note asked for - the answer the existing requirement already writes, kept byte for byte: after the reader's stop press (m.Abort) and the agent's answer to it (agent_end with stopReason "aborted"), the chat's running mark comes down, no prompt leaves the centre for 400 ms without a sentence from him, and exactly two runs exist in all: the one his first message opened and the one his next opened, the latter carrying row 1.2 while the former's text is sent once. It would catch a further prompt leaving the centre with no message from the reader, and a chat left marked running behind a run he stopped. go test ./internal/manager/ -run TestAReadersMessageCarriesTheRowThatIsNext -count=1 ok 0.438s with the three tests, go test ./internal/... with no FAIL line, gofmt clean, commit d414163.

## 3. His word clears a block the agent named

- [ ] 3.1 A goal the agent set blocked returns to active on the reader's message, quoting its reason.
  Verify: `go test ./internal/manager/ -run TestTheReadersWordClearsAGoalTheAgentSet` red first, because the state
  stands unchanged today; the test asserts the state after the message is active, that the answer quotes the reason
  the agent wrote, and that the row the goal waited on is offered again with its context.
- [ ] 3.2 A pause the reader chose, and a block in his hands, survive his words.
  Verify: the same command with two further tests, red first against a clearing that ignores the setter: a reader-set
  pause stays paused, and a row blocked with the reader's hands named stays blocked with those hands named in the
  answer.

## 4. The reader can see which block is which

- [ ] 4.1 The status line and the work answer name whose hands a goal state is in.
  Verify: `go test ./internal/ui/telegram/ -run TestAGoalBlockSaysWhoseHandsSetIt` red first, because the status
  wording carries the state and its reason with no setter; the test reads the rendered line for an agent-set block
  and a reader-set pause and asserts the two lines differ in words the reader can act on.
- [ ] 4.2 One live reading of both halves, measured in this project.
  Verify: a measurement, not a test: with a change holding open rows, one agent-set block is cleared by the reader's
  own message and the session record for that run shows the next row carried with its context; the evidence quotes
  the message, the goal state before and after with their setters, and the row that came back.

## 5. The boundary that pushes is heard when it decides

- [ ] 5.1 The pushing names its decision at every boundary, including the one that decides nothing.
  Verify: a measurement, not a test: with one line added at the entry of the `agent_before_settle` handler in
  `tools/agent-extensions/workbench.ts` (before its guards), the journal carries an `openspec-work-loop:` line naming
  the decision taken at each boundary of a run whose project holds a change with open rows. Measured today without
  that line: a three-hour window of exactly such a session answers 2 matches for the string `openspec-work-loop`, both
  of them that session's own thinking quoted inside `run_block` lines, and no decision line at all.
- [ ] 5.2 The change a session holds survives the death of the host that held it.
  Verify: `go test ./internal/openspec/ -run TestTheHeldChangeSurvivesTheDeathOfItsHost` red first against the
  in-memory value the boundary reads today; and after one accepted self-restart, the boundary answer names the change
  the record holds active instead of saying no change is held, with the window reading quoted in the note.
- [ ] 5.3 A run whose change holds open rows and an active goal is followed by one further turn, measured live.
  Verify: a measurement, not a test: one reading of the journal window after a run ends shows
  `openspec-work-loop: ...; one further turn asked for` beside the row the pushed turn was handed; the evidence quotes
  the line, the row number it carried, and the seconds between the boundary and the pushed turn's first line.
- [ ] 5.4 The boundary a run ends on is named, not assumed: which of pi's two settle events reaches this extension.
  Verify: a measurement, not a test: with the extension logging at `agent_end` and at `agent_before_settle` for the
  same run, one reading of the journal window says which of the two arrives for the pid of a bridge-driven turn; the
  evidence quotes both lines with their stamps and says whether pi delivered the actionable boundary or the run ended
  as aborted, which is where the fix belongs - pi's docs say an aborted run goes `agent_end` to `agent_settled` and
  skips the boundary.

## 6. The goal is repeated where a session can hear it

- [ ] 6.1 A run that begins in a project with an active goal is handed the goal, its age and the row it is on, even when it is not the session's first run.
  Verify: `node --test tools/agent-extensions/workbench.wiring.test.mjs` red first, because `workBriefing` answers once per session (`work.briefedFor`) and its text names the change and its counts without the goal, its age or the row: the test drives two runs in one project whose record holds an active goal, and asserts the second run is handed a reminder carrying the row number, the closed share and the age of the goal in hours.
- [ ] 6.2 The reminder names the age of the goal and offers the two controls that rest it.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` red first, because the goal text in the answers carries state, reason and holder with no age and no way out: the test asserts that the reminder line names hours since the goal was set, and quotes both `openspec_work { action: "goal", state: "paused" }` and `openspec_work { action: "goal", state: "active" }` as the ways to rest and resume the work.
- [ ] 6.3 A run that ended without touching the change is met with the goal again on the next run, and the journal says which runs were met.
  Verify: a measurement, not a test: with the reminder logged where a run is met (`before_agent_start`), one reading of the journal window shows one reminder line per run whose previous turn made no OpenSpec door call, and the count of those lines equals the number of runs met; the evidence quotes the line, its stamp, and the count read.
- [ ] 6.4 The reader's status line says which goal is active, on which row it stands, and how long it has stood there.
  Verify: `go test ./internal/ui/telegram/ -run TestTheStatusLineSaysTheGoalItsRowAndItsAge` red first, because the status wording today carries change names, row counts and the goal state with its reason but no age and no row pointer: the test renders the line for a change whose goal is stamped two hours in the past and asserts the age, the open row number and the closed share all appear in it.

## 7. A report to the reader is an explicit interruption, or it is not an end


- [ ] 7.1 There is one call that interrupts the work on purpose: it names the reason, and it is what lets a turn end with prose.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` red first, because the goal states today are active, blocked and paused with no word for an interruption made to speak to the reader: the test asserts the new state answers with the reason quoted, the row it leaves open and the moment it was set, and that the same call refused without a reason writes nothing.
- [ ] 7.2 An interruption claimed without a reason, and a pause the agent chose without one, are refused: the work keeps its active goal.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` red first against a state change that accepts an empty reason: the test asserts an interruption with no reason returns a refusal that names the `reason` argument, that the record is left byte-for-byte as it was, and that the same refusal answers for a `paused` set by an agent with no reason.
- [ ] 7.3 A run that ends with prose and no interruption does not rest the work: the record marks it as left unfinished, the goal stays active, and the next run is told which rows are open.
  Verify: `go test ./internal/manager/ -run TestARunThatEndsWithoutAnInterruptionLeavesTheGoalActive` red first, because a finished run today leaves the goal and the record untouched: the test reads the record after such a run and asserts the goal is still active, that the run is marked as ending without an interruption with its stamp, and that the next run's prompt names the open row numbers with their Verify lines.
- [ ] 7.4 An interruption the agent declared is readable by the reader: the status line and the work answer say the work was interrupted on purpose, quote his reason, and name the row it resumes on.
  Verify: `go test ./internal/ui/telegram/ -run TestAnInterruptionReadsDifferentlyFromAPause` red first, because the status wording renders the three goal states without an interruption state: the test renders the line for an agent's interruption and for a reader's pause and asserts the two read differently, the reason is quoted in both, and the open row number appears only with the interruption.