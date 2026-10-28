# Design

## Context

Streaming is delivered via the Telegram Draft API: a single ephemeral draft is
built in place and finalised with `sendRichMessage` when the run completes
(the `agent-message-streaming` capability). The draft is an ephemeral ~30-second
preview, so finalisation is what makes the run persist. Previously the manager
only finalised the draft on a normal `agent_end`; a process death left the draft
unfinalised and the run lost.

## Client: process-exit is an event, not a hang

`internal/pi/client.go` already wires `SetOnExit` via `cmd.WaitDelay`/`SIGKILL`.
Today `Wait()` is called only to await completion and the exit handler is used
for cleanup. Two changes make death observable to the manager:

- `Wait()` invokes the exit handler (`onExit`) whenever the process exits, so a
  death during a `Send` is reported through the same path as a normal exit
  rather than hanging until the 30-second timeout.
- `Send()` returns the sentinel `errProcessExited` when the process has already
  exited, instead of blocking on the timeout.

## Manager: finalise on death, notify when nothing was sent

`internal/pi/manager.go` gains a per-run `notify func(string)` callback (set by
the bot via `SetNotify`) used only as a fallback when there is no draft to
finalise.

`onProcessExit` runs when the process dies:

- If a draft is in flight (`draftID != ""`), finalise it with
  `sendRichMessage`, appending the accumulated thinking + tool blocks. The
  accumulated blocks are exactly the partial output the user should see.
- If no draft is in flight (the process died before any prompt was sent), send a
  plain text message via `notify` explaining the agent is unavailable.

`draftID` is the reliable "run in flight" signal (unlike `status`, which races
with `SendPrompt`).

## Do not re-queue in-flight prompts

`SendPrompt` previously appended a prompt to the pending queue when the process
had died, to be retried after a restart. A dead process cannot run it, so the
retry is wrong — the death notification covers delivery. `SendPrompt` no longer
appends to the queue when the process is dead.

## Tests

- `onProcessExit` finalises an active draft and does not notify.
- `onProcessExit` with no active draft sends a fallback notification.
- `SendPrompt` does not queue a prompt when the process has died.
- Existing status-transition tests remain green.
