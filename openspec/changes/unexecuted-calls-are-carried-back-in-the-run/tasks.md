# Tasks

## 1. The turn-boundary correction

- [ ] 1.1 A codemode-only run that writes a whole tool call as text is corrected at the turn boundary: the extension appends a machine-authored message naming the script form and asks pi for one continuation
  Verify: `node --test tools/agent-extensions/written-call-boundary.test.mjs` answers fail 1 while no such handler is registered, the printed failure naming the missing `custom_message` entry and `continue: true`; the same file answers fail 0 once the handler exists, and its not-codemode-only fixture asserts no entries and no continuation asked.

- [ ] 1.2 A name that no script of this session declares is corrected without inventing a form, the way commit `1ac0616` mended the bridge's ask
  Verify: the same file answers fail 1 before the rule exists; after it, the message handed for `tools_code_mode` contains `searchTools`, `describeTool` and `ALL_TOOLS` and no `tools.code_mode(`, and the test reads `internal/agent/pi/protocol.go` and fails if the bridge's sentence for that name stops naming those three calls.

- [ ] 1.3 The correction is bounded: at most two continuations per run, never a second one for a name already corrected, counters reset when a run starts
  Verify: the same file answers fail 1 on a three-turn fixture that repeats one name if a third continuation is asked; after the guard it answers fail 0 with exactly two asked, and a fixture that starts a second run shows the counter reset.

- [ ] 1.4 Every correction leaves one line in the agent program's error output, so how many endings were repaired is read from the journal and not from a transcript
  Verify: the fixture's captured log answers fail 1 before the log call exists; after it one line matches `written-call-caught: turn=… name=tools_write form=tools.write({ … }) attempt=1`; `node --test tools/agent-extensions/` answers fail 0.

## 2. Reaching the machine, and the fallback that stays

- [ ] 2.1 A fresh process of this machine carries the handler: the extension copy is installed, and a fresh nested pi of this project is driven to answer with whole tool-call markup and nothing else
  Verify: `bash tools/agent-extensions/install.sh --check` reports the workbench copy identical to its source; the captured JSON stream of that fresh process holds a machine-authored `custom_message` entry naming the form and, after it, a tool call the run made through the script; the same process's error output carries one `written-call-caught:` line.

- [ ] 2.2 The fallback stays whole: the bridge's closing ask and the reader's line keep covering an ending the boundary did not repair
  Verify: `go test ./internal/agent/pi/ ./internal/ui/telegram/ -run 'Unexecuted|NotExecuted|Nested|Closing'` answers 0 fail, with both the ask sentence for whole markup and the reader's line asserted by name; these tests answer pass 0 before the extension lands and stay green after row 2.1, which is why this row names them guards rather than claiming a red-first run.

- [ ] 2.3 A run the boundary repaired sends the reader no line about an unexecuted call
  Verify: `go test ./internal/ui/telegram/ -run 'NotExecuted|WrittenAsAnswer'` answers 0 fail with a test asserting that a run whose final text is a plain answer sends neither `CallNotExecutedNotice` nor `CallWrittenAsAnswerNotice`, even when an earlier message of that run carried whole markup; the same test answers pass 0 today and stays green after row 2.1.

## Workflow follow-up

- Archive the change once the reader names it; the two added requirements ride the archive into `run-interruption`.
- Offer the session analysis after the archive, not before.
