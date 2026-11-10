# Tasks

## 1. The delivered answer carries no markup

- [x] 1.1 An answer of prose plus a tool-call request is delivered without the markup.
  - Verify: the test `TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt` in
    `internal/bot/harness_toolcall_test.go`, red before the fix (quote the failure line naming the markup that
    reached the reader) and green after.
  - Measured 2026-11-10: internal/bot/harness_toolcall_test.go: TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt. RED before the fix, against the tree as it stood when the row opened: `harness_toolcall_test.go:139: the run's final message carried harness tool-call markup to the reader: "💬 Итог этого прогона готов, отчёт выше.\n<tool_call>\n<function=tools.ask_user_question>\n<parameter=questions>\n[{\"header\": \"exposure\", \"question\": \"Как закрывать строку 3.2?\"}]\n</parameter>\n</function>\n</tool_call> "` - the delivered body carried the block, which is the ending the reader received live. GREEN after the fix: `--- PASS: TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt (0.00s)`; the assertion set now checks every message of the run for `harnessCallOpen` and `harnessFuncMark` and requires the prose to arrive.
- [x] 1.2 The held interim answer finalise delivers is stripped too.
  - Verify: the test named in the code and its result, plus the assertion that no delivered body holds
    `<tool_call>`.
  - Measured 2026-11-10: internal/bot/harness_toolcall_test.go: TestHeldAnswerReleasedToTheReaderCarriesNoToolCallMarkup. RED before the fix: `the held answer reached the reader with harness tool-call markup: "💬 Половина ответа, которую читатель ещё не видел.\n<tool_call>\n<function=tools.write>\n<parameter=path>\n/tmp/x\n</parameter>\n</function>\n</tool_call> "`. GREEN: `--- PASS: TestHeldAnswerReleasedToTheReaderCarriesNoToolCallMarkup (0.00s)`. The test asserts across every delivered message and every draft that no body holding the held answer's prose also holds `<tool_call>` or `<function=`; the strip lives in sendAnswerBlocks, the one function through which the held release, the partial answer and the final answer all pass.
- [x] 1.3 An answer whose text is only markup keeps the ending it has today.
  - Verify: `go test ./internal/bot/ -run 'TextShapedToolCall|CallNotExecuted|Markup' -v` - the test names and
    their results quoted.
  - Measured 2026-11-10: `go test ./internal/bot/ -run "TextShapedToolCall|CallNotExecuted|Markup" -v` answers five tests, all `--- PASS (0.00s)`: TestTextShapedToolCallReachesTheReaderAsAToolAction, TestFinalAnswerCarryingToolCallMarkupIsDeliveredWithoutIt, TestHeldAnswerReleasedToTheReaderCarriesNoToolCallMarkup, TestTheCallNotExecutedLineComesFromTheKindTheCentrePassed, TestTheKindTheCentrePassedOutranksTheBridgeOwnMarkupGuess. The whole-markup ending is untouched by this change: it still renders as an action while streaming (first test) and still closes with the line naming the tool the run reached for (last two).

## 2. The ending tells what it swallowed

- [x] 2.1 Finalise records in the journal the name it stripped out of the answer.
  - Verify: the log-capture test name and the line it asserted, with the tool name in it.
  - Measured 2026-11-10: internal/bot/harness_toolcall_test.go: TestFinaliseNamesInTheJournalWhatItStrippedOutOfAnAnswer, capturing the log with log.SetOutput. RED before the fix: `finalize stripped or ignored a tool request without naming it in the journal: "2026-11-10 05:13:54 pibot: menu registered chat=133 total=8 bot=8 agent=0 scopes=2\n2026-11-10 05:13:54 bot: delivered chat 133 method=sendRichMessage notify=true\n"` - the journal of that ending carried no name at all. GREEN: `--- PASS` with the line the bridge now writes: `bot: harness tool call written inside an answer stripped before delivery chat %d: %s`, carrying tools.ask_user_question.
- [x] 2.2 The reader gets one silent line naming the swallowed call beside a delivered answer.
  - Verify: the new wording code and its sentence quoted from `internal/ui/telegram/wording.go`, and the test
    that asserts the answer notifies once while that line arrives with notifications disabled.
  - Measured 2026-11-10: internal/ui/telegram/wording.go: `AnswerCarriedCallAsText Code = "answer-carried-call-as-text"` and CallWrittenAsAnswerNotice(name). The sentence, quoted: "🛁 Агент записал вызов инструмента «tools.ask_user_question» в текст ответа, и мост его не выполнил. Если это был вопрос тебе, он до тебя не дошёл: попроси агента переспросить." internal/bot/harness_toolcall_test.go: TestAnswerThatCarriedACallTellsTheReaderItWasNotExecuted asserts that line arrives with disableNotif true while the message carrying the answer notifies, and it counts notifying answer messages: `notifying != 1` fails. GREEN: `--- PASS: TestAnswerThatCarriedACallTellsTheReaderItWasNotExecuted (0.00s)`.

## 3. The asking convention the run could not guess

- [x] 3.1 `ask-the-master` names the calling form the session can take.
  - Verify: the added rule quoted from the skill, and `python3 tools/measure/test_knowledge_hygiene.py` result.
  - Measured 2026-11-10: The section added to .pi/skills/ask-the-master/SKILL.md, quoted: "A question becomes a dialog only when the tool is **called**. A run whose harness declares no direct tool calls - the codemode-only runs of this project - calls the question tool from inside the script, as `tools.ask_user_question({...})`; a run given the tool directly calls it directly. Writing the call as markup in the answer text calls nothing" - the section sits under the heading "Which calling form reaches the bridge", and rule 9 now reads "**Call the question, do not write it.** Markup is not a call: the calling form of this run is the one section above names, and a question that arrives as text never reaches the reader." python3 tools/measure/test_knowledge_hygiene.py: `Ran 8 tests in 0.117s` / `OK`.

## 4. What this run measured

- [x] 4.1 NOTES carries the measured ending and what it cost the reader.
  - Verify: the dated section quoted from `NOTES.md`, with the journal lines and the byte count of the message
    the reader received.
  - Measured 2026-11-10: NOTES.md, the dated section `### 2026-11-10, morning - an answer that carried its own question as markup`, quoted: "Measured in the journal of chat 123456789: `04:51:00 bot: harness tool call written inside prose chat 123456789: tools.ask_user_question`, then `04:51:03 pibot: telegram call ok: method=sendRichMessage status=200 answer=22889 bytes`. The 22889-byte message ended with the block itself: the whole report, then `<tool_call><function=tools.ask_user_question>`. The question was never asked, so the reader answered with prose instead of tapping a control." The section also names what the fix moved and the rule for the next agent: "in a codemode-only run a question is asked from inside the script (`tools.ask_user_question` through codemode), never as a direct call".

## 5. The gate

- [x] 5.1 The repository is green with the change in it.
  - Verify: `go test ./... -timeout 90s`, `go vet ./...` and `go test -race ./internal/bot/ ./internal/ui/...`
    quoted with their counts, and `node --test tools/agent-extensions/` with its counts.
  - Measured 2026-11-10: `go test ./... -timeout 90s` - 13 packages `ok`, none failing: github.com/brom/pibot 0.099s, internal/agent/pi 8.840s, internal/bot 7.678s, internal/pi 21.711s, internal/telegram 2.512s, the rest ok (cached or under 1s). `go vet ./...` - no output. `go test -race ./internal/bot/ ./internal/ui/...` - `ok github.com/brom/pibot/internal/bot 8.693s`, `ok github.com/brom/pibot/internal/ui 1.024s`, `ok github.com/brom/pibot/internal/ui/telegram 1.083s`, no race report. `node --test tools/agent-extensions/` - `tests 177`, `pass 177`, `fail 0`.
