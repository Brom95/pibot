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
  It carries the recorded session reference, the accumulated answer content, and the Telegram message id
  of the delivered answer.
- **Startup reconciliation**: records left unfinished are marked interrupted and acted on at once, and the
  chat receives no message about the restart — no interruption line, no copy of the partial answer, which
  the chat already saw live as a draft.
- **Restart notice to the agent, and nothing beside it**: the party that actually lost state is the agent,
  so the manager tells it, in its own resumed session, only that it was restarted — and that one message is
  what reopens the run for the agent, at startup, without waiting for the chat to say anything. The kept
  content stays in the ledger and the journal; the agent works out what it means from its own transcript. A
  run that cannot be continued is recorded there, not narrated to anyone.
- **Data over prose, agent over pi**: the bridge carries data and composes no message for anyone to read;
  the harness adapter is the one that tells the agent it was restarted, in that agent's own terms; and the
  agent decides what the restart means for its work. The ledger, the reconciliation and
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
