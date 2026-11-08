# A prompt the agent handled never opens a run

## Why

The Master's report of 2026-11-06: «написал сообщение в бота, но оно, кадется не дошло». The message did
reach the bridge and never reached the agent. The journal of chat 123456789 wrote the whole shape:

- `10:10:45 stage=dispatch → stage=park detail="/search-config"` - the reader tapped the command control on
  the sessions screen while a run was going, so the prompt went to the per-chat queue.
- `10:11:05 emit run_error chat=123456789 draft="1" text="Request was aborted"` - the run before it ended, and
  the queue handed the tapped command over: `10:11:05 trace ... stage=handoff detail="/search-config"`.
- `10:11:05 emit run_block ... Detail:/search-config requires interactive mode` - the agent refused to run the
  command. It never sent `agent_start`, `agent_end` or `agent_settled` for it.
- `10:12:31 trace ... stage=park detail="Продолжай, пишу тебе как раз из телеграм"` - the reader's next message
  parked behind a mark nothing would ever clear.
- `10:13:24` the reader asked `/status` and the bridge answered «⏳ running ·
  /media/brom/storage/Projects/personal/pibot» while the agent had been idle since 10:11:05.

The mark is the bug. `Manager.SendPrompt` (`internal/pi/manager.go:1141`) sets `s.Status = "running"` before
it sends, and never asks what the answer said. pi answers a `prompt` with `data.disposition`, and its docs state
the rule without ambiguity: "If it is `handled`, no run started for this prompt, so don't wait for
`agent_settled`" (`docs/rpc.md:67`). Measured against the managed release 1.5.0 on this machine on 2026-11-06:

| prompt | the agent's answer | events for that prompt |
| --- | --- | --- |
| `/model` | `{"disposition": "started"}` | `agent_start`, `turn_start`, `message_start` follow |
| `/search-config` | `{"disposition": "handled"}` plus `extension_ui_request` notify "/search-config requires interactive mode." | none |
| `ping` while `/model` was going | `success: false`, error "Agent is already processing. Specify streamingBehavior ('steer' or 'followUp') to queue the message." | n/a |

So a prompt the agent handled leaves the chat marked running, and every later reader message parks forever:
the bridge is silent by its own bookkeeping, not by the transport. The `🛁` notice the Master saw earlier the
same morning sits in the same family - the bridge reporting a run that the agent had already stopped being part of.

## What changes

- The bridge reads the answer it is given. A prompt whose disposition is `handled` did not open a run, so the
  chat is not running: the mark the send put up comes back down, the reason is logged, and the per-chat queue is
  drained like it is after any other ending.
- A prompt whose disposition is `started` - or whose answer carries no disposition at all - keeps today's
  behaviour: the mark stands until the run's own terminal event clears it.
- The parking rules do not move: a prompt that arrives while a real run is going still waits, and a prompt whose
  send failed still waits. What changes is only that a phantom run stops holding them.
- A shutdown that drops a queued prompt says so. Landing the fix measured one loss the same morning this change
  could not otherwise explain: the reader's message of 10:12:31, which had parked behind the phantom run, went down
  with the old process when the daemon restarted at 11:44, and the journal never named it. A queue lives in that
  process' memory, so whatever it holds at shutdown is gone; the journal now writes the loss out before the
  sessions end.

## Not in this change

- Steering a running run (`reader-text-steers-the-run`) - it replaces the default of waiting with joining the run
  in flight, and it is a feature, not this defect.
- Which commands the sessions screen offers. The tap here was a command from the reader own installed package
  that needs interactive mode; the bridge cannot know that in advance - measured on the 17-command capture of
  2026-11-06, `get_commands` answers `name`, `description`, `source` and `sourceInfo`, and nothing says whether
  a command runs in RPC mode. That limit is written down in design, not papered over.
- A watchdog for a run whose process stops answering events at all: `Abort` (`internal/pi/manager.go:1433`) and
  the process-exit path already clear the mark for the cases they see.

## Impact

- Affected specs: `prompt-steering` (two added requirements: the handled answer, and a shutdown naming the
  prompts its queues drop).
- Affected code: `internal/agent/pi` (read the disposition out of an answer), `internal/pi` (`SendPrompt` and the
  queue drain it shares with the run ending, `CloseAll` and the step that names what a queue still holds).
- Affected tests: one red-first regression in `internal/pi`, one unit test over the two captured answers, two tests
  over what a shutdown writes out, and one over the one-line helper the two prompt log lines now share.
- Unaffected: the draft lifecycle, the queue order, the terminal events of real runs, the reader's wording (the
  refusal already reaches him as an agent-notice block, which is what 10:11:05 delivered).
