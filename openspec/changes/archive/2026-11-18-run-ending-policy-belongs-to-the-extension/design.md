# Design

## Context

See `proposal.md` - Why. The three sightings the change answers are dated and in the journal: 2026-11-14 19:27:54
(an idle session holding draft "3" when its process exited, replayed every 30 s for 4 min 3 s), 2026-11-17 13:26:05
and 13:29:35 (one accepted self-restart ask ended two hosts), 2026-11-17 13:26:06 (a second, wordless ending
published over a draft whose run had published 2 410 runes one second earlier, and the draft closed `refused` at
13:35:23).

Two repairs are already in the tree and this change does not undo them: the acted record beside the self-restart
marker (`7b28cb6`, `internal/manager/selfwake.go`) and the session's memory of which draft its own terminal event
was for (`endingPublishedFor`, noted in `EmitRunEnd` and `EmitRunError`, `2ff26f1`). What is still wrong is where
the ending fact lives: `endingPublishedFor` is written by the bridge about its own publishing, so it answers "did I
already speak about this draft" and not "did the agent say how its run ended" - and it dies with the bridge process.
The place that decides what an ending means is still the bridge's: `internal/agent/pi/protocol.go` (`EndingKind`,
`EndedWithNoWords`, `EndingCarriesCallAsText`) measures a kind out of the text the agent left, and `retireExitedSession`
(manager.go:974, 1017, 1048) publishes an ending from the fact that a process is gone.

## Goals / Non-Goals

- Goals: the agent side writes down what its run reached, in a record that outlives that process; the bridge reads
  that statement instead of deriving an ending from a death; a death the statement does not cover says so by name;
  every draft gets one ending and one only.
- Non-Goals: no change to when an ending is published (the reader's word, 2026-11-18); the draft id stays
  bridge-allocated (`RunRefs.Next`); the run ledger, the Telegram transport, the draft machine and the ownership of
  the agent process do not move; no second copy of an ending is added to the bridge's own storage, which decision D9
  of `carry-agent-questions-to-the-interface` already refused; no change to what pi's protocol is or to the reader's
  own agent environment (the `harness-boundary` capability stays where it is).

## Decisions

1. **The statement is written into the record the agent keeps about its own conversation.** The extension calls
   `pi.appendEntry("pibot:run-ending", {...})` at its run's end: pi persists a `{"type":"custom",
   "customType":...,"data":{...}}` entry in the session record and emits `entry_appended` on the RPC stream
   (`docs/extensions.md` "pi.appendEntry(customType, data?)", `docs/json.md` "Queue and state events",
   `docs/session-format.md` entry types). One write is therefore both durable and in reach of the running bridge.
   Rejected: a file under `~/.cache/pibot` in the shape of the self-restart marker - it is not tied to the
   conversation's record, needs its own window and cleanup, and leaves the bridge holding a copy of an ending.
   Rejected: the in-memory note as the only source - that is exactly the fact `2ff26f1` lost when the process died.
   Rejected: the RPC UI channel (`notify`) - its payload reaches the reader as prose, and a private fact must not
   travel as a sentence (layer-boundaries: "A transport name is carried as a word or a value, never as a sentence
   the other side reads").
   The direction matches upstream: Pi Durable, shipped by Earendil with Pi 1.0 on 2026-10-01, runs the harness over
   a storage backend and takes the transcript out of process memory, so a supervisor that lost its own process reads
   what happened from that record instead of inferring it
   (research-ending-authority-2026-11-18.md, which names the engines swept and what each returned).
2. **The statement names the agent side's own facts, not the bridge's draft id.** What it carries: which kind of
   ending the run reached, whether it wrote answer words, pi's own stop reason, whether an accepted self-restart ask
   stands for this host, and the moment. The bridge pairs the newest statement with the newest run it holds for that
   conversation, and keeps pairing that way when the statement arrives from a record rather than from a process.
   Draft ids stay the bridge's (`RunRefs.Next`), which `proposal.md` Impact already declared unmoved.
   Rejected: letting the harness allocate the draft id - that moves the ledger, the draft machine and the delivery
   state in one stride for no fact the reader can see.
3. **Nothing waits for the statement.** The reader's word on 2026-11-18 at the question door: the bridge does not
   hold a published answer while it waits for a declaration. Publication keeps its moment - pi's `agent_end` reaches
   the bridge and the ending the adapter measured goes out as it does today - and the statement decides what a
   process death is allowed to do. Consequence, stated plainly: on the live path the adapter's own measurement still
   names the kind, and the statement's authority begins where that path stops. A bounded wait was considered and
   rejected: it costs the reader time to buy a fact the exit path does not need earlier.
4. **An exit asks three questions in a fixed order.** (a) Did this bridge process already publish a terminal event
   for the draft open on that session - the `endingPublishedFor` note, which stays for that one question and nothing
   else? (b) Does a statement cover that run - read in-band from the notice the adapter raises, or, when no process
   is left to ask, from the agent's own record? (c) Neither. The three answers produce three different endings and
   three different journal lines, so a live reading can tell them apart: left alone because it was delivered;
   published from the statement; published with the statement named as missing. Rejected: dropping the note - it is
   the fast path for the case this bridge itself caused, and removing it would put a record read on a path that today
   needs none.
5. **A death no statement covers names itself.** A new name enters the shared vocabulary
   (`internal/contract/run_ending.go`): `RunEndingUndeclaredDeath`, spelled `process_death_without_statement`. The
   bridge publishes the same closing it publishes today - empty words, the draft closed, no replay - with that name
   as the cause, and the interface keeps it as an interruption with a sentence that says the agent's process died
   without saying how its run ended. The reader's word on 2026-11-18: the same closing, the kind named. Rejected:
   leaving the draft to the replay timer - the shape measured 2026-11-14 19:27:54, replaying every 30 s for 4 min
   3 s; rejected: a plain message instead of a draft closing, which would change how the interface keeps a draft.
6. **The durable read rides the port that already asks the record.** `agent.SessionRecords.TurnEnding` already reads
   a bounded 4 MiB tail of the agent's own session record and answers "what did this record's last turn reach"
   (`internal/agent/pi/sessions.go`, `recordTailWindow`). The statement read joins that port with the same window
   and the same rule: a start scans no whole record, because "A restart is not made slower by what a start reads" is
   a requirement of `telegram-bridge` already. Where a statement sits in that tail after the last assistant message,
   the record read answers with it; where none sits, it answers with the kind it measures today.
7. **Only the adapter meets pi's entry shape.** The custom type, the `entry_appended` event and the entry's slots stop
   inside `internal/agent/pi`; the centre receives this project's own concept for a stated ending. The centre's guard
   (`TestTheCentreRaisesNoHarnessOfItsOwn` in `internal/manager/centre_live_harness_test.go`) counts the sites where
   the centre reaches into an implementation's event map, and this change adds none.
8. **A harness that states nothing keeps working.** The adapter's measurement and the note stay as the fallback, so a
   pi started without this extension degrades rather than fails: the last-resort closing still fires, and it is named
   as a last resort. This is the `layer-boundaries` requirement "An adapter without a capability degrades instead of
   failing" applied at the new seam.
9. **The self-restart act stays where it is.** The marker, the acted record and the wake debt under
   `~/.cache/pibot/self-restart/` are durable since `7b28cb6`, and the decision to end a host and to wake a
   conversation reads them, not the statement. The statement carries the same ask's fact so the journal line about an
   exit can name why the process went; no decision moves onto it, so no second source of truth for the act appears.

## Open questions

Both questions `proposal.md` left here are answered, and by the reader at the question door on 2026-11-18: the
statement lives in the agent's own session record (decision 1); the bridge does not wait for it (decision 3); an
undeclared death keeps today's closing and names its kind (decision 5). The draft-id question the proposal raised is
settled by decision 2 - the bridge keeps allocating, and this change says so out loud.
