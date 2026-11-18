# Tasks

## 1. The turn-boundary correction

- [x] 1.1 A codemode-only run that writes a whole tool call as text is corrected at the turn boundary: the extension appends a machine-authored message naming the script form and asks pi for one continuation
  Verify: `node --test tools/agent-extensions/written-call-boundary.test.mjs` answers fail 1 while no such handler is registered, the printed failure naming the missing `custom_message` entry and `continue: true`; the same file answers fail 0 once the handler exists, and its not-codemode-only fixture asserts no entries and no continuation asked.
  Measured 2026-11-18: Red first, at the commit the change starts from (5f6d7b0) with only the new test file added: `node --test tools/agent-extensions/written-call-boundary.test.mjs` answered tests 2, pass 1, fail 1, and the failure printed in its own words: "AssertionError [ERR_ASSERTION]: nothing asked this run for one more provider request after it wrote the whole call as text; the boundary was handed: []" - no handler was registered, which is the reason the row names. The not-codemode-only test passed in that same run, because a host reporting codemode.mode off had nothing proposed at that boundary and today's code proposes nothing either; that test is kept as the guard the Verify line asks for. Green after the handler exists (commit efb5ca0): `node --test tools/agent-extensions/written-call-boundary.test.mjs` answers tests 2, pass 2, fail 0. The boundary now returns one `custom_message` entry (customType `written-call-correction`, `display: false`) whose content names the form `tools.write({ ... })` and says the call was written as text, together with `continue: true`. The two guards the row's Verify line asks for are the second test of that file: the fixture hands the same whole-markup event to a host whose `getSettings()` reports `codemode.mode: "off"`, and asserts `proposed.length === 0` - no entries and no continuation. The trigger is the bridge's own whole-message rule, reimplemented in TypeScript from `harnessCallIsWhole`/`harnessCallStripTags` in internal/ui/telegram/bot.go and the name pattern from internal/contract/run_ending.go, so a message that quotes markup inside prose is not corrected. Wider suites: `node --test tools/agent-extensions/` answers 320 tests, 320 passed, 0 failed; `node --test tools/` answers 414 tests, 414 passed, 0 failed. Nothing in the Go tree was touched by this row.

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
