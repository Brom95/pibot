# Proposal

## Why

The hand-off exists to separate the run that changes code from the run that checks it. Measured live on 2026-11-20 in
chat 123456789, the mechanism did half of that: the order was written at the run's ending, the host was ended with one
signal, a fresh process was raised, and the ordered command was handed to it - and the successor landed on the same
session record as the ordering run. The journal said it in its own words:

  session hand-off chat=123456789: the successor works in the same record that ordered it:
  /home/brom/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/2026-11-20T08-05-26-028Z_01a1f7fd-…jsonl

That file was 8 063 533 bytes when the successor began, and it is still the only record of that conversation for that
day. The reader asked for a new session, and what he got was the same context with a new process id - the size meter
unchanged, the separation the mechanism exists for absent.

## What Changes

- The order one run places for its successor carries what the reader named: a new session record, the harness
  equivalent of the `/new` command, reachable by a call the session makes itself (`start_next_session`) rather than
  by the reader restarting something.
- When the bridge raises the fresh process for an armed order, it asks that process for a new session
  (`new_session`, RPC) with the ordering record named as its parent, before the ordered prompt is delivered.
- The conversation is bound to the record the fresh host reports - which is now a new one - and the report and the
  wording name it: a successor working in a record of its own, with the ordering record as its parent.
- The case that cannot ask (a harness that answers no such command, or a session resumed for another reason) keeps
  the continuation it has today, and says that it is a continuation. No case is left to guess which of the two
  happened.
- Nothing changes about the ordering itself: armed at the call, written at the run's ending, one order ends one host,
  the chain bounded by its window.

## Capabilities

- `agent-host-restart`: the fresh process raised for an ordered successor opens its own session record, and the
  blocked wake-up reaches the conversation it belongs to.
- `change-work-continuity`: the successor of an ordered hand-off is named by the record it works in and the record
  that ordered it, so a later session can tell a continuation from a new session without reading the transcript.

## Impact

- `internal/manager/session_handoff.go` - the act that raises the fresh process and binds the conversation.
- `internal/agent/pi/live.go`, `internal/agent/pi/client.go` - the door that asks the harness for a new session
  (`Client.NewSession` exists at client.go:839 and no hand-off path calls it).
- `internal/contract/content.go`, `internal/ui/telegram/wording.go` - the report kind and the two sentences the chat
  reads: a successor in its own record, and a successor that continued the record that ordered it.
- Tests: the hand-off cases in `internal/manager/` (the successor identity one) and the pi adapter cases naming which
  command the fresh host was asked to run.
- No new door for the model: `start_next_session` already answers the ask; what changes is what the bridge does with
  the order it carries.
