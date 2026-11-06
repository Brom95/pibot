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

- The agent adapter meets the kernel facade entity first: `extension_ui_request` with `id` and `method`, the four dialog methods carried as a question and the five fire-and-forget methods never answered. It then reads the answer slot a record states, for a record whose method is not one of the kernel names. — one choice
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
- The closing ask joins this change as measurement, not as a new requirement: three rows carried on 2026-11-06 from
  `background-work-visibility`, withdrawn that day, now rows 8.2-8.4 - classify an ending that arrives while a tool action
  is open, prove the drive live, and prove it survives a restart. The mechanism they test is already in the tree, so no
  spec delta is added for them: the rules they would have stated were landed by the closed rows 4.4a-4.5b of that change.

## Rule change of 2026-11-05: the kernel is pi, and pi owns the deciding role

The Master changed the deciding rule for core vocabulary: «Меняем правило, мы теперь ориентируемся на pi.
У остальных можно подсматривать решение, но делаем все именно вокруг pi. Сейчас мы полагаем, что в pi
всегда будет известная фасаду сущность, которую он может переложить на язык менеджера. Ui тоже должен
понимать, что от агента может прийти вопрос.» This change carries that decision, because this change is what
places the question concept.

The facade entity is measured from pi own docs (`docs/rpc-extension-ui.md` read 2026-11-05 under
`~/.pi/agent/install/releases/1.5.0/node_modules/@earendil-works/pi-coding-agent/docs/`). It is one record,
closed and enumerated: every request carries `type: "extension_ui_request"`, a unique `id` and a
`method` (line 29), in two categories — **dialog methods** `select`, `confirm`, `input`,
`editor`, which "emit an `extension_ui_request` on stdout and block until the client sends back an
`extension_ui_response` on stdin with the matching `id`" (line 7), and **fire-and-forget methods**
`notify`, `setStatus`, `setWidget`, `setTitle`, `set_editor_text`, which "do not expect
a response" (line 8). Responses are sent for dialog methods only (line 174). `custom()` returns
`undefined` in RPC mode (line 16), which is the named limit of this kernel for a question a plugin wants
answered in its own interface. A timeout in a dialog request auto-resolves on the agent side, and "the client
does not need to track timeouts" (line 10).

**What this re-decides in this change.** The four-way comparison of row 1.1 stays as evidence and is no longer
the deciding test: pi decides. The answer-slot reading of row 3.2 is no longer the main mechanism either — it is
what the adapter does when the record it received is not the facade it knows, and it must not invent kernel
semantics for such a record. The consequence for the earlier measurement is stated plainly: the refusal path
measured 0 live occurrences (see the correction in the Why section) because pi emits only the nine documented
methods, and the question tool this daemon runs reaches the reader through `select`.

**Collision with an open requirement, recorded as the kernel rule demands.**
`pi-kernel-and-own-extension-set` (open when this was written, withdrawn on 2026-11-06) held "Another agent stays an adapter, not a constraint on the core" with the scenario "A concept is placed in the core vocabulary" (`specs/pi-kernel/spec.md:27-28`),
and AGENTS.md carried the sentence "pi 's docs alone are never the whole answer - the point of the rule is the
comparison, not one implementation 's opinion". This change removes that sentence from AGENTS.md (AGENTS.md row
7.1) and keeps the other half of the requirement intact: the row that places a concept still names what each
consulted source said, so the decision can be retraced (row 1.1 does exactly that). What changed is who decides,
not whether the reading is recorded.

> **Read on 2026-11-06.** That change is withdrawn
> (`openspec/changes/archive/2026-11-06-withdrawn-pi-kernel-and-own-extension-set`), so the requirement this paragraph
> reconciled with no longer exists, and the scenario it cites never reached an archived spec. The paragraph stays as the
> record of a decision taken while it was open. Nothing in this change waits on it.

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
- **Vocabulary**: the question concept joins the core in the shape of the pi facade entity, and the interface side is named as a party that has to understand that a question can arrive from the agent (rule change of 2026-11-05, and AGENTS.md row 7.1). Row 1.1 keeps the comparison it measured as reference evidence.
- **Tests, red first**: `internal/agent/pi/answer_words_test.go`, `internal/agent/pi/agent_words_test.go`,
  `internal/pi/closing_ask_test.go`, `internal/pi/closing_ask_settle_test.go`,
  `internal/ui/telegram/wording_test.go`.
- **Out of scope**: the terminal-chrome refusals measured at 08:22 (`setWidget`, refusals=500 and 600),
  which row 13.7 of `layered-module-architecture` owns; the drain and its give-up; the borrowed
  `npm:@juicesharp/rpiv-ask-user-question`, which `user-ask-asks-the-reader` replaces now that
  `pi-kernel-and-own-extension-set` is withdrawn (2026-11-06).
