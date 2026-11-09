# The call-as-text ending is named, and its ask comes back

## Why, measured on 2026-11-09

The Master reported at 18:59:29: «Написано: "🏁 The agent finished its work without writing you an answer.
It has been asked once to write it; what it did is in the messages above." но очевидно, никто не продолжил
выполнение». The journal answers him exactly, twice over.

| fact | the value | where it comes from |
|---|---|---|
| the line he quotes was delivered | 18:17:41 and again 18:56:59, both notify=true | journal `delivered chat 123456789 method=sendMessage notify=true` after `bot: run-end text was harness tool-call markup … treated as no answer` |
| the text that ending carried | four assistant messages whose whole text is `<tool_call>\n<function=code>\n<parameter=code>…\n</tool_call>` (18:17:31, 18:17:38, 18:24:29, 18:24:32) and one naming `tools.read` at 18:56:56 | the two session files under `~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/`, read with a scratch probe test |
| the centre names that ending correctly | `EndingKind(stop, "", text) = "call_not_executed"`, `CallAsTextToolName = "code"` / `"tools.read"`, `AnswerWords = ""` — measured over the recorded texts, not over a fixture of our writing | scratch probe test over both session files |
| the reader's line for it was not the one written for it | the line for this ending is `CallNotExecutedNotice` («🛁 … asked for a tool named 'code' …»), the line he got was `RunClosedWithoutAnswer` (🏁) | `internal/ui/telegram/wording.go:243-244`, `internal/bot/bot.go:4075-4078` |
| why | the closing line is chosen from `classifyRunStop(stopReason, text)`, and the `stopReason` that arrives on this ending is pi's raw `"stop"`, which maps to `outcomeNormal` → the 🏁 sentence; the measured kind name never crosses into the interface | `internal/bot/bot.go:4108-4128`, the probe measurement above |
| 18:56:56 got no ask at all | no `run closed with no answer` line between 18:24:32 and 18:59; the ask budget (closingAskChainLimit = 2) was still spent by the 18:17:24 and 18:24:29 asks, and the Master's 18:46:09 message joined a run already in flight (that run's trace is the 18:46:05 `/new` update), so the reset on the `s.Status = "running"` branch never ran | journal window 18:45:55-18:57:30; `internal/pi/manager.go:1259-1262`, `:2139`, `:2182` |
| the extension that exists for this ending spoke nothing | `run-guard` is installed (`~/.pi/agent/extensions/run-guard`, 16:06:50) and its core calls this text `written-out-call`, but no injection produced a turn and its reader line «stopped twice without writing an answer» never appears in the journal | journal since 16:08; `tools/agent-extensions/run-guard-core.js` |
| and the archived change that shipped it closed every row on mocked tests | rows 1.1-4.1 of `2026-11-09-the-bridge-continues-a-silent-run` quote `node --test` and a loader test; no row ever proved a live injection | that change's `tasks.md` |

So the Master's sentence is right on both counts: nobody continued the work, and the line that said «it has
been asked once» was delivered by a run that had not been asked at all.

## What changes

1. **The reader's line is chosen from the ending, not from the word pi happened to write.** When the run's
   whole last text is a tool request the harness never took, the closing line is the one that names that
   tool — whatever the `stopReason` field carried. (This is already a requirement in `telegram-bridge`:
   «A run that wrote a tool request as text is told which name it wrote». Today the code satisfies it only
   when the cause crossed the layer boundary already named.)
2. **The ask budget belongs to the reader's message, not to the branch that happened to start the run.** A
   message that joins a run in flight resets the chain, so a later silent ending in that run is asked, which
   is the only way the run's work continues on its own. The 2026-11-03 lesson in `closingAskChainLimit`'s own
   comment («the budget spent by that earlier ask — reset only by a prompt the reader sent — refused it») is
   the same failure with a new door: steering opened a second door that does not reset.
3. **The 🏁 sentence stops claiming an ask it may not have made.** It keeps the flag prefix the bridge itself
   reads, keeps the refusal to send the Master away, and stops stating how many times the agent was asked.

## Out of scope

- **The run guard's silence.** Whether `run-guard`'s injection works in a live session is an open finding, and
  this change does not close it: no row here can be verified by a live run. It is recorded in NOTES.md and
  named to the Master instead.
- **A third mechanism that resumes an exhausted chain.** Carrying an exhausted run's task as an owed
  continuation, the way `a-cut-run-comes-back-on-its-own` does for a run a signal cut, is a design of its own
  and needs its own change if the Master wants it.
- **Teaching the model to stop writing calls as text.** That is the harness and the provider's parser; the
  bridge's job is to notice, name it, and put the run back to work.
