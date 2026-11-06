# Reader text joins the run that is already going

## Why

The Master's requirement of 2026-11-06: «я хочу, чтобы то, что пишет пользователь попадало в агента или
обрабатывалось агентом ASAP, а не ставилось в очередь».

What the code does today, read off this tree: `internal/bot/bot.go:3125` hands every reader message to
`Manager.SendPrompt`, and `internal/pi/manager.go:1155-1162` asks the session state: when the session is
`running`, the prompt is parked (`s.queue.Park`) and the reader gets nothing back but a log line
(`Trace(ctx, chatID, "park", text)`). It is delivered only after the run completes
(`internal/pi/manager.go:2046`). The main spec says the same thing as a rule: `openspec/specs/prompt-steering/spec.md`
"Queue a prompt when the agent is busy" - "appends the prompt to a per-chat queue and delivers it when the
current run completes".

The kernel offers a shorter path that this bridge never takes. pi's RPC `prompt` accepts
`streamingBehavior` while a run streams, and the `steer` command exists for exactly this: «"steer": Queue the
message while the agent is running. It is delivered after the current assistant turn finishes executing its
tool calls, before the next LLM call» (`docs/rpc-commands.md:20-27`, measured against the managed release
1.5.0 on 2026-11-06). pi answers `steer` immediately with `data.disposition` (`docs/rpc-commands.md:61-66`).
So the reader's words can reach the model inside the run that is going, at the next turn boundary, instead of
waiting for a run that was measured at 22 min 14 s, 25 min 09 s and 25 min 17 s long
(`goal-extension-carries-long-runs` proposal, withdrawn on 2026-11-06 and kept in
`archive/2026-11-06-withdrawn-goal-extension-carries-long-runs`). Those three runs were driven by the goal extension
this project no longer ships, so the numbers are read as what a long run costs a reader who cannot interrupt it, not
as a promise that a goal extension returns.

Measured on the live journal of 2026-11-06, the cost of the present shape: between 05:0x and 07:08 the reader
sent `/stop` and free text twelve times (update ids 988562289-988562313). Free text sat in the per-chat park;
`/stop` was reached and answered with "🛑 Stopping agent..." while the run kept going, so the reader's own
words about the situation arrived, to the agent, after the situation had moved on.

## What changes

- A reader message that arrives while his chat's run is in flight is handed to that run as a steering message
  (pi `steer`), so the model reads it after the current turn's tool calls and before the next model request.
  This replaces the default of parking it until the run ends.
- The per-chat queue stays, demoted to what it is for: where steering is refused, where the session is not
  running, and where the send itself failed. `prompt-steering` is amended to say so, not left contradicting
  the bridge.
- Chat controls (`/stop`, `/restart`, `/reboot`, `/status`, `/new`, `/compact`) stop sharing a worker with the
  reader text they are meant to cut. They are recognised before the prompt lanes and worked on a lane of their
  own, so a control is reached while a prompt is still being handed over. (This change only unblocks the
  handling; what a stop does is `emergency-stop-for-runs`.)
- The reader sees, in the run's own status line, whether his words joined the run or are waiting for it. No
  new message per message.
- One measured number is the acceptance criterion: seconds between the update arriving and the agent holding
  the text, while a run is in flight, quoted in the task that measures it.

## Impact

`internal/pi/manager.go` (the prompt path and the session state it consults), `internal/agent/pi` (a steer
command beside `PromptCommand`), `internal/bot/bot.go` (lane routing for controls), `internal/manager/queue.go`
(the park fallback). One spec, `prompt-steering`, is amended; `telegram-bridge` grows one requirement about
the control lane. No new command, no new keyboard row.

## Relationships

- `emergency-stop-for-runs` owns what `/stop` and `/reboot` do to a run and to the process. This change owns
  how fast a control and a reader message reach the thing that has to react. Neither duplicates the other:
  that change is blocked on this one for reaching `/stop` at all, and this change names no new stop semantics.
- `goal-rides-the-agent-loop` kept a run from chaining itself into a second run. That change was withdrawn on
  2026-11-06 (its archive directory is `2026-11-06-withdrawn-goal-rides-the-agent-loop`), and no goal package is
  installed: `pi list` answers only `npm:pi-unsloth-webtools` and `npm:@juicesharp/rpiv-ask-user-question`, and this
  repository ships no goal code (`git ls-tree -r HEAD` names goal only under `openspec/changes/archive/`). So the
  interaction is dropped rather than worked: reader steering lands in a run the reader started, and nothing on this
  machine chains a second run behind it. The goal history files the old plugin left under `~/.pi/agent/pibot/goals/`
  are dead records for this change.
- `carry-agent-questions-to-the-interface` carries agent questions the other way. A steered answer to an open
  question keeps travelling on the answers lane it already uses; this change does not move it.
