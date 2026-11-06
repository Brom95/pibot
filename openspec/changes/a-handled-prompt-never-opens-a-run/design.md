# Design

## D1. The answer is the evidence, and the answer already carries it

`pi` documents `data.disposition` on the `prompt` response (`docs/rpc.md:57-69`,
`docs/rpc-commands.md#prompt`) and gives the client its meaning in one sentence: `handled` means no run started,
so do not wait for `agent_settled`. The bridge is the client that ignored it. This change reads the field and acts
on the documented meaning, and adds no private guess about what a run looks like.

Measured values on this machine, 2026-11-06, managed release 1.5.0, one scratch `pi --mode rpc` in `/tmp`:

- `started` - the run opened, events follow.
- `handled` - an input handler consumed the prompt, no run, no events at all.
- `success: false` with "Agent is already processing..." - the agent is busy, and only `steer`/`followUp` may join
  it. The bridge already parks on a failed send, and that stays.

`queued` exists for `steer` and `follow_up` (`docs/rpc-commands.md`). This change reads `handled` only and treats
anything else as today. `reader-text-steers-the-run` will want `queued`, and it will find the reader helper here.

## D2. What "no run started" does to the state

`SendPrompt` raises the mark, then sends. When the answer says `handled`, the mark is undone on the spot: the chat
is idle, the reason is logged with the command that produced it, and the per-chat queue drains the way it drains
after a run ends. No draft needs closing: a draft is opened by `startStream`, which runs on `agent_start`, and no
`agent_start` arrives for a handled prompt - measured above, nothing followed.

The reader is not left without a word. The refusal travels as the agent-notice block the agent itself sent (the
10:11:05 line in the journal delivered it), so this change adds no wording of its own.

## D3. One drain, not two

The drain that `finalizeRun` does today (`internal/pi/manager.go:2039-2051`) becomes the shared step both paths
call, so a handled prompt and an ended run hand the next queued prompt over identically and no second copy of the
handoff appears (AGENTS.md "Remove duplication"). The order of the queue and the one-prompt-at-a-time step stay as
they are: this change does not make the drain recursive, and a chain of prompts still walks one ending at a time.

## D4. Why not a timer

A bounded deadline that clears a mark when no event arrived would also fix the symptom, and it was rejected:
- it invents a number the agent's own protocol never gave, and a slow model with a long tool call would trip it;
- the evidence needed is already in the answer the bridge threw away, and the docs name it;
- the two real holes of this family already have their own paths (`Abort`, process exit) that do not guess either.

## D5. What the reader loses, stated

The bridge still cannot tell, before sending, that a command needs interactive mode: measured on the 17-command
capture of 2026-11-06 (`internal/bot/testdata/live_pi_commands_2026-11-06_after_extensions_removed.json`), every
row carries `name`, `description`, `source`, `sourceInfo` and nothing else. So a tap on such a command still
produces the agent's refusal. What stops happening is the silence after it: the chat goes back to idle, the next
message reaches the agent, and the reader's own queue drains. Making the sessions screen honest about which
commands run in RPC mode needs something `get_commands` does not answer today, and is left as a named limit for a
change that can ask for it upstream.

## D6. Where the reading lives

`internal/agent/pi` owns protocol shapes, so the disposition reader and its two named values live there next to
`PromptCommand`, and `internal/pi` asks the question of an answer instead of parsing a map itself. No other
package names the string.

## D7. A dropped prompt is written out by the layer that holds the queue

The queue type is the centre's (`internal/manager/queue.go`) and `Session` is where a chat owns one, so the loss is
named in `internal/pi`, at `CloseAll` - the one place where both session pools are in reach at once and where
nothing has been torn down yet. The bridge keeps the wording the reader sees: it already sends the notice for a run
the drain window cut short, and a prompt that was never started is a different fact. Putting that sentence in the
bridge would have it claim a queue it cannot see.

The read asks for the session lock with `TryLock` rather than waiting for it. The queue is documented as safe only
under that lock, and a send holds the lock for as long as the agent takes to answer, so waiting would let a slow
agent stall a shutdown. A queue that could not be read is logged as such: at shutdown an unreadable queue lost
whatever it held just as an empty one appeared to, and silence is the failure this step exists to end.
