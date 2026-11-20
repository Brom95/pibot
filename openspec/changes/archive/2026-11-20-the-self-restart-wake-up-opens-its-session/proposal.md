# Proposal

## Why

A session that ends its own host does so in order to keep working on the code the machine has just installed. Twice today that
act ended the process and then failed to bring the conversation back: the bridge tried to wake it and could not, so the wake-up
sat owed and the next thing that moved the conversation was the reader typing a message (journal, 2026-11-20 14:54:31 and
15:11:14):
  self-restart wake-up for chat=123456789 could not open its session (the harness raised for
  /media/brom/storage/Projects/personal/pibot answered no usable read of itself, twice); the wake-up stays owed to the next …
Today alone `service_journal` counts 7 lines matching "self-restart wake-up"; "could not open its session" appears 5 times
since 2026-11-18. The raise probes the fresh host with `answersAStateRead` -> `cli.SessionInfo` bounded by `probeContext
(internal/agent/pi/live.go)`; two unusable answers end the raise as errNoUsableRead (live.go:202).

The same night showed a second face of the same series. The reader measured it directly: after a restart the context status
did not change. Read from the machine, it is not a reporting artefact - no new session file exists for either mechanism. The
conversation has one session record today, 2026-11-20T08-05-26-028Z_01a1f7fd-…jsonl, written at 18:27, and the ordered
hand-off at 14:27 and the self-restarts at 14:54 and 15:11 all continued that one session id. So a run ordered as "the
session that comes after this one" resumes the transcript it was ordered from, and the promise that separates a session that
changes code from one that checks it is not what the machine does.

## What Changes

- The self-restart wake-up either opens the session or says so to the reader and to the work record; a wake-up left owed is
  not a silent state a conversation sits in.
- The raise answers one measured question before it gives up: which read of the harness refused, and how long a freshly
  raised host takes before that read answers at all.
- The hand-off and the self-restart say plainly which session identity they continue and which they open, and the spec says
  the same, instead of promising a fresh session and delivering the same transcript.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-host-restart` — the self-restart wake-up and what happens when the raised process answers no usable read, and the session identity the successor of an ordered hand-off actually works in (what `change-work-continuity` promises for "the session that comes after this one" is kept whole by this capability, so it carries no delta of its own).

## Impact

- `internal/agent/pi/live.go` (the raise, `answersAStateRead`, `errNoUsableRead`, `probeContext`), `internal/manager`
  (self-restart exit, wake-up owed, the chat line about it).
- The reader-side act that makes any Go fix live: `install.sh --allow-restart` with a rebuilt binary.
- Live readings this change must quote rather than assert: `service_journal` counts, session-record identities before and
  after a restart, and the probe timings of a freshly raised host.