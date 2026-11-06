# Design

> WITHDRAWN 2026-11-06, the same hour. Read with the refutation at the end of proposal.md: the three candidates
> below all assume the second turn came from inside pibot, and the measurement shows it came from a second `pi`
> process in a tmux terminal, which no guard inside the daemon could have covered. Do not implement.

Nothing here is decided before task 1 names the mechanism. What follows is the shape of the decision, written down
so the diagnosis has something to check itself against.

## D1. The invariant is about the conversation, not the process

A conversation is the unit the reader experiences: one chat, one agent session, one working tree. Two turns at once
break it however they arrive - by the bridge sending twice, by the harness starting a queued turn on its own, or by
a resumed continuation meeting a new message. So the guard belongs where a turn is recognised, not where a process
is started, and it has to cover a turn the bridge did not open itself.

## D2. What the bridge must be able to answer

For every conversation the bridge must be able to say: is a turn running, who opened it, and what is waiting. On
2026-11-06 it could not: at 11:44:08 it recorded a continuation as a `run_start` with empty text, and the reader's
later message produced a turn with no record at all. A guard written only against the bridge's send path would have
missed this, because the send path is not where the second turn came from.

## D3. Where a turn can start unseen, and what would prove each

- The startup reconciliation prompts the agent without a chat message, by design (the spec requirement «Reconcile
  unfinished runs at startup by driving the agent, not the chat»). If it raises no state the dispatch path consults,
  a reader message arriving in that window opens a second turn.
- The harness inside the session can hold a message and start a turn of its own; the bridge sees its events but
  never opened it, so a turn can exist with no bridge record by construction.
- The dispatch path may have sent the second prompt while the session status sat idle after the continuation ended
  or was cut. That reading leaves a trace, and the window searched (11:44:02 to 12:35) carries none - which is
  evidence against it, not proof.

Each reading leads to a different fix, which is why task 1 measures before task 2 is designed.

## D4. The red test

AGENTS.md puts a red test on a bug, and this is a bug: the behaviour already differs from what the reader expects.
The test must reproduce «two turns of one conversation are open at once» against the mechanism task 1 names, so
that before the fix it shows two turns open, and after it shows one, with the second waiting or refused.

## D5. What the reader sees when the invariant is defended

A second turn never happens silently. If the second thing has to wait, it waits in the queue the reader already
knows about; if it cannot be honoured, the bridge says so in the chat with the reason, in the bridge's own words -
the rule the drain notice already follows.
