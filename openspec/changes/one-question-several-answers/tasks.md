# Tasks

One row, one red test first, then the change, then the number the Verify line asked for. Nothing here is
closed by prose.

## 1. What the tap primitive actually is today

- [ ] 1.1 Record the Telegram surface this change builds on, from the documentation rather than from memory.
  - Verify: the row names the Bot API version and the date of its release, says which field of
    `InlineKeyboardButton` and of `KeyboardButton` was looked for and not found, and states that no
    client-version floor is added; no code is written from an assumed field.

## 2. The ask tool asks one question and collects marks

- [ ] 2.1 A `multiSelect` question is asked once, with a marked control per option and a done control.
  - Verify: a test in `tools/agent-extensions/user-ask-core.test.js` walks a three-option multiSelect and
    asserts the tool asks the dialog once per tap and never more times than taps plus the done step; red
    against the current per-option yes/no, green after.
- [ ] 2.2 A tap on an option moves its mark and keeps the question open; a tap on a marked option clears it.
  - Verify: the same test file asserts the question comes back with the mark on the tapped label only, and
    that no answer line was produced by either tap; quote the two assertions' names.
- [ ] 2.3 The done control returns one answer naming the chosen options, in the order the tool gave them.
  - Verify: a test asserts the answer line the agent receives carries both chosen labels in the tool's order
    and carries no mark character; red first, green after.
- [ ] 2.4 The done control with nothing chosen keeps the question open and says so.
  - Verify: a test asserts that tapping done with no mark does not end the question, that the chat line says
    nothing is chosen yet, and that a later mark plus done still answers; quote the number of dialogs the
    tool asked across that exchange.
- [ ] 2.5 The typed row answers a multi-answer question by itself, and a refusal still refuses.
  - Verify: two tests: a typed answer ends the exchange and its text is the answer with no marks added; a
    refusal returns the transport's reason and no partial list of marks. Both red first.
- [ ] 2.6 A single-answer question behaves exactly as before.
  - Verify: the existing single-choice tests pass unchanged, and a new test asserts that a one-answer question
    never grows a done control; quote the count of single-choice tests that did not move.

## 3. The bridge redraws the question instead of adding one

- [ ] 3.1 A question that comes back in the shape just answered rewrites the message it is already in.
  - Verify: a test in `internal/bot/` asserts the chat saw one message id across three steps of one question,
    and that the second and third render used `EditMessage…` on the id of the first; red first (today each
    step sends a new message), green after. Quote the ids the test recorded.
- [ ] 3.2 The mark is not part of the shape.
  - Verify: a test asserts two questions whose labels differ only by a leading `"☐ "`/`"✓ "` are the same
    shape, and two whose labels differ by a word are not; quote both verdicts.
- [ ] 3.3 The answer notice of the step being replaced is not left in the chat.
  - Verify: a test asserts that after a redraw the message carries the new prompt and live controls, and that
    no message in the chat records the previous step as answered.
- [ ] 3.4 A different shape gets its own message, and the old notice stands.
  - Verify: a test asserts the second question of a different prompt arrives as a new message id and the first
    message still names the accepted answer.
- [ ] 3.5 Two open questions: only the re-asked one is redrawn.
  - Verify: a test asserts the other question stays open and answerable on its own message after a redraw of
    the first.
- [ ] 3.6 A refusal after redraws closes the message once, and the marks collected are not sent.
  - Verify: a test asserts the refused question's message is rewritten once with its controls taken away, and
    that the agent receives a refusal with the transport's reason and no list of marks.
- [ ] 3.7 A redraw never loses a question.
  - Verify: a test asserts that when the remembered message id is gone (the message was deleted, or the run
    that asked is over) the question is sent as a new message rather than dropped; quote both paths' message
    ids.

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
