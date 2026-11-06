# Tasks: user_ask asks the reader a question the wrapper can carry

## 1. Measure how such a file reaches the process the daemon starts

- [ ] 1.1 Start the real launch line (pi --mode rpc, this project as cwd) and ask it get_commands; record
  the 17 commands and their sources, so the ask tool absence is on record.
  - Verify: the capture is stored under internal/bot/testdata/ and its command count is quoted in the report.
- [ ] 1.2 Write one throwaway extension file that registers one tool calling ctx.ui.select, and load it by
  each of the three documented paths in turn: the reader global extensions directory, the project
  .pi/extensions directory, and the -e flag on the launch line.
  - Verify: the report names, for each path, whether the tool appeared in get_commands and whether the
    dialog arrived over the RPC as an extension UI request the bridge could carry.
- [ ] 1.3 Put the three readings to the reader as one question and take his tap as the choice.
  - Verify: the question id and the stored answer are quoted from the journal, and the chosen path is named
    in this change own file.

## 2. Write the extension

- [ ] 2.1 Write the one file under user-ask/: one registered tool, the question and its options in the
  schema, the dialog call in the body, and nothing else.
  - Verify: the file reads in one screen, and grep over it answers no file write, no timer, no session entry.
- [ ] 2.2 Put the transport limits in code and the asking style in the skill: fewer than two options, an
  empty question and a missing description are refused by the tool, one-question-per-call and the rest stay
  prose.
  - Verify: the tool description text states what it refuses, and the ask-the-master skill still carries the
    style rules unchanged.
- [ ] 2.3 Live check: ask one question through the tool in a real chat and take the answer with a tap.
  - Verify: the report quotes the question message id, the callback the tap produced, and the answer the run
    resumed with.

## 3. Take the wrapper side from the protocol

- [ ] 3.1 Read ui_prompt_start and ui_prompt_end from the agent stream and mark the chat as
  waiting-for-reader while a dialog is open.
  - Verify: a Go test over recorded harness events shows the state opening on a prompt start of kind select,
    staying open through a nested prompt start, and closing on the matching end.
- [ ] 3.2 Show the waiting state where the running state is shown today, with the question title.
  - Verify: the live check shows the status line naming the open question while it is open, and clearing
    when it is answered.

## 4. Gate and report

- [ ] 4.1 Run the whole gate.
  - Verify: gofmt -l silent, go vet ./... silent, go build ./... green, go test ./... green,
    openspec validate --all --strict green.
- [ ] 4.2 Report: the three load readings, the chosen one and why, the live round trip with its ids, and one
  line saying this is the single extension this repository carries.
  - Verify: the report names the load path with the measurement behind it, and quotes the message id of the
    live question from the journal.
