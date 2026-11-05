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

The second measured gap is the same disagreement at the adapter boundary: over 2026-11-01..05 the journal
counts 32 lines `agent asked with a method this bridge does not speak` and 4 notices published to chats
(`Manager::declineChatDialog`, `internal/pi/dialogs.go:116`, `contract.QuestionUncarried`). A question
the agent asks reaches this bridge and is refused at the adapter (`dialogFromRequest`,
`internal/agent/pi/dialog.go`) instead of travelling upward as the question concept the layers already
carry (`agent.Dialog`, `agent.DialogHost`, `agent.DialogAnswer` in `internal/agent/dialog.go`).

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
