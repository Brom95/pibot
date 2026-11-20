# Tasks

## 1. The installer separates the units before any door moves

- [x] 1.1 The installer declares two extensions and names what each ships; `user-ask` leaves the known set
  Verify: Test in `tools/agent-extensions/installer.test.mjs` (new case, run red first against the current known list: it fails with the refusal naming `user-ask` as a known extension and no `pibot-integration`), then green: `bash tools/agent-extensions/install.sh --list` prints exactly `workbench` and `pibot-integration`.
  Measured 2026-11-20: Red first, against 8c25350 with only the new case written: `node --test tools/agent-extensions/installer.test.mjs --test-name-pattern '1.1' --test-reporter=tap` printed 1 failed | 14 passed (15), the failure `AssertionError [ERR_ASSERTION]: --list names the units this repository ships: workbench / user-ask` with actual [ 'user-ask', 'workbench' ] against expected [ 'pibot-integration', 'workbench' ]. Green: the same file whole prints 15 pass, 0 fail, including the case that the bridge unit lands as pibot-integration/index.ts + openspec-core.js + journal-core.js and that `--extension=user-ask` is refused by name. `bash tools/agent-extensions/install.sh --list` now prints exactly: workbench, pibot-integration.

- [x] 1.2 The installer retires an extension directory it installed and no longer declares, and leaves one it did not write
  Verify: New case in `tools/agent-extensions/installer.test.mjs`: an installed `user-ask/` written by the installer in an earlier run is removed by a later run and its lines leave `.pibot-installed`; a directory carrying bytes the installer never wrote is left and named. Run red first (no such removal today - the run leaves the directory and the check says nothing).
  Measured 2026-11-20: Red first: `node --test tools/agent-extensions/installer.test.mjs --test-name-pattern '1.2'` printed the failure «AssertionError [ERR_ASSERTION]: the retirement is said, with the path: … agent extensions: 0 installed, 0 updated, 6 unchanged -> /tmp/pibot-ext-dest-ZLMfG/extensions» - the run said nothing about the standing user-ask unit. Fixture correction along the way: the refusal sub-case first wrote a record line that hashed the bytes on disk, so it matched them and the file was retired rather than refused; the line now hashes the shipped source (recordSourceLine). Green: the file whole prints 16 pass, 0 fail - the unit this installer wrote and no longer declares is retired (one line naming the path, its two record lines dropped, the directory gone, and a later --check prints «agent extensions check: 6 same, 0 differ, 0 missing»), a directory no record line names is left and named («left alone, not installed by this tool: somebody-else/index.ts (1 code file(s) here pi reads as an extension of its own)»), and bytes the record never left are refused with a diff unless --force. The summary line now reads «0 installed, 0 updated, 6 unchanged, 1 retired».

## 2. The bridge-facing doors move into their own extension

- [ ] 2.1 `pibot-integration` registers the question door, the host-restart door and the journal door, and the workbench stops registering them
  Verify: `tools/agent-extensions/pibot-integration.wiring.test.mjs` (new): the cases moved out of `workbench.wiring.test.mjs` for those three doors pass there; a case in `workbench.wiring.test.mjs` asserts `buildTools` returns no `restart_own_host` and `activate()` registers no `ask_user_question`. Both files run red first: `node --test tools/agent-extensions/` fails with the new file missing and with the moved names still in the workbench's set.

- [ ] 2.2 The statement a run writes about its own ending is written by `pibot-integration`, and its entry type stays one spelling in both languages
  Verify: `pibot-integration.wiring.test.mjs`: a case asserts the appended custom entry carries the type string read out of `internal/agent/pi/run_ending_statement.go` rather than a remembered copy (red first: the new extension appends nothing); `go test ./internal/agent/pi/ -run 'EndingStatement|TurnEnding'` keeps passing unchanged against `8c25350`.

## 3. A run orders the next session (the agent side)

- [ ] 3.1 A run can ask for the next session of its conversation: the door measures its ask and says whose act carries it out
  Verify: Case in `pibot-integration.wiring.test.mjs` naming the door and its refusal of an empty command; run red first it fails with the door not registered at all (`no such tool`), then green with the answer naming the bridge as the actor and the moment as after the run ends.

- [ ] 3.2 The ask is armed at the call and written at the run's ending as one entry in the agent's own record
  Verify: Case in `pibot-integration.wiring.test.mjs`: after a run that asked, exactly one custom entry of the hand-off type stands in the record, carrying command, reason and moment, appended after that run's messages; red first the entry is absent. The row also states the ask stands only once the run reaches its ending.

- [ ] 3.3 The hand-off entry's type is pinned between the extension that writes it and the adapter that reads it
  Verify: A case in `pibot-integration.wiring.test.mjs` reads the constant out of `internal/agent/pi/` and asserts the bytes match, mirroring the harness-tag case; run red first against the tree where the Go constant does not exist yet - it fails naming the missing Go name.

- [ ] 3.4 One session arms the order once: a second ask names the command already standing
  Verify: Case in `pibot-integration.wiring.test.mjs`: the second call is refused naming the first command; red first both calls are accepted.

## 4. The bridge reads the order and carries it out

- [ ] 4.1 The adapter reads a run's order for a next session out of the record the agent keeps, in the abstraction's words
  Verify: New Go test in `internal/agent/pi/` naming the record tail and the order's fields; run red first it fails to compile with the question undefined on `agent.SessionRecords` (`unknown field HandoffAsk` or the method missing), then green with the record-holds-one answer and its moment read from either stamp shape.

- [ ] 4.2 The centre ends that conversation's host and raises a fresh process, and the conversation is left on a session that is new
  Verify: Go test in `internal/manager/` with the fake harness of `agent_ports_fixture_test.go`: revives counted once, the command handed over as a prompt, the bound session reported after the act differing from the one that ordered it; run red first it fails on the absent act (no revive, no prompt).

- [ ] 4.3 The command reaches that session as a prompt the bridge writes, named with the bridge's own tag
  Verify: Go tests in `internal/agent/pi/`: the frame for the new purpose carries the command whole and begins with `agent.HarnessPromptTag`, and `TestEveryPromptThisBridgeWritesNamesItself` covers it; run red first the frame fails with the purpose unknown to the adapter.

- [ ] 4.4 One order ends one host, and a chain of orders stands under a window the refusal names
  Verify: Go tests in `internal/manager/`: the same entry read twice opens one session only; an order inside a standing window is refused with the window, its age and the control named; run red first both are accepted. `PIBOT_HANDOFF_WINDOW_MS` is read as an argument of the act, so the test moves a clock rather than sleeping.

- [ ] 4.5 A bridge restart between the order and the act does not lose the order
  Verify: Go test in `internal/manager/`: a fresh centre over the same store, asked at the conversation's wake-up, finds the standing order from the record and carries it out once; run red first it answers that nothing is owed.

## 5. The conversation is told what became of the order

- [ ] 5.1 The centre reports what became of an order: one kind for the session opened, one for the refusal
  Verify: Go test in `internal/manager/` asserting the two report kinds reach the conversation door (red first: no such kind, the test does not compile), and `go build ./...` keeps the contract vocabulary guard passing.

- [ ] 5.2 The chat reads one line for each of those two facts, in the interface's own words
  Verify: Go test in `internal/ui/telegram/` pinning the two sentences and refusing an unworded report kind; run red first the report reaches the chat with no words of its own.

## 6. The surface says what it now is

- [ ] 6.1 The run-start message counts the doors of both extensions, read from the installers' own record
  Verify: Case in `tools/agent-extensions/mode-notice-catalog.test.mjs` where the registered set carries a door installed under a second extension directory: red first it answers that door as uncounted and prints the counts of one directory only, then green with the door counted and its catalog line present.

- [ ] 6.2 The standing rules say where a tool goes once two extensions stand, and the workbench extension is named as the umbrella
  Verify: The standing-text checks in `tools/agent-extensions/tool-surface-budget.test.mjs` pass with the reworded rule 3, and the row's evidence quotes the measured character count of the composed standing text against the bound the test states.

- [ ] 6.3 The surface reading that counts this repository's doors reads the set from both extensions
  Verify: Measurement, not a test: `node tools/agent-measure/tool-surface.mjs` over this machine's current install prints the door set, and the evidence quotes its count of this repository's doors before and after the split (expected: the same names, now drawn from two extension directories).

- [ ] 6.4 The documents name the writer they describe: ARCHITECTURE.md and the `agent-host-restart` purpose line
  Verify: Measurement, not a test: the evidence quotes the ARCHITECTURE.md sentence naming the file that appends the run-ending entry (with its line number read from the file it names) and the purpose line of `openspec/specs/agent-host-restart/spec.md` once it says what a run may now order.

## Workflow follow-up

- Archive the change on the reader's named word, after every row is closed with its measured evidence.
- Offer the reader the session analysis the standing rules ask for, once the archive stands.
