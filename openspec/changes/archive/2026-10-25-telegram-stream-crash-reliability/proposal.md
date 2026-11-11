# Proposal

## Why

The streaming delivery added by the Draft API is not crash-safe. When the `pi`
process dies (crash or user kill) the bot keeps polling a dead process, and its
`Send` blocks on a 30-second timeout whose completion handler never fires, so
the stream stalls. The draft is an ephemeral ~30-second preview, so if the bot
never finalises it the whole run — thinking, tool actions, and the final answer
— vanishes after 30 seconds, even when the agent had already produced a
substantial partial result. There is no way for the user to know the run failed,
and a prompt that arrived while the process was running is silently lost because
the dead process can no longer run it.

## What Changes

- **Detect agent process death.** `Client.Wait` invokes its exit handler
  whenever the process exits; `Send` returns a sentinel `errProcessExited`
  (instead of blocking on a 30-second timeout) when the process has already
  died, so the manager reacts immediately.
- **Finalise the draft on death.** When the process dies, the manager finalises
  the in-flight draft with `sendRichMessage`, appending whatever blocks were
  accumulated (thinking + tool actions) so the user keeps the partial result
  instead of losing it to the 30-second preview expiry.
- **Notify when the process dies before it starts.** If the process exits before
  any prompt was sent, the manager has no draft to finalise; it sends a plain
  text message to the chat explaining that the agent is unavailable instead of
  leaving the user waiting on a draft that expires.
- **Do not re-queue a prompt that was in flight.** A prompt whose process has
  died is not appended to the pending queue (the dead process cannot run it);
  the death notification covers delivery.

## Capabilities

- `telegram-bridge`: the stream delivery becomes crash-safe — the draft is
  finalised on agent death, a fallback message is sent when the process dies
  before starting, and in-flight prompts are not re-queued after a death.
