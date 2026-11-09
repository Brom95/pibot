# The call-as-text ending is named, and its ask comes back

## Why, measured on 2026-11-09

The Master reported at 18:59:29: «Написано: "🏁 The agent finished its work without writing you an answer.
It has been asked once to write it; what it did is in the messages above." но очевидно, никто не продолжил
выполнение». The journal answers him exactly, and he was right both times he said it again.

| fact | the value | where it comes from |
|---|---|---|
| the line he quotes was delivered | 18:17:41 (for a one-message ending, and there the line was the other one, 🛁), 18:56:59 and 19:24:05 | journal `delivered chat 123456789 method=sendMessage notify=true`, each following `bot: run-end text was harness tool-call markup … treated as no answer` |
| the text those endings carried | assistant messages whose whole text is `<tool_call>\n<function=code>…\n</tool_call>` (18:17:31, 18:17:38, 18:24:29, 18:24:32), `<function=tools.read>` at 18:56:56, `<function=edit>` at 19:24:02 — a call the harness never took, written as prose | the session files under `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/` and the `emit run_end … text=…` lines |
| the centre does name that ending | `EndingKind(stop, "", text) = "call_not_executed"`, `CallAsTextToolName = "code"` / `"tools.read"` / `"edit"`, `AnswerWords = ""` — measured over the recorded texts, not over a fixture of our writing | a probe test over both session files (row 1.1 keeps the finding as its two named tests) |
| so why did 18:56:56 and 19:24:05 end unnamed | `emit run_end … stop="stop" kind=""` for those two, while 18:17:38 — a run that ended in one message — carried `kind="call_not_executed"` for the same shape. The ending is measured on `ExtractAssistantText`, which **sums the text of every assistant message the run wrote**: a run that wrote prose three turns earlier has words at its ending, so `EndingKind` answers "" | `internal/agent/pi/protocol.go:347-382`, `internal/pi/manager.go:2172-2200` and `:2447-2451`, and the two journal lines above |
| what that costs the reader | with no kind: no closing ask (`holdForClosingAsk` measures the same sum, so it never considered asking) — nothing continues — and the interface writes the 🏁 sentence, which claimed an ask that was never sent | the red test of row 1.1 reproduces both halves: `cause "stop", want "call_not_executed"` and `the agent was asked 0 time(s)` |
| a second door to the same silence | the ask chain (`closingAskChainLimit = 2`) is refilled only by the branch of `deliver` that starts a run; a reader message that joins a run in flight or waits in the park for one refills nothing, so a later silent ending in that run is refused its ask | `internal/pi/manager.go:1238-1256`, `internal/pi/steer.go:115-131`, and the row 2.1 red test (`the agent was asked 0 time(s)` after a steered message) |
| the extension that exists for this ending spoke nothing | `run-guard` is installed (`~/.pi/agent/extensions/run-guard`, 16:06:50) and its core calls this text `written-out-call`, but no injection produced a turn and none of the lines it writes for a second silence ever appears in the journal | journal since 16:08; `tools/agent-extensions/run-guard-core.js` |
| and the change that shipped it closed every row on mocked tests | rows 1.1-4.1 of `2026-11-09-the-bridge-continues-a-silent-run` quote `node --test` and a loader test; no row proved a live injection | that change's `tasks.md` |

The Master's sentence is right on both counts: nobody continued the work, and the line that said «it has been
asked once» was delivered by a run nobody had asked at all.

## What changes

1. **An ending is measured on the words the run ended with, not on the words it wrote along the way.** The
   adapter gains `LastAssistantText`, and the two places that measure an ending — the closing ask's decision
   and the name the run_end carries to the interface — read the last assistant message instead of the sum of
   the run's messages. This is not a new promise: `telegram-bridge` already carries «A run that wrote a tool
   request as text is told which name it wrote»; today it holds only for runs short enough to end in one
   message.
2. **The ask budget belongs to the reader's message, not to the branch that happened to start the run.** A
   message that joins a run in flight, or waits in the park for one, refills the chain just as one that
   starts a run does. This door is **not** the one 18:56:56 went through (row 1.1 says what it was), but it
   ends in the same silence, and it is the door `closingAskChainLimit`'s own 2026-11-03 comment — «the budget
   spent by that earlier ask … refused it» — could not know about, because steering added it later.
3. **The 🏁 sentence stops claiming an ask it may not have made.** It keeps the flag prefix the bridge itself
   reads and the refusal to send the Master away, and it stops stating how many times the agent was asked.

## Out of scope

- **The run guard's silence.** Whether `run-guard`'s injection works in a live session is an open finding,
  and this change does not close it: no row here can be verified by a live occurrence. It goes to NOTES.md
  with the timestamps, and the Master hears it in the report.
- **A third mechanism that resumes an exhausted chain.** Carrying an exhausted run's task as an owed
  continuation, the way `a-cut-run-comes-back-on-its-own` does for a run a signal cut, is a design of its own
  and needs its own change if the Master wants it.
- **Teaching the model to stop writing calls as text.** That is the harness and the provider's parser; the
  bridge's job is to notice, name it, and put the run back to work.
