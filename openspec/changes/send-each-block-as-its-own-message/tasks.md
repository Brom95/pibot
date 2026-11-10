# Tasks

The mechanism this change turns into the ordinary path already exists: `closeAndRestartDraft` closes a draft,
mints a new id and pushes a fresh draft, and it is what the mid-run answer path uses today. The pairing of a
tool call's two arrivals by its handle (`Draft.PlaceToolBlock`) and the per-chat settings store the statusline
toggle lives in are likewise already there. The rows below re-route delivery onto the existing mechanism, gate
the two windows, add one setting and one typing rule. The Verify lines name the tests written for each row.

## 1. The boundary that makes a message

- [x] 1.1 A block that cannot update what the live draft holds closes that draft and opens a new one for
  itself: the content the closed draft carried is delivered as a message sent without notification, the closed
  draft id is never pushed again, and a draft holding only the opening placeholder closes without any delivery.
  Verify: `go test ./internal/bot -count=1 -run TestABlockClosesTheDraftOfTheBlockBeforeIt -v` green, asserting
  from the transport stub the draft ids pushed, their order, the delivery that preceded each id change, and
  that no id was pushed after a newer id existed.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestABlockClosesTheDraftOfTheBlockBeforeIt -v -> 1 PASS. Reads the transport stub's draft pushes: the run's placeholder push, the first block's push, then a higher draft id, and asserts no push of the closed id after the newer one existed. The first block is what was delivered (one finalizeDraft with notify=false); the second block is found only in the new draft and never in the delivered message.
- [x] 1.2 Closing is lazy: a finished block with no successor leaves the draft open and delivers nothing, and
  the run's closing delivers the open draft's content before the notifying answer and leaves no draft tracked.
  Verify: `go test ./internal/bot -count=1 -run
  'TestAFinishedBlockClosesNothingUntil|TestFinaliseDeliversTheOpenDraft' -v` green.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestAFinishedBlockClosesNothingUntil|TestFinaliseDeliversTheOpenDraft|TestAPlaceholderDraftBecomesTheFirstBlocksMessage' -v -> 3 PASS. A finished block with no successor delivers nothing and opens no second draft (0 deliveries, 1 draft id). Finalise delivers the open draft silently, then the run's answer as its one notifying message, in that order, no interim message repeating the answer, and leaves b.drafts empty. The placeholder case: after the first boundary the live draft still carries the run's own draft id, 0 messages were delivered for it, and the first real block streams into the message the chat already shows.
- [x] 1.3 The mid-run answer path goes through the same door and no second door is built: the draft is closed
  mid-run in one place only, and the answer rules keep the tests they have. Verify: `go test ./internal/bot
  -count=1 -run 'TestMidRunAnswer|TestHeldAnswer|TestOnlyTheRunsFinal' -v` green, and the note names the diff
  hunks showing those tests' own expectations unchanged.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestMidRunAnswer|TestHeldAnswer|TestOnlyTheRunsFinal' -v -> 2 PASS, both files untouched. The draft now ends mid-run in one function, endDraftAndOpenNext (internal/bot/bot.go, commit 389c1b9): closeAndRestartDraft (the mid-run answer and the buffer window) and closeDraftForNextBlock (the block boundary) are one line over it each. The only hunks in the answer and buffer tests' files are additive - inWindowsCadence(b) with its comment at buffer_draft_test.go:27, harness_toolcall_test.go:66, markers_test.go:459 - no assertion changed.
- [x] 1.4 A call's result still replaces its open line in the same draft, and the call's message is closed by
  the block that follows the call, not by the result. Verify: `go test ./internal/bot ./internal/ui/telegram
  -count=1 -run 'TestToolCall|TestTwoCallsOfOneTool' -v` green, with the number of drafts pushed for one
  call-and-result pair asserted to be one.
  Measured 2026-11-10: go test ./internal/bot ./internal/ui/telegram -count=1 -run 'TestToolCall|TestTwoCallsOfOneTool|TestToolCallAndItsResultStayOneMessage' -v -> 2 PASS in internal/bot; the same run's ui/telegram half is 6 PASS for -run Tool. TestToolCallAndItsResultStayOneMessage asserts a call opened and the same handle reporting its result push exactly 1 draft id and deliver 0 messages, and that the block after the call is what closes it: 1 delivered message holding both 'echo probe' and 'probe output', 2 draft ids, the following block absent from that message.

## 2. The floor

- [x] 2.1 Two boundaries inside the floor are one boundary: a block arriving inside it joins the draft being
  streamed and is pushed at once rather than waiting. Verify: `go test ./internal/bot -count=1 -run
  TestBoundaryFloor -v` green with a clock the test passes, asserting the boundary just inside the floor, at it
  and just outside.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestBoundaryFloor -v -> 3 PASS (the parent and both edges, run by name 'inside the floor' and 'past the floor'). Just inside the floor: 0 deliveries, 1 draft id, both blocks in the one draft the reader watches. Just outside: 1 delivery, 2 draft ids. The margins are 20 ms on either side of tui.BoundaryFloor, the same distance from the same boundary, so the pair cannot be told apart by anything but the floor itself.
- [x] 2.2 The floor is one stated value carrying the transport fact it comes from, and the mode reads it from
  there. Verify: `grep -rn "boundaryFloor" internal/` naming the constant, its comment and its readers, quoted
  in the note.
  Measured 2026-11-10: grep -rn "BoundaryFloor" internal/ --include="*.go" | grep -v _test -> 4 lines, all in internal/ui/telegram/cadence.go: the constant's comment at lines 12-17 (Telegram's about one message per second per chat with bursts near twenty a minute, and the refusal that answers a faster boundary), const BoundaryFloor = time.Second at line 18, and its two readers - the boundary field's comment at line 120 and Draft.PastFloor at line 128, which the bridge asks with ds.PastFloor(time.Now()) in StreamUpdateHandler. No other figure for this pace is stated anywhere in internal/.

## 3. The two windows stop running in per-block cadence

- [x] 3.1 For a chat in per-block cadence nothing accumulates in the buffer window or in the batch accumulator,
  and the ticker sends neither for that chat. Verify: `go test ./internal/bot -count=1 -run
  TestPerBlockCadenceAccumulatesNothing -v` green, asserting both accumulators empty after a run of several
  blocks and no interim `sendRichMessage` delivery for that chat.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestPerBlockCadenceAccumulatesNothing -v -> 1 PASS. Six blocks with the live draft aged past the floor between each: the buffer window holds 0 blocks, the batch accumulator holds 0 blocks, and running emitBufferMessages and flushExpiredBatches with their windows backdated adds 0 deliveries on top of the count the boundaries had already made - the same block cannot reach the reader twice.
- [x] 3.2 A chat in window cadence behaves as it does today: the existing window and batch tests pass against it
  with their own expectations unchanged. Verify: `go test ./internal/bot -count=1 -run
  'TestBuffer|TestBatch|TestSlot|TestFlush|TestEmitBuffer' -v` green with window cadence selected, and the note
  names the diff hunks showing no changed assertion.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestBuffer|TestBatch|TestSlot|TestFlush|TestEmitBuffer' -v -> 5 PASS: the four window and batch tests that existed before this change, unchanged, plus TestBufferCadenceStillGathersBlocksIntoTheWindow, which selects window cadence through the chat's own door. Its measurement: 4 blocks with the draft aged past the floor between them deliver 0 boundary messages, run through exactly 1 draft id, gather into the window, and leave as one window message on the flush. The hunks in the older tests' files add only inWindowsCadence(b) and its comment (buffer_draft_test.go:27, harness_toolcall_test.go:66, markers_test.go:459); no assertion changed.
- [x] 3.3 A chat that switches cadence mid-run changes with its next block and keeps its run. Verify: `go test
  ./internal/bot -count=1 -run TestCadenceChangeAppliesFromNextBlock -v` green.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestCadenceChangeAppliesFromNextBlock -v -> 1 PASS. The chat streams in per-block cadence and delivers at the first boundary; the reader's tap writes windows into the same door the delivery path reads; the two blocks after the tap deliver nothing and the draft ids are unchanged by the tap itself, while the buffer window now holds blocks. The switch took effect with the next block, and the run kept its live draft and its ids.

## 4. The setting

- [x] 4.1 The cadence is stored per chat, defaults to per-block for a chat that never chose, and persists
  through the state file like the statusline toggle. Verify: `go test ./internal/bot -count=1 -run
  TestCadenceMode -v` green with the store round trip, the default for a chat that never chose, and the restore
  after a reload.
  Measured 2026-11-10: go test ./internal/manager -count=1 -run TestCadenceMode -v -> 3 PASS: the default for a chat that never chose and for a record that predates the setting; the cadences the centre holds are exactly the two the menu sends and the names it refuses are "", each-block, 30s, EVERYTHING, "windows "; and the StateStore round trip - a chat switched to windows reads back as windows for the process that reloads the document, a chat that chose nothing reads back as the default, and the statusline field is unmoved. go test ./internal/pi -count=1 -run TestCadenceMode -v -> 2 PASS: the seam answers CadenceDefault for a chat with no record, keeps the tap through both values, leaves another chat's default alone, and refuses every-ten-seconds naming the value without changing the chat. go test ./internal/bot -count=1 -run TestCadenceMode -v -> 3 PASS (parent plus 2 subtests): with no door at all, and with a door answering its own default, the bridge delivers exactly one message at the first boundary. The store round trip is proven in internal/manager, where the state document is the fact - mirroring centre_statusline_test.go for the statusline toggle - rather than in internal/bot as this row was worded; the bridge's own half sits in internal/bot under the same name.
- [x] 4.2 The chat detail menu carries the control, shows the cadence the chat holds, and applies the tap; the
  sentences are table rows and no word of them is spelled at the call site. Verify: `go test ./internal/bot
  -count=1 -run 'TestCadenceControl|TestDetailMenu' -v` green and `go test ./internal/ui/telegram -count=1 -run
  TestWording -v` green with the new codes carrying their sentences.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestCadenceControl|TestDetailMenuCarriesTheDeliveryControl|TestAValueNamingNoCadence' -v -> 4 PASS. The chat's detail menu carries a row reading 'Delivery >' with callback nav:action:cadence-menu, and its header names the cadence the chat holds. The submenu offers both cadences, the held one carrying the table's mark and the other unmarked, each callback carrying the value the tap writes. The tap arrives through HandleNavCallback, is stored in the same door the stream reads, and the menu sent again marks the new choice. A press naming no cadence stores nothing. go test ./internal/ui/telegram -count=1 -run 'TestWording|TestEveryDetailWordingCodeCarriesWords' -v -> 2 PASS: the five cadence codes (delivery-submenu, -label, -header, -each-block, -windows) are enumerated in the scan and every one answers a table sentence; no cadence word is spelled at a call site - the menu line, the button texts and the mark all come from tui.Sentence, tui.Marked and tui.CadenceMenu.
- [x] 4.3 Leaving the control by going back still sends valid Telegram MarkdownV2. Verify: `go test
  ./internal/bot -count=1 -run 'TestBackNavigation' -v` green with the cadence control's path covered.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestBackNavigation' -v -> 1 PASS (TestBackNavigationFromTheDeliveryControlSendsValidTelegramV2Text). The submenu leaves as parse mode MarkdownV2 with text equal to tui.ToTelegram(tui.CadenceMenu(tui.CadenceWindows)) - the table's sentence escaped once, and these sentences carry a dash and a comma, which are MarkdownV2 characters - carrying no double blank run and no NUL, and its back row carries nav:back:detail. That callback used to answer the start menu for every screen but projects; nav:back:detail now edits the tapped message into the chat's detail menu (editToDetailMenu, commit 389c1b9), which is what the statusline submenu's existing back row had been asking for all along.

## 5. Typing while the reader holds the answer

- [x] 5.1 The renewal loop puts no typing action for a chat that holds an unanswered question of its own run,
  and resumes when the answer arrives. Verify: `go test ./internal/bot -count=1 -run
  TestTypingStopsWhileTheReaderHoldsTheAnswer -v` green, counting the `sendChatAction` calls before the answer
  and after it.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestTypingStopsWhileTheReaderHoldsTheAnswer|TestAQuestionInOneChatLeavesAnotherChatAlone|TestTypingIsRenewedWhileTheDraftLives' -v -> 3 PASS, counting sendChatAction before and after the answer. With one question open on the chat and its indicator aged, a turn of keepTypingAlive puts 0 indicators up; after the answer is placed, the next turn puts exactly 1 up and it is that chat's. In the second test two chats are due and only the chat that is not being asked is renewed (1 action, and not the parked chat). The third test is the pre-existing renewal rule, unchanged: the pause costs the indicator nothing.
- [x] 5.2 The rule reads whether the chat holds an open question through the door the bot already uses to ask
  the centre about a chat, and no tool name of the agent's enters the typing path. Verify: `go test
  ./internal/bot -count=1 -run 'TestTypingRuleAsksTheCentre|TestVocabularyGuard' -v` green, and the note quotes
  `grep -rn "ask_user_question" internal/bot/` empty in the non-test typing path.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestTypingRuleAsksTheCentre|TestVocabularyGuard' -v -> 1 PASS (TestTypingRuleAsksTheCentreAndNamesNoTool): a turn of the renewal loop asks the centre's ledger OpenAnswerableQuestions for the chat - counted, 2 turns give 2 asks or more - and nothing else decides it. go test ./internal/contract -count=1 -run 'TestVocabularyGuard' -v -> 1 PASS. grep -rn "ask_user_question" internal/bot/ | grep -v _test -> 0 lines: no tool name of the agent's enters the typing path.

## 6. The live bridge

Two of these rows are facts about the installed process and can only be read from the machine that runs it.
Three were written to be measured in a live run, which would have meant asking the reader to press a stop
control mid-run, switch his chat's cadence twice, and wait for a run that asks a question. On 2026-11-10 he
refused that, and on the principle he is right: a fact the bridge can produce in front of a stand-in transport
belongs to a test, and a manual drill proves it once, to one person, on one morning. Those three rows are now
worded against tests that hold the same claims, with a clock the test moves. Rows 6.1 and 6.2 keep a live
measurement for the reason the reader's rule does not reach them: they are facts about the installed process,
and no stand-in answers for a machine.

- [x] 6.1 The live binary is the commit that carries this change, and that is answered in the form the
  architecture leg established: `go version -m ~/.local/bin/pibot` prints `vcs.revision=` and
  `vcs.modified=false`. Verify: the note quotes the printed revision equal to `git rev-parse --short HEAD` at
  build time, the install command, and `systemctl --user show pibot.service -p ExecMainPID -p
  ExecMainStartTimestamp --value` after the restart.
  Measured 2026-11-10: go version -m /home/brom/.local/bin/pibot -> "build vcs.revision=7e31ad11b3e16cbfc6f0221c868f6d62a456e605" and "build vcs.modified=false"; the printed revision is git rev-parse --short HEAD at build time, 7e31ad1, the commit that carries this change. Install step, the same build install.sh runs as "go build -o $BIN ." with the tree clean: go build -trimpath -ldflags "-X main.buildCommit=7e31ad1 -X main.buildTime=<UTC ISO-8601>" -o /home/brom/.local/bin/pibot . -> file written 2026-11-10 13:23:21 +03:00, sha256 117fccdc5199c950… . After the restart, systemctl --user show pibot.service -p ExecMainPID -p ExecMainStartTimestamp --value -> "Tue 2026-11-10 13:26:18 MSK 3240870"; the instance it replaced was PID 3229963, up since 13:14:52, which is the instance whose journal the other live rows quote. Two facts about the tree are recorded so the pair cannot mislead later: the build was done with the working tree clean, and HEAD has since gained 2eb272f, which removes AGENTS.md and NOTES.md on the reader's word and changes no code - before that commit was made, those two tracked deletions were the reason every build reported vcs.modified=true and had to be done on a stash.
- [x] 6.2 A live run in per-block cadence shows one message per block, one live draft at a time, no buffer
  message and no flood refusal. Verify: the note quotes from `journalctl --user -u pibot.service --since
  <start> --no-pager` the count of `sendRichMessageDraft` pushes, of drafts minted, of `sendRichMessage`
  deliveries, of buffer flushes and of `status=429` occurrences for that one run.
  Measured 2026-11-10: journalctl --user -u pibot.service --since "2026-11-10 13:26:18" --no-pager, one run, chat 123456789, cadence never chosen by the reader so per-block is the default, instance PID 3240870 on 7e31ad1. Read over 13:26:18 -> 13:29:21, while that run was still streaming, so every figure below is a floor at the moment of reading: sendRichMessageDraft pushes 26; drafts minted 9, each one named by its own journal line - bot: draft closed chat 123456789: "1" -> "2" delivered=true blocks=6 marker=false at 13:27:20, then "2" -> "3" 13:27:29, "3" -> "4" 13:27:55, "4" -> "5" 13:27:57, "5" -> "6" 13:28:09, "6" -> "7" 13:28:32, "7" -> "8" 13:28:49, "8" -> "9" 13:28:51, "9" -> "10" 13:28:57: ten ids 1 through 10 with no gap and no id revisited, which is the one-live-draft-at-a-time claim read directly rather than inferred; sendRichMessage deliveries 9, all "delivered chat 123456789 method=sendRichMessage notify=false" - one silent message per closed draft, and none of them the run's answer, which is still not delivered and so is the run's notifying count of 0 in this window; buffer flushes 0; batch lines 0; status=429 occurrences 0. Each closing carries delivered=true and a block count of 4 to 6, and no line in the window shows a second draft of that chat open beside the current one.
- [x] 6.3 A run stopped by the native control keeps what the reader was already shown, and the run notifies
  once: the block still streaming reaches the chat, nothing he saw arrives a second time, no draft streams on
  after the stop, and the flushers have nothing left to send. Verify: `go test ./internal/bot -count=1 -run
  TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce -v` green, asserting through the transport stub the
  four silent messages, that each block of the run sits in exactly one of them, the notifying count of one
  carrying the stop notice, the empty draft map, and no delivery added by the window flushers.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestTheReadersStopKeepsWhatWasDeliveredAndNotifiesOnce -v -> 1 PASS. The row was reworded on the reader's word of 2026-11-10: he refused the live drill, and a fact the bridge can produce in front of a stand-in transport belongs to a test, where it is checked on every run of the battery instead of once, by one person, on one morning. The test streams four blocks with the draft aged past the floor between them, presses the native control the way a press arrives (dispatchCallback with nav:action:stop, which the router routes through HandleNavCallback to stopRun), and reads the transport stub. Measured in the log the test writes: 3 silent messages before the press and 4 after it, the fourth carrying 'the block still streaming when he pressed' - the stop keeps what the reader was watching; each of the four blocks sits in exactly one of the four messages, so nothing he had seen arrives a second time; notifying sends over the whole run 1, and it is the stop notice for the outcome the centre answered (the stub was installed with contract.RunStopAcknowledged), not the sentence a stop that stopped nothing says; the draft map is empty after the press and the draft pushes are 5 before and 5 after, so a stopped run streams on nothing; running emitBufferMessages and flushExpiredBatches with the window backdated adds 0 deliveries on top of the 4, so the content does not sit in an accumulator waiting to be sent a third time.
- [x] 6.4 A chat switched to window cadence delivers windows again, and the way back is a press too. Verify:
  `go test ./internal/bot -count=1 -run TestATapToWindowsDeliversWindowsAndTheTapBackGivesBlocksBack -v`
  green, with both presses taken through the callback a control arrives as, the window spanned past 30
  seconds rather than waited out, the counts of boundary and window-flush closings read off the journal line
  the bridge writes, and the ids the transport saw agreeing with the swaps the bridge minted.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run TestATapToWindowsDeliversWindowsAndTheTapBackGivesBlocksBack -v -> 1 PASS, the row reworded on the reader's word of 2026-11-10 for the same reason as row 6.3. One run of one chat, no stop and no restart between the two presses, and both changes taken through the callback a control arrives as (tui.CadenceSetActionCallback through the update router), not by writing the setting behind the bridge's back. Measured: per-block first, 1 silent message carrying the closed block; pressed to windows, 3 further blocks with the draft aged past the floor deliver 0 boundary messages while the buffer window holds them; the flushed window spans 31 seconds - backdateBufferWindow moves WindowStart back 31s, so the test measures the interval the reader waits out instead of waiting it out - and lands as 1 window message carrying all three blocks, notify=false; pressed back, the next block lands in a message of its own (3 messages, the third carrying 'the first block back in per-block cadence'). Drafts are read off the journal line the bridge writes for each swap rather than inferred from deliveries: 3 drafts minted by this run, 2 at block boundaries (marker=false) and 1 behind a window flush (marker=true), and the 4 distinct draft ids the transport saw equal those 3 swaps plus the run's first draft - the two accounts of one run agree.
- [x] 6.5 The typing indicator stands while the agent works and keeps quiet while the reader holds the
  question the chat was shown, and the press that answers it puts the indicator back. Verify: `go test
  ./internal/bot -count=1 -run
  'TestTheIndicatorGoesQuietBehindTheQuestionTheChatWasShown|TestTypingStopsWhileTheReaderHoldsTheAnswer|TestAQuestionInOneChatLeavesAnotherChatAlone|TestTypingIsRenewedWhileTheDraftLives' -v`
  green, counting `sendChatAction` on both sides of the answer and naming which chat was renewed.
  Measured 2026-11-10: go test ./internal/bot -count=1 -run 'TestTheIndicatorGoesQuietBehindTheQuestionTheChatWasShown|TestTypingStopsWhileTheReaderHoldsTheAnswer|TestAQuestionInOneChatLeavesAnotherChatAlone|TestTypingIsRenewedWhileTheDraftLives' -v -> 4 PASS, the row reworded on the reader's word of 2026-11-10 for the same reason as row 6.3; the renewal interval in the new test is widened to a minute so 'fresh' and 'due' cannot flip under a loaded machine, which is the whole reason a clock the test moves beats a live run here. What they measure, all of it counted on sendChatAction: with a question rendered to the chat (renderQuestion under token q-15) and held by the centre under that same token, a turn of keepTypingAlive puts 0 indicators up for that chat while a second chat, not being asked, is renewed by the loop in another test (1 action, and not the parked chat); the press that answers - HandleDialogCallback with tui.QuestionCallback(q-15, 0), the payload the control the reader taps carries - releases the question, and the same loop renews exactly 1 chat, naming that chat; and the pre-existing rule that the indicator is renewed while the draft lives and stops with it still passes beside them, so the pause costs the indicator nothing.

## 7. The whole run

- [x] 7.1 The battery is spent on the tree that delivers per block: `gofmt -l internal/` empty, `go vet ./...`
  clean, `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
  Measured 2026-11-10: Measured 2026-11-10 on commit 57cc444, the tree that delivers per block. gofmt -l internal/ -> empty. go vet ./... -> no output. go test ./... -count=1 -> 13 packages ok, 0 lines matching FAIL. The architecture guard go test . -count=1 -> 4 PASS, ok github.com/brom/pibot. go test -race ./... -count=1 -> 13 packages ok, 0 lines matching FAIL, and grep -c 'WARNING: DATA RACE' over the saved log (/tmp/race-7.1.log) -> 0.
- [x] 7.2 Order is proven not to matter: shuffled runs of `internal/bot` and `internal/ui/telegram` at three
  seeds with `-count=2`. Verify: six runs named by seed in the note, all green.
  Measured 2026-11-10: Six runs, named by seed, all green, each with -count=2: seed=11 ./internal/bot -> ok 15.128s; seed=11 ./internal/ui/telegram -> ok 0.032s; seed=22 ./internal/bot -> ok 15.144s; seed=22 ./internal/ui/telegram -> ok 0.035s; seed=33 ./internal/bot -> ok 15.346s; seed=33 ./internal/ui/telegram -> ok 0.032s. Order therefore carries nothing these tests need: the cadence door, the buffer window and the draft map are each set up by the test that uses them.
- [x] 7.3 The change validates and every row carries its measurement. Verify: the note quotes the validation
  line the tool returns and the final open/closed row counts it reports.
  Measured 2026-11-10: Validation, the tool's own answer: openspec_query action=validate args={item: "send-each-block-as-its-own-message"} -> "valid": true, "issues": [], summary totals items 1, passed 1, failed 0 (root /media/brom/storage/Projects/personal/pibot, source nearest). Row counts, the tool's own answer taken straight before this tick: openspec_query action=rows -> "send-each-block-as-its-own-message: 1 open of 22 rows (21 closed)" - the one open row is this one, so no row is left open behind it, and each of the other 21 carries the measurement its Verify line named, quoted in its own note.
