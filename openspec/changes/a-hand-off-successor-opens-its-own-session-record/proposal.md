# Proposal

## Why

The hand-off exists to separate the run that changes code from the run that checks it. Measured live on 2026-11-20 in
chat 123456789, the mechanism did half of that: the order was written at the run's ending, the host was ended with one
signal, a fresh process was raised, and the ordered command was handed to it - and the successor landed on the same
session record as the ordering run. The journal said it in its own words:

  session hand-off chat=123456789: the successor works in the same record that ordered it:
  /home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-20T08-05-26-028Z_01a1f7fd-
  ...jsonl

That file was 8 063 533 bytes when the successor began, and it is still the only record of that conversation for that
day. The reader asked for a new session, and what he got was the same context with a new process id - the size meter
unchanged, the separation the mechanism exists for absent.

## What Changes

- The order one run places for its successor carries what the reader named: a new session record, the harness
  equivalent of the `/new` command, reachable by a call the session makes itself (`start_next_session`) rather than
  by the reader restarting something.
- When the bridge raises the fresh process for an armed order, it asks that process for a new session (`new_session`,
  RPC) with the ordering record named as its parent, before the ordered prompt is delivered.
- The conversation is bound to the record the fresh host reports - which is now a new one - and the report and the
  wording name it: a successor working in a record of its own, with the ordering record as its parent.
- The case that cannot ask (a harness that answers no such command, or refuses it) keeps the continuation it has
  today, and says that it is a continuation. No case is left to guess which of the two happened.
- Nothing changes about the ordering itself: armed at the call, written at the run's ending, one order ends one host,
  the chain bounded by its window.
## Capabilities

### New Capability
*(none - the obligation already lives in a spec this repository keeps.)*

### Modified Capability
- `agent-host-restart`: the fresh process raised for an ordered successor is asked to open its own session record,
  naming the ordering record as its parent, before the ordered command reaches it; a harness that answers no such
  ask or refuses it says so, and the successor keeps - and is reported as keeping - the record it stands on.

The continuity of the work across the hand-off (`change-work-continuity`) is untouched: the row a successor is
briefed with, the chain window and the one-order-ends-one-host rule all stand as that spec already writes them.
## Impact

- `internal/manager/session_handoff.go` - the act that raises the fresh process, asks it for a record of its own, and
  binds the conversation.
- `internal/agent/live.go` - the port a harness may answer: opening a fresh session is a capability of its own,
  because not every harness has one and the centre must be able to say that.
- `internal/agent/pi/live.go`, `internal/agent/pi/client.go` - the door that asks the harness for a new session
  (`Client.NewSession` at client.go:839, which no hand-off path called).
- Tests: the hand-off cases in `internal/manager/` (the successor identity, the refusal, the harness with no such
  ask) and the fixture that models a host moving to a record of its own only when asked.
- No new door for the model: `start_next_session` already answers the ask; what changes is what the bridge does with
  the order it carries.
