# Tasks

The mechanism this change turns into the ordinary path already exists: `closeAndRestartDraft` closes a draft,
mints a new id and pushes a fresh draft, and it is what the mid-run answer path uses today. The pairing of a
tool call's two arrivals by its handle (`Draft.PlaceToolBlock`) and the per-chat settings store the statusline
toggle lives in are likewise already there. The rows below re-route delivery onto the existing mechanism, gate
the two windows, add one setting and one typing rule. The Verify lines name the tests written for each row.

## 1. The boundary that makes a message

- [ ] 1.1 A block that cannot update what the live draft holds closes that draft and opens a new one for
  itself: the content the closed draft carried is delivered as a message sent without notification, the closed
  draft id is never pushed again, and a draft holding only the opening placeholder closes without any delivery.
  Verify: `go test ./internal/bot -count=1 -run TestABlockClosesTheDraftOfTheBlockBeforeIt -v` green, asserting
  from the transport stub the draft ids pushed, their order, the delivery that preceded each id change, and
  that no id was pushed after a newer id existed.
- [ ] 1.2 Closing is lazy: a finished block with no successor leaves the draft open and delivers nothing, and
  the run's closing delivers the open draft's content before the notifying answer and leaves no draft tracked.
  Verify: `go test ./internal/bot -count=1 -run
  'TestAFinishedBlockClosesNothingUntil|TestFinaliseDeliversTheOpenDraft' -v` green.
- [ ] 1.3 The mid-run answer path goes through the same door and no second door is built: the draft is closed
  mid-run in one place only, and the answer rules keep the tests they have. Verify: `go test ./internal/bot
  -count=1 -run 'TestMidRunAnswer|TestHeldAnswer|TestOnlyTheRunsFinal' -v` green, and the note names the diff
  hunks showing those tests' own expectations unchanged.
- [ ] 1.4 A call's result still replaces its open line in the same draft, and the call's message is closed by
  the block that follows the call, not by the result. Verify: `go test ./internal/bot ./internal/ui/telegram
  -count=1 -run 'TestToolCall|TestTwoCallsOfOneTool' -v` green, with the number of drafts pushed for one
  call-and-result pair asserted to be one.

## 2. The floor

- [ ] 2.1 Two boundaries inside the floor are one boundary: a block arriving inside it joins the draft being
  streamed and is pushed at once rather than waiting. Verify: `go test ./internal/bot -count=1 -run
  TestBoundaryFloor -v` green with a clock the test passes, asserting the boundary just inside the floor, at it
  and just outside.
- [ ] 2.2 The floor is one stated value carrying the transport fact it comes from, and the mode reads it from
  there. Verify: `grep -rn "boundaryFloor" internal/` naming the constant, its comment and its readers, quoted
  in the note.

## 3. The two windows stop running in per-block cadence

- [ ] 3.1 For a chat in per-block cadence nothing accumulates in the buffer window or in the batch accumulator,
  and the ticker sends neither for that chat. Verify: `go test ./internal/bot -count=1 -run
  TestPerBlockCadenceAccumulatesNothing -v` green, asserting both accumulators empty after a run of several
  blocks and no interim `sendRichMessage` delivery for that chat.
- [ ] 3.2 A chat in window cadence behaves as it does today: the existing window and batch tests pass against it
  with their own expectations unchanged. Verify: `go test ./internal/bot -count=1 -run
  'TestBuffer|TestBatch|TestSlot|TestFlush|TestEmitBuffer' -v` green with window cadence selected, and the note
  names the diff hunks showing no changed assertion.
- [ ] 3.3 A chat that switches cadence mid-run changes with its next block and keeps its run. Verify: `go test
  ./internal/bot -count=1 -run TestCadenceChangeAppliesFromNextBlock -v` green.

## 4. The setting

- [ ] 4.1 The cadence is stored per chat, defaults to per-block for a chat that never chose, and persists
  through the state file like the statusline toggle. Verify: `go test ./internal/bot -count=1 -run
  TestCadenceMode -v` green with the store round trip, the default for a chat that never chose, and the restore
  after a reload.
- [ ] 4.2 The chat detail menu carries the control, shows the cadence the chat holds, and applies the tap; the
  sentences are table rows and no word of them is spelled at the call site. Verify: `go test ./internal/bot
  -count=1 -run 'TestCadenceControl|TestDetailMenu' -v` green and `go test ./internal/ui/telegram -count=1 -run
  TestWording -v` green with the new codes carrying their sentences.
- [ ] 4.3 Leaving the control by going back still sends valid Telegram MarkdownV2. Verify: `go test
  ./internal/bot -count=1 -run 'TestBackNavigation' -v` green with the cadence control's path covered.

## 5. Typing while the reader holds the answer

- [ ] 5.1 The renewal loop puts no typing action for a chat that holds an unanswered question of its own run,
  and resumes when the answer arrives. Verify: `go test ./internal/bot -count=1 -run
  TestTypingStopsWhileTheReaderHoldsTheAnswer -v` green, counting the `sendChatAction` calls before the answer
  and after it.
- [ ] 5.2 The rule reads whether the chat holds an open question through the door the bot already uses to ask
  the centre about a chat, and no tool name of the agent's enters the typing path. Verify: `go test
  ./internal/bot -count=1 -run 'TestTypingRuleAsksTheCentre|TestVocabularyGuard' -v` green, and the note quotes
  `grep -rn "ask_user_question" internal/bot/` empty in the non-test typing path.

## 6. The live bridge

- [ ] 6.1 The live binary is the commit that carries this change, and that is answered in the form the
  architecture leg established: `go version -m ~/.local/bin/pibot` prints `vcs.revision=` and
  `vcs.modified=false`. Verify: the note quotes the printed revision equal to `git rev-parse --short HEAD` at
  build time, the install command, and `systemctl --user show pibot.service -p ExecMainPID -p
  ExecMainStartTimestamp --value` after the restart.
- [ ] 6.2 A live run in per-block cadence shows one message per block, one live draft at a time, no buffer
  message and no flood refusal. Verify: the note quotes from `journalctl --user -u pibot.service --since
  <start> --no-pager` the count of `sendRichMessageDraft` pushes, of drafts minted, of `sendRichMessage`
  deliveries, of buffer flushes and of `status=429` occurrences for that one run.
- [ ] 6.3 The same run stopped by the native control keeps what was already delivered and notifies once. Verify:
  the note quotes the journal lines of the stop, the acknowledgement count, and the run's notifying count.
- [ ] 6.4 A chat switched to window cadence delivers windows again. Verify: the note names the chat and quotes
  that run's interim `sendRichMessage` deliveries with their timestamps spread over more than 30 seconds, and
  the count of drafts minted in that run.
- [ ] 6.5 The typing indicator stands while the agent works and stops while the reader holds a question. Verify:
  the note quotes the `sendChatAction` timestamps around one live question, before the answer and after it.

## 7. The whole run

- [ ] 7.1 The battery is spent on the tree that delivers per block: `gofmt -l internal/` empty, `go vet ./...`
  clean, `go test ./... -count=1` green on every package, the architecture guard `go test . -count=1` green, and
  `go test -race ./... -count=1` reporting 0 `WARNING: DATA RACE`. Verify: the five commands, run in full, with
  their counts in the note.
- [ ] 7.2 Order is proven not to matter: shuffled runs of `internal/bot` and `internal/ui/telegram` at three
  seeds with `-count=2`. Verify: six runs named by seed in the note, all green.
- [ ] 7.3 The change validates and every row carries its measurement. Verify: the note quotes the validation
  line the tool returns and the final open/closed row counts it reports.
