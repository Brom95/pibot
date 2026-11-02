# Tasks

## 1. Measure before anything is touched

- [x] 1.1 Measure which stage holds the update loop while a run works: journal timestamps of `getUpdates` calls, `incoming telegram update`, `callback received` and `dialog tap` lines for one live burst, with the gaps written down as numbers.
  **Measured 2026-11-02.** 49 getUpdates polls from 19:21:00 onward, longest gap **122 seconds**, 19:21:54 to 19:23:56. Not a poll failure (four in four hours, none in this window): the loop runs updates one at a time - `for i := range updates { b.handleUpdate(ctx, &u) }` inside `Bot.Run` (internal/bot/bot.go:1190) - and a prompt is handled inline on that loop, `HandleUpdate` default branch calling `HandlePrompt` (internal/bot/bot.go:2968). The journal names what held it: 19:21:54 dispatch of "/goal ...", then nothing until 19:23:54 `pibot: onProcessExit chat=123456789 detached=false status="running" draft="2"`, 19:23:54 `question id="7c3d0dec-81c5-4975-8872-b14cee598985" was refused: conversation_closed`, 19:23:55 `emit run_end`. The asking side ended its own run with its question still open, the centre closed that question as conversation_closed, and the poll loop came back twelve seconds after the closing - so the eight taps Telegram had queued during the hold arrived in the second they were polled, and every answer was already too old.
- [ ] 1.2 Live measure the answer window: with a run working in the chat, the reader taps a live question control, and the journal pairs the tap arrival with the `answerCallbackQuery` outcome (ok or the Telegram description), so the delay is a measured length and not an explanation.
  **Half measured 2026-11-02.** The bad case is in hand from 1.1: eight callbacks queued during a 122-second hold, every `answerCallbackQuery` refused as too old, each in the same second its tap was polled - the delay is the hold, not the answer call. Still owed: the live good case, a tap the reader makes while a run is working, timed from `incoming telegram update kind=callback` to the answer outcome. It cannot be produced from the archive.
- [x] 1.3 Confirm the two empty-keyboard helpers are identical payloads (`EmptyKeyboard` internal/ui/telegram/keyboard.go:37, `ClearInlineKeyboard` internal/ui/telegram/keyboard.go:67) and list every call site before consolidating.
  **Measured 2026-11-02.** Both helpers build the same payload, `map[string]any{"inline_keyboard": [][]map[string]any{}}`. `ClearInlineKeyboard` has one call site, `markQuestionTaken` at internal/bot/dialogs.go:186. The index reports `EmptyKeyboard` is never called, and a text search of internal/ for it found only its own definition - so the consolidation is one helper plus the deletion of an unused one, which is what row 3.3 does.

## 2. Red tests first (AGENTS.md bugfix order)

- [ ] 2.1 Write the failing test in internal/bot: a tap whose dialog is closed removes the controls from the question message and leaves the reason line, and the asking side is told nothing. Rewrite `TestATapThatAnsweredNothingLeavesTheQuestionMessageAlone` so it asserts the controls are gone instead of asserting the message is untouched - run it red against the current code first.
- [ ] 2.2 Write the failing test that a callback answer is issued before the work behind it: the fake transport records the order of `answerCallbackQuery` against the work that follows the tap, and the answer must come first.
- [ ] 2.3 Write the guard for tap order: two taps of the same chat are processed in arrival order even when the answer of the first one is issued early.

## 3. Implement what the measurement supports

- [ ] 3.1 In the closed branch of `HandleDialogCallback` (internal/bot/dialogs.go:57), edit the question message with the cleared keyboard and the reason line, reusing the answered path edit rather than a new one.
- [ ] 3.2 Apply the shape the measurement in 1.1-1.2 supports: answer the callback early in the poll path, or dispatch callback updates off the loop while keeping per-chat order - whichever the numbers justify, and write the choice and its numbers into the record of this row.
- [ ] 3.3 Consolidate the two identical empty-keyboard helpers into one, keeping both call sites working and the vocabulary tests honest.

## 4. Gate and live proof

- [ ] 4.1 Gate: `go test ./...`, `go vet ./...`, `go build .`, `openspec validate stale-question-controls-and-late-callback-answers --strict`.
- [ ] 4.2 Reinstall with `./install.sh` and prove live: the reader taps a control of a question whose run has ended - the controls vanish from that message and the reason word arrives once, and a second tap on the same message finds nothing to tap.
- [ ] 4.3 Live tap while a run works: measure the journal timestamps of tap arrival and `answerCallbackQuery`, and record the measured delay against the 19:23:56-19:23:59 burst where all eight answers were refused as too old.

## 5. Boundaries to name, not hide

- [ ] 5.1 Write down what this change does not achieve: a callback Telegram had already expired before the daemon could see it cannot be answered by any daemon-side change, only the bridge own delay shrinks; and a question whose controls were never cleared by an older binary is cleaned up only when something taps it.
