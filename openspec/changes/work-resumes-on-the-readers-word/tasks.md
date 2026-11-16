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
