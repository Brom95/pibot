# Design

## The two endings of an ask

The closing ask is a prompt, and pi answers a prompt when the turn it opened finishes
(`agentpi.ClosingAskCommand` records the measured lateness that made it a prompt). So the bridge's ask has two
endings that are easy to confuse, and the code currently handles only one:

- the **run** ends — the 30 s of grace expire (`closing ask brought no continuation`), the held ending is
  finalised, the reader gets his outcome line;
- the **turn** ends — pi finishes the work the ask opened and answers the `prompt` frame the bridge still
  holds outstanding.

At 20:16:29 the first happened. The second did not happen until `/stop` cut it at 20:20:52. In between, the
session was busy with the bridge's own abandoned request.

## The cut already exists

`internal/pi/emergency_stop.go` already carries the machinery: a cut (`abort` frame, then the frame that
releases a parked dialog), a verdict vocabulary (`acknowledged` / `unacknowledged` / `nothing_in_flight` /
`refused`), a bound that travels in a field so a test can write `Milliseconds(n)` (`defaultCutWait`,
`setCutWait`), and a valve that refuses to cut while the session's compaction clock runs
(`Session.cutValveOpen`, `compactionStarted`). Reusing it is the point: a second, softer "kind of cancel"
beside the one the reader's `/stop` drives is exactly the two-readers-of-one-shape this project refuses.

## Decisions

**D1 - the grace-expiry branch ends the turn it was waiting on.** The bridge asked for an answer within 30 s,
got none, closed the run and said so out loud. Leaving the turn alive contradicts the sentence it just spoke:
the reader was told nothing is coming, and the session then spends minutes producing exactly that. The cut is
asked for with the same bound and reported with the same verdict vocabulary; the reader's line is unchanged,
because the outcome he reads is about the answer he did not get, not about plumbing the bridge cleaned up.

**D2 - the compaction valve guards it, unchanged.** Eleven minutes of local summarising cannot be resumed, and
the reader's complaint about his own run is not permission to throw away another conversation's finished work.

**D3 - one tmp name per write, one writer at a time.** `StoreLedger` serialises the whole write-and-rename and
renames a name that carries the writer's own identity, so two saves cannot rename one file. The dialog ledger's
`saveLocked` uses the same helper: two spellings of one rule is how the second one ends up unwritten.

## Rejected

- **Waiting for the ask's turn instead of closing the run.** The reader already has his outcome line; a bridge
  that reopens it later would be telling the same chat two endings of one run.
- **Leaving the turn and telling the reader his next message waits.** Honest, but it asks the reader to babysit
  a turn the bridge started and abandoned; the bridge can end its own request.
- **Dropping the closing ask.** The 30 s of grace catch real answers - `agent resumed the held run` at 20:15:59
  is that path working, and it is what an answer nearly finished deserves.
