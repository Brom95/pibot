# Durable run ledger, restart announcement, bounded resume

## Why

A restart - drained, timed out, or SIGKILLed - erases the only record of what a run was doing.
Persisted today: the poll offset (`pibot-poll.json`) and the chat-to-directory/session binding
(`pibot-state.json`). The run itself - its identity, what it had already accumulated, whether its
answer was sent, which agent session file held its context - lives only in memory
(`bufferStates[chatID]`). So after `19:04:25 systemd: pibot.service: State 'stop-sigterm' timed out.
Killing.` the new daemon cannot say what was lost, cannot deliver what was already written, and
cannot pick the work back up. Telegram already protects the incoming half: "Incoming updates are
stored on the server until the bot receives them either way, but they will not be kept longer than
24 hours" (core.telegram.org/bots/api), and the bridge resumes from its persisted offset. What is
unprotected is the agent half - and that is where the answer lives.

Prior art agrees that this is the decision to make deliberately: the checkpoint-and-resume pattern
for long-running agents (agentnative.dev, 2026) keys a durable checkpoint store by a stable run
identifier, snapshots at step boundaries, keeps a pending-writes ledger so only unfinished work
re-runs, wraps externally visible operations so their results are read back from the store instead
of re-executed, and warns that "code in the interrupted node that ran before the interrupt call
executes again on resume". It also says to skip all of this below roughly a minute of work - pibot
runs last minutes to hours, so this is squarely the case where it applies.

## What Changes

- A **run ledger**: one append-only record per run, keyed by a run identifier, written before the
  agent receives the prompt, snapshotted at content boundaries, and updated when the answer is sent.
  It carries the session file path, the accumulated answer content, and the Telegram message id of
  the delivered answer.
- **Startup reconciliation**: records left unfinished are marked interrupted, their persisted content
  is delivered silently, and one notifying line per affected chat says the run was cut by a daemon
  restart and that the answer was not finished.
- **Restart notice to the agent, as the trigger**: the party that actually lost state is the agent, so
  the restart fact and the ledger's tail of the unfinished answer are delivered *into its own resumed
  session* — and that one prompt is what starts the continuation, at startup, without waiting for the
  chat to say anything. The chat receives no bridge message about the restart: the continued work is the
  signal. A run that cannot be continued is recorded in the ledger and the journal, not narrated.
- **Data over prose, agent over pi**: the bridge hands the resumed agent a structured account of the
  interruption and composes no message for anyone to read; the harness adapter chooses how those facts
  enter that agent, and the agent decides what to do and what to say. The ledger, the reconciliation and
  the continuation limits live in the bridge and reach the agent only through the existing `Harness`
  adapter boundary (`internal/pi/manager.go`, documented for future harnesses), so replacing pi with
  another agent needs only an adapter that can reopen a recorded session.
- **Bounded resume**: an interrupted run is continued at most once, by loading the recorded session
  transcript (`switch_session`, pi docs/rpc-commands.md) and, after the notice, sending one
  continuation prompt. The original prompt is never re-sent. The bridge's only door is the RPC
  `prompt` command (rpc-commands.md exposes `prompt`, `steer` and `follow_up`, and no system- or
  custom-role injection), so the notice carries an explicit bridge prefix instead of pretending to be
  the user's words.
- MODIFIED `Do not re-queue prompts in flight at death`: the no-replay rule stands; a continuation is
  a new prompt into the recorded transcript, not a queued copy of the old one.
- MODIFIED `Restart transparently after a death`: a restart with nothing unfinished stays silent; a
  restart that finds an interrupted run announces it. The silence was the right default while there
  was no way to know which case it was.

## Impact

- `internal/bot`: run identifier, ledger writes, reconciliation at startup, resume gating.
- `internal/pi`: resume path that binds a chat to a recorded session file before the first prompt.
- `internal/config`: state path for the ledger file.
- Interaction with `pibot-daemon-restart-drain`: the drain's timeout announcement gets content that
  survives a kill instead of content that only exists in RAM.
- Telegram traffic: at most one extra notifying line per interrupted run.
