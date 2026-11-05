# Proposal

## Why

Measured on 2026-11-05 (journal `journalctl --user -u pibot.service`, session record
`2026-11-05T05-02-41-268Z_01a1aa16-7673-7683-a699-8e222923e925.jsonl`, HEAD `d4f4dc4`, binary
`~/.local/bin/pibot` built 07:57): two agent turns ended with the tool call written as markup text —
`<tool_call><function=read>…` at 08:08:20 and `<function=tools_read>…ask-the-master/SKILL.md`
at 08:14:39. pi executed nothing for them, reported `stopReason: "stop"`, and named no failure.
`holdForClosingAsk` (`internal/pi/manager.go:1815`) read the ending as "no answer" through
`EndedWithNoWords` (`internal/agent/pi/protocol.go:436`), sent `ClosingAsk`
(`internal/agent/pi/protocol.go:390`) — a sentence that asserts the agent finished — and at 08:15:09
closed the held run with `RunClosedWithoutAnswer` (`internal/ui/telegram/wording.go:170`). The reader
received the 🏁 line at 08:15:11 (message 18822) and no answer; the agent was never told its call never
ran. Manager and agent disagreed about what the ending meant, and the daemon described it wrongly to both
sides.

The second gap is at the adapter boundary, and it is a design gap rather than a counted live defect.
`dialogFromRequest` (`internal/agent/pi/dialog.go`) recognises a question only by four method names —
`select`, `confirm`, `input`, `editor` — and any other name is refused before its payload is read
(`dispatchDialog`, log line at `internal/agent/pi/dialog.go:166`), so the reader is told "this question
cannot be answered from the chat" for a call that may have asked for a perfectly answerable choice.

**A measurement of mine that was wrong, and why it is written here.** My first count of that refusal path
was "32 journal lines and 4 chats told", from `journalctl --user -u pibot.service --since 2026-11-01 | grep
-c "method this bridge does not speak"`. That method does not measure what it looks like it measures: this
daemon writes the agent's own thinking text and its own answer text into the journal, and my earlier turns
wrote that exact phrase while reasoning about it. Re-measured on 2026-11-05 09:21..09:45 with the daemon
own log prefix as the filter, every match in that window is a thinking block or a Telegram send body, and no
daemon log line. One genuine prefixed line exists somewhere in 2026-10-20..2026-11-05 (the histogram printed
one before the query timed out). The count of the live occurrences is therefore not measured; the code path
is, and it is what the Master's decision of 2026-11-05 is about.

The Master decided on 2026-11-05, through the dialog bridge: the layers must understand the concept of a
question to the user; the agent level catches such calls and hands them upward already as a question
entity, and in that form the question reaches the interface level. He also confirmed he triggered the
daemon stops measured at 08:13:42, 08:16:40 and 08:21:05, so no restart loop is claimed here.

## What Changes

- The agent adapter recognises an agent question by the answer it asks the reader to supply — one choice
  out of a list, yes or no, or text — and never by the method name or the package that carried it. What it
  recognises, it hands to the centre as an `agent.Dialog`. **BREAKING** for the measured refusal path: a
  question this chat can answer is no longer refused as "asked in the agent own interface".
- A question that still needs the reader keeps its run open: a run that ends with its own question
  outstanding is not classified as a run that wrote no answer, and neither `ClosingAsk` nor the 🏁 line is
  sent for it.
- An ending whose cause is a tool call written as text becomes its own ending kind. The agent is asked
  about that cause in the agent's own words; the chat reads that cause; the 🏁 line stays reserved for a
  run that truly wrote no words and asked nothing.
- The question concept and the ending kinds get names this project publishes, and the row that places them
  records what opencode, qwen-code, dsh and pi each call the thing.

## Capabilities

### New Capabilities
- `agent-questions`: the question an agent asks the reader as one concept that crosses the layers — how the
  adapter recognises it, what the centre holds, and what no layer may do to it.
### Modified Capabilities
- `telegram-bridge`: adds the reader-visible rules — the line a chat reads is chosen from the cause the
  adapter named, and a question the chat can answer is carried rather than refused. The existing
  requirements "A dialog the agent asks reaches the reader of the chat"
  (`openspec/specs/telegram-bridge/spec.md:1502`), "The answer reaches the question it belongs to"
  (`:1553`), "Controls of a question that can no longer be answered are taken away" (`:1634`) and "A
  question left unanswered is asked again by the next run" (`:1660`) stay unchanged.

## Impact

- **Adapter** `internal/agent/pi`: `dialogFromRequest`, one new ending-kind classifier beside
  `EndedWithNoWords`, and the ask text the adapter sends.
- **Centre seam** `internal/pi`: `Session::finish`, `holdForClosingAsk`, `deferHeldEndToAskDeadline` — the
  held-end machinery of rows 12.6, 12.9 and 12.13.
- **Interface** `internal/ui/telegram/wording.go`: one new Code and sentence; the 🏁 sentence stays.
- **Collision with an unarchived change**: the requirement this change narrows — "A run that carried no
  answer is given to the agent to close before the interface closes it"
  (`openspec/changes/layered-module-architecture/specs/telegram-bridge/spec.md:40`, rows 12.6-12.13, all
  ticked) — belongs to `layered-module-architecture`, open at 82/98. This proposal names the collision; a
  row here leaves the pointer in that change's tasks, which is what `pi-kernel` requires of a decision that
  narrows an open requirement.
- **Vocabulary**: the question is a candidate core concept. The comparison row names the four
  implementations AGENTS.md requires and what each called the thing.
- **Tests, red first**: `internal/agent/pi/answer_words_test.go`, `internal/agent/pi/agent_words_test.go`,
  `internal/pi/closing_ask_test.go`, `internal/pi/closing_ask_settle_test.go`,
  `internal/ui/telegram/wording_test.go`.
- **Out of scope**: the terminal-chrome refusals measured at 08:22 (`setWidget`, refusals=500 and 600),
  which row 13.7 of `layered-module-architecture` owns; the drain and its give-up; the borrowed
  `npm:@juicesharp/rpiv-ask-user-question`, which `pi-kernel-and-own-extension-set` replaces.
