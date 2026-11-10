# Tasks

The plumbing this change needs was largely written while `readable-codemode-tool-output` was active:
the finished call reaches the run stream and the interface side, and the draft and the batch place a
call by its handle. Those pieces are re-pinned here to what this change's spec asks for, and the rows
say so where they do. The Verify lines name the tests that were actually written for each row.

## 1. The call reaches the interface whole

- [ ] 1.1 The adapter carries a call's arguments as the call carried them - every argument, in one
  stable order, one `name = value` line each, a string value keeping its newlines - and an argument
  payload it cannot take apart travels unchanged. Verify: `go test ./internal/agent/pi -count=1 -run
  TestToolCallCarries -v` green, with cases built from `probes/sample-bash-2026-11-10.jsonl` (a
  command with a timeout beside it, and the script the model handed to `bash` as its `command`), a
  case whose argument runs past any line bound this adapter used to apply, and a case of a call made
  with no arguments.
- [ ] 1.2 No reader-facing path cuts an argument short: the 120-rune clip, the one-argument hint and
  the script-to-tool-names substitution are gone from the tree rather than parked beside it. Verify:
  `go test ./internal/agent/pi -count=1` green, and `grep -rn "clipActionHint\|scriptActionNames\|toolActionHint"
  internal/ --include='*.go'` names nothing.
- [ ] 1.3 The centre puts the whole call on the block it already emits, together with the call's
  handle, at the level the call is emitted at - and still emits nothing at the `summary` and `off`
  levels. Verify: `go test ./internal/pi -count=1 -run 'TestToolCallBlockCarries|TestTwoCallsOfOneToolArrive|TestSummaryLevelStill|TestOffLevel' -v`
  green, asserting a `bash` call's block carries its command and its timeout, that a second call keeps
  its own block and not the first one's report, and that the two quieter levels carry no call block.
- [ ] 1.4 No new shared word is needed for this: the words a finished call travels under are the ones
  already in the shared-vocabulary audit, and the audit says over again why each is shared rather than
  leaving the next reader to rediscover it. Verify: `go test ./internal/contract -count=1 -run
  TestShared -v` green, `go test . -count=1` (the architecture guard) green, and `git diff HEAD --
  internal/contract/content.go` showing no new field added by this change beyond the result fields the
  audit already carries.

## 2. One call is one block, and it opens while the call runs

- [ ] 2.1 The interface words an open call as running and a finished call as ended, in lines the two
  cannot be confused for, and a finished line carries the time the agent measured. Verify:
  `go test ./internal/ui/telegram -count=1 -run 'TestOpenCallSaysItIsRunning|TestFinishedCallSummaries|TestFinishedCallOfAScriptThatThrew' -v`
  green, asserting an open call's line says the call is running and names no outcome of an ended one,
  and that a completed line and a failed line differ and each carries its measured milliseconds.
- [ ] 2.2 The draft keeps one slot per call: the finished rendering takes the open line's position and
  no second block appears, while two calls of one tool keep two blocks and one call's report does not
  land on the other. Verify: `go test ./internal/bot -count=1 -run 'TestFinishedCallTakesTheOpenLinePlace|TestTwoCallsOfOneToolKeepTwoBlocks' -v`
  green against a run that opens two `bash` calls and closes the second only.
- [ ] 2.3 The 30-second batch keeps the same one slot per call, and a call whose handle the bridge
  never saw joins the batch on its own rather than overwriting another's. Verify: `go test
  ./internal/bot -count=1 -run 'TestBatchKeepsOneEntryPerCall|TestCallTheBridgeNeverSawOpensABlockOfItsOwn' -v`
  green.
- [ ] 2.4 The call reaches the draft before its call closes. Verify: `go test ./internal/bot -count=1
  -run TestOpenCallReachesTheDraftBeforeItCloses -v` green, asserting a draft pushed while the call is
  open carries that call's block and says the call is running.

## 3. What came back travels whole with the call

- [ ] 3.1 The finished call's block carries what the tool said - its outcome header, its parts, its
  console and its error, none of them tidied away - in a preformatted block after the arguments, and a
  result this presentation cannot read apart is carried just the same. Verify: `go test
  ./internal/ui/telegram -count=1 -run 'TestFinishedCallCarriesWhatTheToolReturnedWhole|TestFinishedCallStillTravelsWhenItsResultHasNoShape' -v`
  green against the live samples.
- [ ] 3.2 The collapsed line reports a cut result honestly against live samples: `details.truncation`
  and `details.fullOutputPath` decide, and the documented `truncated` flag reading `false` does not
  make a window look complete. Verify: `go test ./internal/ui/telegram -count=1 -run
  TestParserReadsTheLive -v` green against `internal/ui/telegram/tool_result_live_data_test.go`.
- [ ] 3.3 The parts, console and error sorting the replaced change introduced stops being what the
  reader is shown, and the code that did it is gone rather than dormant. Verify: `go test
  ./internal/ui/telegram -count=1` green and `grep -rn "consoleSplit\|ParseScriptResult\|ScriptResult"
  internal/ui/telegram --include='*.go'` naming only the result-shape reader this change's rules use.

## 4. What does not fit says so

- [ ] 4.1 A tool block that cannot carry its whole text carries the part that fits plus a note naming
  the characters shown, the characters the text runs to, and where the whole text can be read. Verify:
  `go test ./internal/ui/telegram -count=1 -run TestToolBlockStatesWhatItLeftOut -v` green, asserted on
  the numbers and the pointer rather than on an ellipsis alone.
- [ ] 4.2 No cut is silent: whatever the block does not show, it says it did not show, in the same
  breath. Verify: `go test ./internal/ui/telegram -count=1 -run TestNoSilentCut -v` green for a long
  argument and for a long result, each asserting the note states the size the whole text runs to.

## 5. Whole-run verification

- [ ] 5.1 `go test ./... -count=1` is green with the golden files untouched, `go vet ./...` is clean,
  `go test -race ./... -count=1` reports 0 `WARNING: DATA RACE`, `go test . -count=1` (the architecture
  guard) is green, and three shuffled `-count=2` runs of `internal/bot` and `internal/ui/telegram` are
  clean. Verify: the five commands above, run in full, with their results in the row's note.

## 6. What the reader sees

- [ ] 6.1 Rebuild and restart directly (`go build -o ~/.local/bin/pibot .`, `systemctl --user restart
  pibot.service`, journal read afterwards; `./install.sh` only when the unit, the token or the drain
  constants changed), confirm from the running process which revision it carries and that `getUpdates`
  answers, then send one codemode-heavy run in chat and read the delivered blocks in the journal to
  confirm a call's block carries its arguments and what came back. Verify: the revision the process
  reports, and the delivered-block lines of that run quoted in the row's note. The restart of a service
  the reader is watching stays his word.

## Workflow follow-up

- Archive the change once every row above is closed and the reader has read the delivered run.
