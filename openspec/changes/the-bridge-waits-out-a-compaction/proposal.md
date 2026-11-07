# Proposal: the bridge waits out a compaction

## Why

Chat 123456789 spent the evening of 2026-11-06 producing nothing but one report line, repeated. The Master counted three of them and asked whether the work had stopped or something was broken (his message, 22:26:07: «я уже трижды получил "⏳ Контекст сжат" другая работа будет или случился баг и я не вижу»). It is a bug, and the bridge caused it.

Measured journal trace, chat 123456789, process 106039 then 114407:

| time | journal line |
|---|---|
| 22:16:45 | `emit agent_report chat=123456789 block=&{Kind:report … Report:{Kind:context_compacted …}}` |
| 22:21:56 | the same report |
| 22:24:42 | the same report |
| 22:26:07 | the Master asks whether work is still coming |
| 22:28:09 | the same report, a fourth time |
| 22:33:24 | `drain: 1 run(s) still unsettled after the grace, asking the agent adapter to end their turns` |
| 22:35:59 | the same report, a fifth time, in the replacement process |

Five reports, no `run_end` among them, no answer to the reader. Four steps make the loop:

1. pi writes the `prompt` response only from its `preflightResult` callback (`dist/modes/rpc/rpc-mode.js:298-317`), and the automatic compaction belongs to the preparation that runs before the preflight answers (`dist/core/agent-session.js:1649-1700`, the compaction itself at `:2540-2666`). So while a compaction runs, the prompt response cannot have arrived. That is pi behaving as designed, not pi wedging.
2. The bridge bounds every RPC with one flat ceiling: `rpcTimeout = 120 * time.Second` (`internal/agent/pi/client.go:28`), applied to the prompt send at `:322`. On this machine a compaction needs minutes, and the chat's session had crossed the trigger: 135 415 tokens against a threshold of 135 000.
3. `Manager::sendPrompt` (`internal/pi/manager.go:1126-1145`) reads that ceiling as a wedged agent: `Stop()`, a fresh `startClientFresh`, the same prompt resent into the new process.
4. A compaction that was cut appends nothing — pi writes the `CompactionEntry` only after the summary call returns, and recovery «appends no compaction» (`docs/compaction.md:94-98`). So the replacement process crosses the same threshold and starts the same summarization from the beginning. Every cycle burns one or two full summarization calls over a 135k-token context on the local model, and throws the result away.

The reader is shown only what `compaction_start` yields, and it is worded wrongly. The adapter maps `compaction_start` onto the concept `context_compacted` (`internal/agent/pi/protocol.go:91-93`) — the past tense, `⏳ Контекст сжат` (`internal/ui/telegram/wording.go:245`) — at the moment compaction *begins*. `compaction_end`, where pi says whether the compaction finished, was cancelled or failed, has no case in `reportConcept` at all: the event is dropped. So a compaction that never completed reaches the reader as one that completed. Three identical messages with nothing behind them is exactly what this shape produces; the wait was real, the answer never was.

## Measured: the clock cannot decide this

Journal 2026-11-06 05:13 → 2026-11-07 06:31, 254 139 activity marks (the script is kept beside these artifacts as `silence_measure.py`):

| gap between what pi said | longest | count |
|---|---|---|
| `message_start` → the first thinking block lands | 186 s | 572 |
| `message_start` → `message_end` (one model call, silent) | 193 s | 815 |
| `tool_execution_end` → the next one | 239 s | 220 |
| a report block → the next `turn_start` | 622 s | 8 |
| a tool-call block → its `tool_execution_end` | 1480 s | 576 |

Silence of this size is the agent working: a model call with a big context says nothing for three minutes, and a tool says nothing for twenty-five. Any "pi went quiet, therefore the client is broken" rule calibrated against these numbers would either mis-fire constantly or sit above half an hour and stop being a check at all. A wait can be bounded only by something that knows what kind of request it is waiting for. Hence two classes of request rather than one ceiling, and one clock per long operation instead of a timer per request (design.md, Decisions 1-3 and 9).

The same table says the present ceiling is wrong beyond the compaction: an ordinary model call on this machine goes silent for 186 s, longer than the 120 s that a prompt send is held to.

## What changes

- **Two classes of RPC in the adapter, named at the place that sends.** `Send` keeps today's ceiling for the requests pi answers from its event loop (`get_state`, `get_commands`, model and session reads) and stops carrying the ones that can legitimately wait minutes. `Prompt` and `Compact` move to an awaiting class: no per-request ceiling, the caller's context and the process ending close the wait, and one written backstop against a model server that hangs mid-summarization — measured durations sit under four minutes (research.md §5), so the backstop is a safety net for a dead socket, not a limit on honest work, and a report says so if it is ever reached.
- **A compaction is a known wait, not silence.** The manager keeps a clock per session from the moment pi announces a compaction until it ends; the clock drives the reports below and is what `sendPrompt` consults before replacing a client. One clock, one owner.
- **A compaction is reported at both ends, in the tense of the stage it is in.** `compaction_start` names the concept `context_compacting` — "compaction started, this takes minutes, the agent is still working" — and `compaction_end` names `context_compacted` (with the interval the bridge measured), `context_compaction_cancelled`, or `context_compaction_failed` carrying pi's own `errorMessage`. `compaction_end` stops being a dropped event.
- **A wait that outlives three minutes says so.** The compacting concept again, with the elapsed time, on the same silent collapsed report path, so a long compaction is a known wait rather than a silent one. That follow-up is the sentence that names `/stop`, because pi really does cancel a compaction in flight (`agent-session.js:1989-1999` calling `abortCompaction` at `:2378-2381`) and a reader who has been waiting eleven minutes deserves to know. Telegram asks for no more than one message per second per chat (`core.telegram.org/bots/faq`) — one message every three minutes is nowhere near it.
- **A dead pi process releases the senders that wait on it.** Today nothing does: `Start`'s exit goroutine runs `onExit` only (`internal/agent/pi/client.go:142-151`), `handleLine` resolves a pending request only from a line on stdout (`:175-219`), `Stop` (`:254-267`) only signals the child's group, and no process-gone error exists in the tree. A send into a process that has died waits out the ceiling, which is the only reason the recycle path looked load-bearing. It contradicts a requirement already in force (`telegram-bridge`, "Detect agent process death": «returns a process-exited error to the caller instead of blocking until the request timeout»), so it goes in red-first, and it is the precondition for removing the ceiling: an unbounded wait is only safe when death ends it.
- **The recycle in `sendPrompt` stays, and narrows.** It fires when the process is gone, when the client was stopped, and when the backstop was reached — never while the session's compaction clock is running — and the log names which of the three it is.

## Out of scope

- **The semantics of `/stop` and `/reboot`, and the `abort` call.** `emergency-stop-for-runs` owns them, and its proposal (`:32-34`) and research (`:53-54`) measure the same ceiling from the other side: an `abort` whose answer only arrives when the session idles. This change leaves `Client.Abort` exactly where that change expects to find it, and only names `/stop` as the way out of a wait.
- **pi's own compaction settings.** Already retuned by hand on 2026-11-07: `~/.pi/agent/settings.json` `reserveTokens` 127144 → 90000, `keepRecentTokens` 4000 → 20000, backup `settings.json.pibot-bak-20261107-061827`. That lowers how often a compaction happens; it does not make one shorter. The new threshold is 172 144 tokens, and the session that was stuck held 135 415.
- **The `onProcessExit` run-finalisation and the restart-on-death path**, beyond the release of waiters above.

## Affected specs

- `telegram-bridge` — ADDED: an answer the agent is still working on is not a failed send; ADDED: a long wait announces itself and shows what it measured; MODIFIED: "Detect agent process death" now also requires the waiting requests to be released.
- `agent-stream-reports` — ADDED: a long operation is reported at both ends, in the tense of its stage; ADDED: a wait that keeps going keeps saying it is a wait.

## Affected code

`internal/agent/pi/client.go` (the two classes of wait, the release at process end), `internal/agent/pi/protocol.go` (the compaction concepts and the end-event mapping), `internal/contract/content.go` (the three new kinds, the measured interval on `ReportInfo`), `internal/pi/protocol_bindings.go` (the new error identity), `internal/pi/manager.go` (the session's compaction clock, the follow-up, the `sendPrompt` condition), `internal/ui/telegram/wording.go` (four sentences, the elapsed rendering), and the tests those files already carry.
