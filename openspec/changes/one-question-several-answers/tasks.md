# Tasks

One row, one red test first, then the change, then the number the Verify line asked for. Nothing here is
closed by prose.

## 1. What the tap primitive actually is today

- [x] 1.1 Record the Telegram surface this change builds on, from the documentation rather than from memory.
  - Verify: the row names the Bot API version and the date of its release, says which field of
    `InlineKeyboardButton` and of `KeyboardButton` was looked for and not found, and states that no
    client-version floor is added; no code is written from an assumed field.
  - Measured 2026-11-13: core.telegram.org/bots/api-changelog and the per-type pages (bots/api/types/inlinekeyboardbutton.md, .../keyboardbutton.md, .../richmessage.md, .../richblock.md), read 2026-11-13: Bot API 10.4, released 9 November 2026 (10.3 of 24 August 2026 brought rich messages). Looked for and NOT found: on InlineKeyboardButton a select field, a checkbox, a board - its fields are text, icon_custom_emoji_id, style, url, callback_data (1-64 bytes), web_app, login_url, switch_inline_query*, copy_text, and the new disabled; on KeyboardButton the same three are absent (request_users, request_chat, request_managed_bot, request_poll, request_location...). Rich messages carry blocks (RichBlock, RichBlockButtons, RichMessageButton, tables, quotations, documents) - layout and buttons, no input fields. Two web searches ("board buttons ... select", "inline keyboard picker select") returned no results, and the field lists above agree with them. design.md decision 6 records that this change borrows nothing new from Telegram and adds no client-version floor; no code was written from an assumed field.

## 2. The ask tool asks one question and collects marks

- [x] 2.1 A `multiSelect` question is asked once, with a marked control per option and a done control.
  - Verify: a test in `tools/agent-extensions/user-ask-core.test.js` walks a three-option multiSelect and
    asserts the tool asks the dialog once per tap and never more times than taps plus the done step; red
    against the current per-option yes/no, green after.
  - Measured 2026-11-13: Two tests, both red before (core.toggleOptions did not exist; the walk asked one confirm per option). tools/agent-extensions/user-ask-core.test.js "a question that allows several answers carries a mark on every option and one done control (2.1)": the controls are ["\u2610 The centre","\u2610 An extension","Done - send these","Other (type an answer)"]. tools/agent-extensions/user-ask.wiring.test.mjs "...one question, asked once per tap (2.1)": over a three-option multiSelect the walk asks select twice for tap+done and never more dialogs than taps plus the done step; host.calls kinds are ["select","select"]. Ask-tool suite: 30 tests, 30 pass, 0 fail.
- [x] 2.2 A tap on an option moves its mark and keeps the question open; a tap on a marked option clears it.
  - Verify: the same test file asserts the question comes back with the mark on the tapped label only, and
    that no answer line was produced by either tap; quote the two assertions' names.
  - Measured 2026-11-13: Core test "a tap moves one mark, and the chosen list keeps the order the tool gave (2.2, 2.3)" plus wiring test "a tap on an already marked option clears it, and no answer comes from a tap (2.2)", both red before, green now: four dialogs for three taps plus done, the third dialog shows "\u2610 The centre" again after the "\u2611 The centre" tap took it off, the exchange produced exactly one answer line (outcome.lines.length === 1), that line reads 'chose 1: "The centre"', and the words "the reader tapped" never appear.
- [x] 2.3 The done control returns one answer naming the chosen options, in the order the tool gave them.
  - Verify: a test asserts the answer line the agent receives carries both chosen labels in the tool's order
    and carries no mark character; red first, green after.
  - Measured 2026-11-13: Wiring test "the done control answers with what he chose, in the order the tool gave (2.3)": red before, green now. Taps in the order The archive, then The centre, then the done control answer 'the reader chose 2: "The centre", "The archive"' - the tool's order, not his tap order - and the assertion that no \u2610 or \u2611 character reaches the agent holds.
- [x] 2.4 The done control with nothing chosen keeps the question open and says so.
  - Verify: a test asserts that tapping done with no mark does not end the question, that the chat line says
    nothing is chosen yet, and that a later mark plus done still answers; quote the number of dialogs the
    tool asked across that exchange.
  - Measured 2026-11-13: Wiring test "the done control with nothing chosen keeps the question open and says so (2.4)" plus core test "the prompt of a toggled question says where he stands (2.4)", red before, green now: the early done tap leaves the question open (three dialogs in that exchange), the second dialog's prompt carries "Nothing is chosen yet - tap an option to keep it, type your own answer, or refuse.", and a later mark plus done still answers 'chose 1: "The centre"'. The reader's exits stay open: options, typed row, refusal - no dead end.
- [x] 2.5 The typed row answers a multi-answer question by itself, and a refusal still refuses.
  - Verify: two tests: a typed answer ends the exchange and its text is the answer with no marks added; a
    refusal returns the transport's reason and no partial list of marks. Both red first.
  - Measured 2026-11-13: Wiring test "a typed answer ends a question that allows several answers, marks and all (2.5)": red before, green now - the typed row is an input dialog, the answer is 'the reader answered in his own words: "in the daemon, where the run lives"', and the option he had marked does not appear in it. Wiring test "a question that allows several answers is refused as one question (2.5)": ok:false, 'the interface closed without an answer', no 'chose N' list anywhere - it was green before this change too, and that is recorded here rather than claimed as a fix.
  - Followed up 2026-11-14: the live exchange caught the half of this requirement the test did not cover - words typed into the chat at a question whose controls were offered, rather than tapped on the typed row. Four of the reader's messages at 05:58-05:59 were taken as answers to this question and the walk swallowed every one of them: a value naming no control moved no mark and ended nothing. Wiring test "typed words answer a question that allows several answers, and his marks are not added (2.x)" pins the requirement now: one tap moves a mark, his words close the question, and 'the reader chose' never appears in the answer.
- [x] 2.6 A single-answer question behaves exactly as before.
  - Verify: the existing single-choice tests pass unchanged, and a new test asserts that a one-answer question
    never grows a done control; quote the count of single-choice tests that did not move.
  - Measured 2026-11-13: The three pre-existing single-choice tests did not move: "a single choice is one control, and the typed row sits inside it", "the typed row opens a text box, and his words are what comes back", "a typed row answered with nothing is his refusal, not a dead interface". The new test "a question that allows one answer grows neither marks nor a done control (2.6)" asserts its controls are exactly ["The centre","An extension","Other (type an answer)"] and that one dialog answers it. Ask-tool suite 30 pass, 0 fail; whole tools suite 159 pass, 0 fail.

- [ ] 2.7 A question is not given up on by itself, and a question the centre closed is not left answerable.
  - Verify: the ask tool arms no wait unless a bound is named (`core.armsWait`, with a test for each of
    `Infinity`, a named bound, `0`, `undefined`), and the journal of a live exchange shows the controls of a
    question the centre had closed coming off the next time a question is drawn in that chat, with no later
    message of that chat fed to the closed question. Measured on this machine 2026-11-14: the multiSelect asked
    at 01:35:31 was answered by nobody, the tool returned at 02:35:32 with `ms=3600005` ("the answer never came
    - the wait ran out"), and yet at 05:48:12 the journal reads `chat=123456789 message taken as the answer to
    open question token="185"` - the reader's words went to a question no run was waiting behind, and nothing
    moved. The reader named the cure the same morning ("сделай сразу вопросы без timeout"): nothing gives up on
    a question, so nothing leaves one standing behind it; where a question does close - a cut, a restart, a
    refusal by the transport - its controls come off at the next draw. Red first: the four tests of
    `internal/bot/dialogs_question_lifecycle_test.go` failed before the change, and the live journal above is
    the "before" number. The live half of this row waits on the daemon the reader has agreed to restart.

## 3. The bridge redraws the question instead of adding one

- [x] 3.1 A question that comes back in the shape just answered rewrites the message it is already in.
  - Verify: a test in `internal/bot/` asserts the chat saw one message id across three steps of one question,
    and that the second and third render used `EditMessage…` on the id of the first; red first (today each
    step sends a new message), green after. Quote the ids the test recorded.
  - Measured 2026-11-13: internal/bot/dialogs_redraw_test.go, TestAQuestionReAskedInTheShapeJustAnsweredIsDrawnOnItsOwnMessage: red before the change - it failed with "the whole exchange put 2 messages in the chat ([1 2]), want one". Green now: asked - tapped - asked again with one mark moved leaves ONE message id in the chat (ft.ids() == [1]), the second step is an EditMessageTextWithMarkup over that id carrying the new prompt "Where should this live?" and the moved mark "\u2611 in the change", with inline_keyboard still live. Package internal/bot and the whole repository: go test ./... exits 0, 13 packages ok.
- [x] 3.2 The mark is not part of the shape.
  - Verify: a test asserts two questions whose labels differ only by a leading `"☐ "`/`"✓ "` are the same
    shape, and two whose labels differ by a word are not; quote both verdicts.
  - Measured 2026-11-13: TestTheMarkIsNotPartOfAQuestionShapeButAWordIs: green. Labels differing only by the leading \u2610 / \u2611 are the same shape (one message id, the redraw lands on id 1); the same question with one control reading "c.ts" where the closed one read "b.ts" is a different shape and gets a second message id. The stripping is tui.StripChoiceMark in internal/ui/telegram/question.go, and the shape is the label list in order.
- [x] 3.3 The answer notice of the step being replaced is not left in the chat.
  - Verify: a test asserts that after a redraw the message carries the new prompt and live controls, and that
    no message in the chat records the previous step as answered.
  - Measured 2026-11-13: TestANoticeOfTheStepReplacedDoesNotStayInTheChat: green. The accepted tap first writes "\u2705 Принятый вариант: \u2610 a.ts" onto the question message; the redraw that follows rewrites that same message with "Which files?" and asserts no "\u2705 Принятый вариант" survives on it. Before the change this test was green only because nothing redrew at all - recorded here, not claimed as a fix.
- [x] 3.4 A different shape gets its own message, and the old notice stands.
  - Verify: a test asserts the second question of a different prompt arrives as a new message id and the first
    message still names the accepted answer.
  - Measured 2026-11-13: TestADifferentShapeKeepsItsOwnMessageAndTheOldNoticeStands: green. A second question of a different prompt gets its own message id (2 ids in the chat) and the first message's last edit still carries the accepted-answer notice the tap wrote there. Green before the change for the same honest reason as 3.3; after the change it is the guard that stops a redraw from stealing an unrelated question's message.
- [x] 3.5 Two open questions: only the re-asked one is redrawn.
  - Verify: a test asserts the other question stays open and answerable on its own message after a redraw of
    the first.
  - Measured 2026-11-13: TestOnlyTheReAskedOneOfTwoOpenQuestionsIsDrawnAgain: red before - "the re-asked question put its own message in the chat: [1 2 3]". Green now: with two questions open (ids 1 and 2) and the first answered and re-asked, the chat still holds 2 ids, no edit touches message 2, and the centre still reports the other question open and answerable.
- [x] 3.6 A refusal after redraws closes the message once, and the marks collected are not sent.
  - Verify: a test asserts the refused question's message is rewritten once with its controls taken away, and
    that the agent receives a refusal with the transport's reason and no list of marks.
  - Measured 2026-11-13: TestARefusalAfterRedrawsClosesTheSameMessageOnce: green. After a tap, a redraw and then a refusal, the refusal sends no message, edits that one message exactly once, and leaves inline_keyboard with 0 rows. What the agent receives is the tool's side, pinned by row 2.5's refusal test: a stop reason and no list of marks.
- [x] 3.7 A redraw never loses a question.
  - Verify: a test asserts that when the remembered message id is gone (the message was deleted, or the run
    that asked is over) the question is sent as a new message rather than dropped; quote both paths' message
    ids.
  - Measured 2026-11-13: TestAQuestionIsNotLostWhenItsMessageCannotBeRewritten: green. With editMessageText failing 400 "Bad Request: message to edit not found" on the remembered message, the question is sent as a message of its own: ids [1 2], the second carrying "Which files?" and a live inline_keyboard, and the fallback does not reuse the id that could not be rewritten. The other half of the rule, "a question the memory no longer covers", is pinned by the redraw being consumed once per closed tap (takeQuestionRedraw deletes it in every path).

- [x] 3.8 One chat's question flow is worked one step at a time, so the asking side never draws its next
  question over the word the bridge is still writing.
  - Verify: a test in `internal/bot/` drives a centre that lets the released asking side ask its next step from
    inside the answer, and asserts one message id across the tap and that step, with the word of the tap first
    on the message and the redraw of the next step after it; red before the change, green after. Quote both
    verdicts, and the number of messages one toggled question put in the chat before the fix.
  - Measured 2026-11-14: internal/bot/dialogs_question_lifecycle_test.go, two tests of the mechanism. Red before the change, quoted from the run: TestTheNextStepOfAToggledQuestionIsDrawnOnItsMessageAlthoughTheAskingSideAsksAtOnce failed with "one toggled question put 2 messages in the chat ([1 2]), want one: the asking side asked its next step from inside the answer", and TestAQuestionAnsweredByTypedWordsEndsOnItsMessageAndLeavesTheNextRunItsOwn failed with "a typed answer put 2 messages in the chat ([1 2]), want one", while TestAQuestionAnsweredByTypedWordsLosesItsControls failed with "a question answered by typed words kept its controls: message 1 was edited []". Green after: the four tests of that file pass, and the tap/next-step pair asserts the order on the one message id - the first edit carries no keyboard (the word of the tap), the last edit carries a live inline_keyboard (the next step). The mechanism is the per-chat flow lock (questionFlow in internal/bot/dialogs.go), taken by renderQuestion, HandleDialogCallback, takeTextQuestionAnswer and clearQuestionsLeftOpen, so the answer is still worked out before any write to the message (upstream_workers_test.go's "the question message was written before its tap was resolved" stays green). Whole repository: go test ./... exits 0, 12 packages ok. The number this row exists to kill is the one the live run of 05:57-05:59 produced: nine questions in the chat for one question the reader was toggling.

## 4. The machine, live

- [ ] 4.1 Install the tool and the daemon, then ask one real `multiSelect` question through the bridge.
  - Verify: the daemon journal of that exchange shows one question message id and one `EditMessage…` per tap;
    quote the ids, the tap count, and the answer line the agent received.
- [ ] 4.2 The same question shape asked by two different runs gets two messages.
  - Verify: the journal of two runs asking the same wording shows two distinct message ids, and the first
    keeps the notice of its own answer.

## 5. Close on numbers

- [ ] 5.1 The closing report quotes the count that the change was written against, before and after.
  - Verify: the report states messages-per-question and dialogs-per-question before and after, taken from the
    tests and the journal it names, and the reader's quoted complaint is named as the before number.
- [ ] 5.2 Nothing this change wrote becomes a standing surface.
  - Verify: `git status --porcelain` after the live run shows nothing the run wrote, and grep over the
    installers, hooks and rules files for any new tool name introduced by this change returns 0 matches;
    quote the empty output and the grep.
