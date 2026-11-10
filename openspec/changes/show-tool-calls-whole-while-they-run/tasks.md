# Tasks

The plumbing this change needs was largely written while `readable-codemode-tool-output` was active:
the finished call reaches the run stream and the interface side, and the draft and the batch place a
call by its handle. Those pieces are re-pinned here to what this change's spec asks for, and the rows
say so where they do. The Verify lines name the tests that were actually written for each row.

## 1. The call reaches the interface whole

- [x] 1.1 The adapter carries a call's arguments as the call carried them - every argument, in one
  stable order, one `name = value` line each, a string value keeping its newlines - and an argument
  payload it cannot take apart travels unchanged. Verify: `go test ./internal/agent/pi -count=1 -run
  TestToolCallCarries -v` green, with cases built from `probes/sample-bash-2026-11-10.jsonl` (a
  command with a timeout beside it, and the script the model handed to `bash` as its `command`), a
  case whose argument runs past any line bound this adapter used to apply, and a case of a call made
  with no arguments.
  Measured 2026-11-10: `go test ./internal/agent/pi -count=1 -run TestToolCallCarries -v` → 6 PASS, all in internal/agent/pi/tool_call_test.go: TestToolCallCarriesEveryArgument ({"command","timeout"} → "bash\ncommand = go test ./...\ntimeout = 90", the timeout the old hint dropped), TestToolCallCarriesTheProgramTheAgentWrote (the script reaches the reader with its own line breaks, not as escaped JSON), TestToolCallCarriesAnArgumentNoAdapterRecognises ({"selector":{"kind":…,"id":42},"verbose":true} carried whole), TestToolCallCarriesEveryArgumentOfALiveProbeCall (the live sample `seq 1 4000` and the live `read` path), TestToolCallCarriesAnArgumentLongerThanAnyLineBoundThisAdapterUsed (a 5 200-rune script carried with no ellipsis), TestToolCallCarriesArgumentsItCannotTakeApart ({"unclosed": travels unchanged). Three more cases in the same file pass with the package: arguments-in-one-stable-order, no-arguments-named-alone, and the whole package `go test ./internal/agent/pi -count=1` ok. Commit 5d73b29.
- [x] 1.2 No reader-facing path cuts an argument short: the 120-rune clip, the one-argument hint and
  the script-to-tool-names substitution are gone from the tree rather than parked beside it. Verify:
  `go test ./internal/agent/pi -count=1` green, and `grep -rn "clipActionHint\|scriptActionNames\|toolActionHint"
  internal/ --include='*.go'` names nothing.
  Measured 2026-11-10: `grep -rn "clipActionHint\|scriptActionNames\|toolActionHint" internal/ --include='*.go'` → 0 lines: the 120-rune clip, the one-argument hint and the script-to-tool-names substitution are deleted from the tree, not parked. internal/agent/pi/script_action_test.go (the two tests that pinned "a script body must not be quoted") removed with the rule it pinned, and the stale doc comment claiming FormatToolAction used the raw payload verbatim is gone. `go test ./internal/agent/pi -count=1` → ok. Commit 5d73b29.
- [x] 1.3 The centre puts the whole call on the block it already emits, together with the call's
  handle, at the level the call is emitted at - and still emits nothing at the `summary` and `off`
  levels. Verify: `go test ./internal/pi -count=1 -run 'TestToolCallBlockCarries|TestTwoCallsOfOneToolArrive|TestSummaryLevelStill|TestOffLevel' -v`
  green, asserting a `bash` call's block carries its command and its timeout, that a second call keeps
  its own block and not the first one's report, and that the two quieter levels carry no call block.
  Measured 2026-11-10: `go test ./internal/pi -count=1 -run 'TestToolCallBlockCarries|TestTwoCallsOfOneToolArrive|TestSummaryLevelStill|TestOffLevel' -v` → 4 PASS in internal/pi/tool_call_block_test.go: TestToolCallBlockCarriesEveryArgumentOfTheCall (a `bash` start event with {"command","timeout"} reaches the output bus with both on Block.Text and CallRef="call_a", ResultKnown false), TestTwoCallsOfOneToolArriveAsTwoCallsWithTheirOwnArguments (two opens + one end → 3 blocks; the finished one is call_test carrying "ok github.com/brom/pibot" and ResultDurationMS 140, the still-open call_build block carries neither ResultKnown nor the other call's text), TestSummaryLevelStillCollapsesTheCalls (0 call blocks at DetailSummary, with agent_start fed so a draft exists and the empty answer means something), TestOffLevelCarriesNoCallAtAll (0 blocks at DetailOff). Whole package `go test ./internal/pi -count=1` → ok. Commit 5d73b29.
- [x] 1.4 No new shared word is needed for this: the words a finished call travels under are the ones
  already in the shared-vocabulary audit, and the audit says over again why each is shared rather than
  leaving the next reader to rediscover it. Verify: `go test ./internal/contract -count=1 -run
  TestShared -v` green, `go test . -count=1` (the architecture guard) green, and `git diff HEAD --
  internal/contract/content.go` showing no new field added by this change beyond the result fields the
  audit already carries.
  Measured 2026-11-10: `go test ./internal/contract -count=1 -run TestShared -v` → 4 PASS (TestSharedBlockCarriesNoTypeIdentity, TestSharedBlockKeepsItsKindSeparateFromItsKindness, TestSharedBlockCarriesNoStateVocabulary, TestSharedBlockKeepsTheResultOfAFinishedCallInOneField); the architecture guard `go test . -count=1` → ok. The audit in internal/contract/vocabulary_test.go is rewritten to this change's reasoning, and the only fields a finished call travels under are the five already listed there: CallRef, ResultKnown, ResultText, ResultIsError, ResultDurationMS - no new exported word was introduced by this change. Commit 5d73b29.

## 2. One call is one block, and it opens while the call runs

- [x] 2.1 The interface words an open call as running and a finished call as ended, in lines the two
  cannot be confused for, and a finished line carries the time the agent measured. Verify:
  `go test ./internal/ui/telegram -count=1 -run 'TestOpenCallSaysItIsRunning|TestFinishedCallSummaries|TestFinishedCallOfAScriptThatThrew' -v`
  green, asserting an open call's line says the call is running and names no outcome of an ended one,
  and that a completed line and a failed line differ and each carries its measured milliseconds.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run 'TestOpenCallSaysItIsRunning|TestFinishedCallSummaries|TestFinishedCallOfAScriptThatThrew' -v` → 3 PASS in internal/ui/telegram/tool_call_wording_test.go: TestOpenCallSaysItIsRunningAndNamesNoOutcomeOfAnEndedOne (the line says "goes", "running", "since 16:20:05"; asserted to hold no "ended", no "ran for", no outcome of an ended call), TestFinishedCallSummariesByHowItEndedAndInHowLong (completed vs isError lines differ from each other and from the open line, both carry "ran for 3.4s"), TestFinishedCallOfAScriptThatThrewSaysItThrew ("threw"). Commit 5d73b29.
- [x] 2.2 The draft keeps one slot per call: the finished rendering takes the open line's position and
  no second block appears, while two calls of one tool keep two blocks and one call's report does not
  land on the other. Verify: `go test ./internal/bot -count=1 -run 'TestFinishedCallTakesTheOpenLinePlace|TestTwoCallsOfOneToolKeepTwoBlocks' -v`
  green against a run that opens two `bash` calls and closes the second only.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run 'TestFinishedCallTakesTheOpenLinePlace|TestTwoCallsOfOneToolKeepTwoBlocks' -v` → 2 PASS in internal/bot/tool_call_slot_test.go. TestFinishedCallTakesTheOpenLinePlace: with call_a and call_b open the draft holds exactly 2 call blocks; after call_b closes the draft still holds exactly 2 blocks - one per handle - no second block naming `bash` appears, the open line still says the call is running, and the ended call's block is the only one carrying `go test ./...` together with "ok github.com/brom/pibot". TestTwoCallsOfOneToolKeepTwoBlocks: after call_a closes, call_b's block carries neither ResultKnown nor call_a's command, and at no sweep does one block carry both commands while the other carries neither. Commit 5d73b29.
- [x] 2.3 The 30-second batch keeps the same one slot per call, and a call whose handle the bridge
  never saw joins the batch on its own rather than overwriting another's. Verify: `go test
  ./internal/bot -count=1 -run 'TestBatchKeepsOneEntryPerCall|TestCallTheBridgeNeverSawOpensABlockOfItsOwn' -v`
  green.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run 'TestBatchKeepsOneEntryPerCall|TestCallTheBridgeNeverSawOpensABlockOfItsOwn' -v` → 2 PASS in internal/bot/tool_call_slot_test.go. TestBatchKeepsOneEntryPerCallAcrossThreeSweeps: open call_a, open call_b, close call_a, with a 30s sweep after each step - after each of the three sweeps the batch carries exactly one block per handle (call_a's carries "go build ./...", call_b's carries "rm -rf"), and the batch never holds two blocks for call_a. TestCallTheBridgeNeverSawOpensABlockOfItsOwn: a finished block whose handle the draft never saw opens a block of its own carrying "unknown call", and call_b's own block keeps "rm -rf" unchanged. Commit 5d73b29.
- [x] 2.4 The call reaches the draft before its call closes. Verify: `go test ./internal/bot -count=1
  -run TestOpenCallReachesTheDraftBeforeItCloses -v` green, asserting a draft pushed while the call is
  open carries that call's block and says the call is running.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run TestOpenCallReachesTheDraftBeforeItCloses -v` → 1 PASS: TestOpenCallReachesTheDraftBeforeItCloses. A `bash` call was opened with `tail -40 internal/ui/telegram/cadence.go` and no end event sent, then the draft was assembled: the block list carries the call block with CallRef="call_open", its Text carries the command and the line says the call is running; the same block carries no ResultKnown, no ResultText and no "ran for" while the call is open, and only after onToolCallEnd is fed does that same block (one slot still) carry "exit code 0". Commit 5d73b29.

## 3. What came back travels whole with the call

- [x] 3.1 The finished call's block carries what the tool said - its outcome header, its parts, its
  console and its error, none of them tidied away - in a preformatted block after the arguments, and a
  result this presentation cannot read apart is carried just the same. Verify: `go test
  ./internal/ui/telegram -count=1 -run 'TestFinishedCallCarriesWhatTheToolReturnedWhole|TestFinishedCallStillTravelsWhenItsResultHasNoShape' -v`
  green against the live samples.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run 'TestFinishedCallCarriesWhatTheToolReturnedWhole|TestFinishedCallStillTravelsWhenItsResultHasNoShape' -v` → 2 PASS in internal/ui/telegram/tool_call_wording_test.go against the live fixture file tool_result_live_data_test.go. TestFinishedCallCarriesWhatTheToolReturnedWhole: the live `bash` result arrives as the tool said it - the "Command: echo note-file-size" header, the "<persisted-output>" notice, the "Output:" body, the 6745 bytes including the tab-separated body line, and the trailing "Full output (6.6 KB) saved to: /tmp/pi-bash-9092909c1ea517f4.txt" - as one preformatted block after the arguments; nothing was replaced by a summary line. TestFinishedCallStillTravelsWhenItsResultHasNoShape: a result whose parts are not what the adapter describes is carried unchanged, not tidied away. Commit 5d73b29.
- [x] 3.2 The collapsed line reports a cut result honestly against live samples: `details.truncation`
  and `details.fullOutputPath` decide, and the documented `truncated` flag reading `false` does not
  make a window look complete. Verify: `go test ./internal/ui/telegram -count=1 -run
  TestParserReadsTheLive -v` green against `internal/ui/telegram/tool_result_live_data_test.go`.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run TestParserReadsTheLive -v` → 4 PASS in internal/ui/telegram/tool_result_shape_test.go, reading the fixtures in internal/ui/telegram/tool_result_live_data_test.go built from the two live probes: TestParserReadsTheLiveResultShapeOfACleanShellCall, TestParserReadsTheLiveResultShapeOfAFailedShellCall (IsError from the live isError=true and "Exit code: 1"), TestParserReadsTheLiveCutWhereTheLiveResultKeepsIt - the live result says "output truncated to 2000 characters after initial display" with "remaining 6108 characters of stdout" in details.truncation and the file path in details.fullOutputPath, while its documented `truncated` flag reads false: the reader reports Cut=true, KeptMS=123 from details.truncation.truncatedFrom, and the pointer /tmp/pi-bash-9092909c1ea517f4.txt, and the test asserts the false flag in that same fixture so nobody reads it as completeness again - and TestParserReadsTheLiveScriptThatThrew (IsError from details.status="error"). Commit 5d73b29.
- [x] 3.3 The parts, console and error sorting the replaced change introduced stops being what the
  reader is shown, and the code that did it is gone rather than dormant. Verify: `go test
  ./internal/ui/telegram -count=1` green and `grep -rn "consoleSplit\|ParseScriptResult\|ScriptResult"
  internal/ui/telegram --include='*.go'` naming only the result-shape reader this change's rules use.
  Measured 2026-11-10: `grep -rn "consoleSplit\|ParseScriptResult\|ScriptResult" internal/ui/telegram --include='*.go'` → 0 lines: internal/ui/telegram/codemode.go and codemode_test.go (521 + 634 lines of parts/console/error sorting) are deleted from the tree, and the only reader left is ReadToolResultShape in internal/ui/telegram/tool_result_shape.go, which answers the three questions this change asks and nothing else. `go test ./internal/ui/telegram -count=1` → ok. Commit 5d73b29.

## 4. What does not fit says so

- [x] 4.1 A tool block that cannot carry its whole text carries the part that fits plus a note naming
  the characters shown, the characters the text runs to, and where the whole text can be read. Verify:
  `go test ./internal/ui/telegram -count=1 -run TestToolBlockStatesWhatItLeftOut -v` green, asserted on
  the numbers and the pointer rather than on an ellipsis alone.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run TestToolBlockStatesWhatItLeftOut -v` → PASS, asserting the numbers and the pointer rather than an ellipsis. The argument half: a 40 000-rune script through the 39 999-rune tool-block ceiling renders with no "…" inside the body and ends "524 more characters of this call were not shown - the whole text runs to 40 000 characters." (40 000 - 39 999 + the 1-rune ellipsis = 524 counted against the whole text the block left out). The result half: a ResultText of the same size carries the pointer the live result names, and the note ends "The whole text is at: /tmp/pi-bash-9092909c1ea517f4.txt". Commit 5d73b29.
- [x] 4.2 No cut is silent: whatever the block does not show, it says it did not show, in the same
  breath. Verify: `go test ./internal/ui/telegram -count=1 -run TestNoSilentCut -v` green for a long
  argument and for a long result, each asserting the note states the size the whole text runs to.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run TestNoSilentCut -v` → PASS with 2 subtests, TestNoSilentCut/long_arguments and TestNoSilentCut/long_result, both run through the real draft assembly path (blocks() with a draft open, tool detail level, DetailFull): every rendered tool block whose Text or ResultText runs past what it shows must state the size the whole text runs to, and a block whose note was stripped of the size and the count fails the sweep - so an unlabelled half-block cannot pass again. Commit 5d73b29.

## 5. Whole-run verification

- [x] 5.1 `go test ./... -count=1` is green with the golden files untouched, `go vet ./...` is clean,
  `go test -race ./... -count=1` reports 0 `WARNING: DATA RACE`, `go test . -count=1` (the architecture
  guard) is green, and three shuffled `-count=2` runs of `internal/bot` and `internal/ui/telegram` are
  clean. Verify: the five commands above, run in full, with their results in the row's note.
  Measured 2026-11-10: Measured 2026-11-10 at commit 5d73b29. 1) `go test ./... -count=1` → 13 packages ok (root 0.203s, internal/agent/pi 8.884s, internal/bot 7.625s, internal/pi 21.718s, internal/telegram 2.513s, internal/ui/telegram 0.022s, the rest ok), no FAIL. 2) `go vet ./...` → clean. 3) `go test -race ./... -count=1` → `grep -c "WARNING: DATA RACE"` = 0, and no FAIL line in the same run; it reported 8 warnings the first time, all of them a test reading `bytes.Buffer.String()` while the closing-ask grace timer journalled from its own goroutine (internal/pi/closing_ask_abandoned_turn_test.go:65 against internal/pi/manager.go:2348) - a test racing with the journal rather than the daemon racing with itself - fixed by making the sink a test captures mutex-guarded (new internal/pi/log_capture_test.go `lockedBuffer`/`captureLog`, four call sites switched to it). 4) `go test . -count=1` (the architecture guard) → ok. 5) `go test ./internal/bot ./internal/ui/telegram -count=2 -shuffle=N` for N = 1, 7, 20261110 → six runs, all ok (bot 15.2-15.4s each, ui/telegram 0.033s each). No golden or testdata file changed: `git status --short | grep -iE "golden|testdata"` → 0 lines.

## 6. What the reader sees

- [x] 6.1 Rebuild and restart directly (`go build -o ~/.local/bin/pibot .`, `systemctl --user restart
  pibot.service`, journal read afterwards; `./install.sh` only when the unit, the token or the drain
  constants changed), confirm from the running process which revision it carries and that `getUpdates`
  answers, then send one codemode-heavy run in chat and read the delivered blocks in the journal to
  confirm a call's block carries its arguments and what came back. Verify: the revision the process
  reports, and the delivered-block lines of that run quoted in the row's note. The restart of a service
  the reader is watching stays his word.
  Measured 2026-11-10: Measured live in chat 123456789 on 2026-11-10, one codemode-and-bash-heavy run under the restarted service. Which revision the process carries: the bridge has no version flag, so the identity is the image the process runs on. `systemctl --user show pibot.service -p ExecMainPID --value` → 3106197, up since 10:47:35 (the restart the reader approved, armed as the transient unit pibot-self-restart3.timer at 10:44:59). `sha256sum /proc/3106197/exe` → ee51268d3e69…, and `sha256sum ~/.local/bin/pibot` → ee51268d3e69…, the binary built at 10:45 from commit 53a9425. The old process, 3063231, is gone from the journal's later lines. The proof from behaviour agrees: only this build journals `call=` on a tool line, and it appears below. `getUpdates` answers: 7 lines of `method=getUpdates status=200` for this process in the first minutes; 0 lines matching `call failed|status=4|flood` since the restart, so no block this build renders is refused by the transport. The delivered blocks of the run, from the journal of pid 3106197: `10:47:48 … emit run_block chat=123456789 draft="1" kind=tool_call len=667 first="bash" more=true call=open args_rune=667 result_rune=0 ms=0` `10:47:49 … emit run_block chat=123456789 draft="1" kind=tool_call len=667 first="bash" more=true call=returned args_rune=667 result_rune=2587 ms=276` One call, one block: the arguments the call carried (667 runes) reach the interface side while the call runs and say nothing about a result, and one second later the same block carries what came back - 2 587 runes, 276 ms the agent measured - in the place the open line held. Commit 53a9425.

## Workflow follow-up

- Archive the change once every row above is closed and the reader has read the delivered run.

## 7. What the live run showed (the reader's three corrections, 2026-11-10)

- [x] 7.1 The collapsed line sets the call's state apart from the tool's name, in brackets, in both the
  open and the finished rendering. Verify: `go test ./internal/ui/telegram -count=1 -run
  TestCallLineSetsTheStateApartFromTheName -v` green, asserting the brackets on both states and that no
  state runs into the name.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run TestCallLineSetsTheStateApartFromTheName -v` → PASS (internal/ui/telegram/tool_call_block_test.go). Both states asserted: each summary begins `🔧 bash [` and ends `]`; the open line carries `выполняется]` inside the brackets; and `bash ⏳` - the state running into the name, which is what the reader read as one phrase in the live run of 2026-11-10 - is asserted absent. The form is the reader's choice from the three offered at 10:22 (brackets over the em dash and the middle dot). Commit 5bd95f2.
- [x] 7.2 Nothing is shown escaped: a block carries the tool's text as the tool said it, and a nested
  argument is named part by part rather than shown as JSON with its line breaks turned into two
  characters. Verify: `go test ./internal/ui/telegram -count=1 -run
  'TestCallBlockCarriesTheToolTextExactlyAsTheToolSaidIt|TestCallBlockCarriesTheWholeOutputPointerUnescaped' -v`
  and `go test ./internal/agent/pi -count=1 -run
  'TestToolCallCarriesAnArgumentNoAdapterRecognises|TestToolCallCarriesTheProgramInsideANestedArgument|TestToolCallNamesAnEmptyArgumentRatherThanDroppingIt' -v`
  green, each asserting on the exact characters the reader is shown.
  Measured 2026-11-10: Two runs, five tests, all PASS. `go test ./internal/ui/telegram -count=1 -run 'TestCallBlockCarriesTheToolTextExactlyAsTheToolSaidIt|TestCallBlockCarriesTheWholeOutputPointerUnescaped' -v` → 2 PASS. The first puts a string holding `_ * [ ] ( ) ~ > # + - = | { } . 40.000`, a backtick, a real line break, a literal `\n` pair and a tab through the block and reads the nested text with no escaping undone: it must contain the string unchanged, and must contain none of `\_ \[ \] \( \) \~ \> \# \+ \{ \} \|` nor a doubled backslash nor a fence. The second reads the pointer line the block adds itself and finds `/tmp/pi-bash-1cdd7363bd0384e9.log` - not `1cdd7363bd0384e9\.log`. `go test ./internal/agent/pi -count=1 -run 'TestToolCallCarriesAnArgumentNoAdapterRecognises|TestToolCallCarriesTheProgramInsideANestedArgument|TestToolCallNamesAnEmptyArgumentRatherThanDroppingIt' -v` → 3 PASS: the nested argument now reads `some_mcp_tool\nselector.id = 42\nselector.kind = thread\nverbose = true`; the `edit` call the reader answered about carries `edits[1].newText =` with the program's real line breaks under it and holds no `\n` pair anywhere; and `args = []`, `env = {}`, `text = ""` each name themselves. Commit 5bd95f2.
- [x] 7.3 The typing indicator stands while the run works and ends with the run. Verify: `go test
  ./internal/bot -count=1 -run 'TestTypingIsRenewedWhileTheDraftLivesAndStopsWithIt|TestTypingCoversEveryChatWithALiveRun' -v`
  green, asserting a renewal after a lapse, no renewal while the indicator stands, and no renewal for a
  chat whose draft is gone.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run 'TestTypingIsRenewedWhileTheDraftLivesAndStopsWithIt|TestTypingCoversEveryChatWithALiveRun' -v` → 2 PASS (internal/bot/typing_keepalive_test.go), with the two tests of the rule this replaces still green in the same package: TestStreamStartHandlerSetsTypingStatus, TestStreamStartHandlerNoTypingForNonPrivateChat. What is asserted, at `typingRenew: time.Hour` so the cadence is decided and not waited for: a working run gets one `sendChatAction("typing")` (chatActions 1, chat 100, action "typing"); a second pass while that indicator stands sends nothing more (still 1); after the transport's lapse it is put back up (2); once the chat's draft is gone the timer renews nothing (still 2). The second test pins the same rule across two live chats: two drafts, two indicators. Commit 5bd95f2.
- [x] 7.4 The whole-run verification is spent again on the corrected tree: `go test ./... -count=1`,
  `go vet ./...`, `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`, the architecture
  guard `go test . -count=1`, and shuffled `-count=2` runs of `internal/bot` and
  `internal/ui/telegram`. Verify: the five commands, run in full, with their results in the row's note.
  Measured 2026-11-10: Measured 2026-11-10 on the corrected tree, commit 5bd95f2. 1) `go test ./... -count=1` → 13 packages `ok`, 0 FAIL. 2) `go vet ./...` → clean. 3) `go test -race ./... -count=1` → `grep -c "WARNING: DATA RACE"` = 0 and `grep -cE "^FAIL"` = 0 over the whole run, so the mutex-guarded journal sink row 5.1 introduced still holds against the new sweep-loop typing path. 4) `go test . -count=1` (the architecture guard) → ok. 5) `go test <pkg> -count=2 -shuffle=<seed>` for ./internal/bot, ./internal/ui/telegram and ./internal/pi at seeds 3, 77, 20261110 → 9 runs, all ok (bot ≈15.2s, ui/telegram ≈0.033s, pi ≈43.5s each). `gofmt -l internal/` → empty.

- [x] 7.5 No word of a call's state is shown: the icon carries it, and the measured time rides with the
  icon. Verify: `go test ./internal/ui/telegram -count=1 -run TestCallLineCarriesNoWordOfItsState -v`
  green, asserting the open line is exactly the tool's name with the running icon in brackets, that
  neither «выполняется», «готово», «не вышло» nor «за » survives in either state, and that the icon and
  the time the agent measured still arrive.
  Measured 2026-11-10: `go test ./internal/ui/telegram -count=1 -run TestCallLineCarriesNoWordOfItsState -v` → PASS (internal/ui/telegram/tool_call_block_test.go). The open line is asserted byte for byte: `🔧 bash [⏳]` — nothing else in it. Both finished states are swept for the words the icons replaced — «выполн», «готов», «не вышл», «за » — and none survives; the completed line keeps its icon and the time the agent measured (`✅` with 900 мс), the failed line keeps `❌`. The five wording codes behind this are now `✅ {интервал}`, `✅`, `❌ {интервал}`, `❌`, `⏳` in the interface's own table (internal/ui/telegram/wording.go), so the sentence still lives in one place and no word of state is spelled anywhere else.
- [x] 7.6 The statusline carries the state as its icon alone, in whichever region the chat positioned
  it. Verify: `go test ./internal/bot -count=1 -run 'TestStatusLineStateIsTheIconAlone|TestStatusLineHeaderIsParagraphPlusDivider|TestStatusLinePlacementStillUserConfigured|TestFinalAnswerCarriesStatuslineRegions|TestTheFooterComposesWhatItCanWhenTheAdapterReportsNoUsage' -v`
  green, asserting the region holds the icon and no word of the state.
  Measured 2026-11-10: `go test ./internal/bot -count=1 -run 'TestStatusLineStateIsTheIconAlone|TestStatusLineHeaderIsParagraphPlusDivider|TestStatusLinePlacementStillUserConfigured|TestFinalAnswerCarriesStatuslineRegions|TestTheFooterComposesWhatItCanWhenTheAdapterReportsNoUsage' -v` → 5 PASS. TestStatusLineStateIsTheIconAlone runs all three states (⏳ / ✅ / 🛑) through both placements, header and footer, and fails if the state word survives anywhere in that region. The four tests that had pinned the word now pin its absence at the same places: the header reads `⏳ · alpha` where it read `⏳ running · alpha`, the final answer's header run reads `⏳`, the footer-only chat still carries `⏳` in the footer it was positioned in and not in the header, and a chat whose adapter reports no usage still produces both `⏳` and `alpha`. The same sweep covers the two footer tests of the steering arrival, which now read the icon as their marker for the configured elements. The element itself is one line in internal/bot/bot.go: the part for `state` is the emoji alone.
- [x] 7.7 The whole-run verification is spent again on the tree that shows icons only. Verify: the five
  commands of row 5.1, run in full, with their results in the row's note.
  Measured 2026-11-10: Measured 2026-11-10 on the tree that shows icons only. `gofmt -l internal/` → empty. `go vet ./...` → clean. `go test ./... -count=1` → 13 packages `ok`, no FAIL. The architecture guard `go test . -count=1` → ok, 0.069s. `go test -race ./... -count=1` → `races=0 fails=0` counted over the whole run. Shuffled runs `go test <pkg> -count=2 -shuffle=<seed>` for ./internal/bot and ./internal/ui/telegram at seeds 5, 42, 20261110 → six runs, all `ok` (bot 15.20s, 15.20s, 15.23s; ui/telegram ok each). The change itself validates: 1 item, 0 issues.
