# Tasks

## 1. The record says who set the goal state

- [ ] 1.1 The goal entry carries the hand that set it and the moment it was set.
  Verify: `go test ./internal/openspec/ -run TestAGoalStateCarriesTheHandThatSetIt` is red first with a compile
  failure against the record shape as it stands, which holds the state, its reason and its holder but no setter;
  green once a state set by `openspec_work` carries both, and a cleared state leaves its trail in the record.
- [ ] 1.2 The work door's answer quotes the setter and the moment for a blocked or paused goal.
  Verify: `node --test tools/agent-extensions/openspec-core.test.js` red first, because today's answer names the
  reason and nothing else; the test asserts one answer for an agent-set block and one for a reader-set pause, and
  each carries its setter and its moment.

## 2. A reader's message carries the row that is next

- [ ] 2.1 A message in a conversation with an active goal and open rows carries that row and its context.
  Verify: `go test ./internal/manager/ -run TestAReadersMessageCarriesTheRowThatIsNext` red first with an empty
  carry against the code as measured, where only the boundary between runs carries a row; the test reads the number,
  the Verify line whole and the attached files and notes out of the prompt the run receives.
- [ ] 2.2 The carry survives a run whose process died.
  Verify: the same command, a second test, red first: the fixture ends the previous run by the death of its process
  (the shape measured at 20:39:08 and 20:50:44 in the live journal) rather than by its boundary, and the message's
  run still carries the row.
- [ ] 2.3 A message with nothing open carries nothing, and a stopped run is not begun again.
  Verify: the same command, two further tests, red first against an unconditional carry: every row closed adds no
  row, and a run the reader stopped is not resumed by his next message.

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
