# Proposal: emergency /stop and /reboot that cut at once

## Why

The Master reports that `/stop` no longer stops the agent immediately, and says it should behave like an emergency stop button. Today the command is an ordinary command in the update-handling path: it is handled after the update is parsed and dispatched, and the abort it performs is conditional. Measured: `internal/bot/bot.go:3098` dispatches `case "stop": return b.stopRun(ctx, msg.Chat.ID)`, and `internal/pi/manager.go:1369-1389` is `Manager.Abort` which returns early when the session status is not `running` and otherwise calls `s.Client.Abort(ctx)`.

This is a stop-button design question, not a single bug: what has to be proven is how much time the daemon spends between the update arriving and the agent process being told to stop, and where that time comes from - the bridge queue, the conditional abort, or the agent program's own abort semantics.

## What changes (after the measurement)

- The command stops being an ordinary chat command: it is recognised before the run-specific handling, so a chat that is busy streaming still takes the command.
- A stop is remembered per chat even while the daemon is mid-delivery, and the pending stop is applied to the run that is in flight rather than only to a session found in the `running` state.
- The stop reports what it did in one line: which run was stopped, and what happens to the draft that was mid-delivery.
- Research first, per `AGENTS.md`: read pi's own abort semantics (`internal/pi/vocabulary.go`, pi RPC docs) and the Telegram side (callback and message updates racing a long edit) before changing anything.
- `/reboot` becomes an emergency control: it ends the run in flight with no grace phase and no wait for delivery, closes that run's record as cut, and asks for the process to be replaced immediately afterwards. The Master chose the hard axe deliberately - a button that waits is not an emergency control.
- `/stop` keeps the same axe over the run: it ends the run in flight now rather than at the next convenient boundary, and reports what was cut and what happened to a draft that was mid-delivery.
- `/restart` stays the soft path already built: a restart the centre holds behind the run's record, for the case where the answer should still reach the chat.
- `AGENTS.md`'s standing rule that the daemon is reinstalled after every code edit is removed by this change, with these controls as what replaces it: the daemon is rebuilt when a build is meant to run, and an emergency control reaches the running process without a rebuild at all.

## Impact

The command path in the bridge, the stop path in the centre, and the abort path in the pi adapter. One new user-facing command (`/reboot`) and one emergency row on the keyboard. `AGENTS.md` changes: the standing reinstall rule is dropped and replaced by the emergency controls plus a deliberate rebuild step. A test-first change: the delay is reproduced as a failing test before the design is applied.

Depends on: `layered-module-architecture`, whose centre drain, restart door and restartability declaration this change builds on rather than reinventing. It is worked after that refactoring lands.
