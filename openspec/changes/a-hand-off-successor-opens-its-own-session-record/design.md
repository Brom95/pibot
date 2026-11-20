# Design

## Decision 1: opening a fresh session is a capability the harness may answer, not a step of raising it

The centre reaches a harness today through `HarnessLauncher` (Raise / Release / Revive). Asking for a session of
one's own is a different question - an older RPC, a probe host with no live client, or a host resumed for another
reason cannot answer it - and the act must be able to say so. So the ask is declared apart:
`agent.FreshSessionOpener { OpenFreshSession(ctx, conv, parentSession) error }`, implemented by the pi launcher (it
calls the existing `Client.NewSession`, the `new_session` RPC with `parentSession`). The ports design table names
the shape - `FreshSessionOpener: {"OpenFreshSession"}` - and the test that checks each port declares one shape
refused the new port until it was written there.

Alternatives considered: widening `HarnessLauncher` with the method (rejected - it would force every harness,
including the centre's own `centreHoldsNoAgent`, to answer a question it cannot, and the manager would lose the
distinction between "no such ask" and "the ask failed"); and having the manager reach the pi adapter directly
(rejected - the centre holds no adapter type today and the hand-off test would stop being the centre's test).

## Decision 2: the ask is made before the ordered prompt is delivered

The order of the two is what makes a new session observable rather than assumed. `handOffOrder` spends the recorded
order, revives the host, asks for a record of its own, and only then reads which record the fresh process works in
and delivers the command. The fixture counts the prompts standing at the moment of the ask (`promptsBefore`), so
"before the ordered prompt" is a measured fact in the test and not a comment about intent.

## Decision 3: a harness that cannot answer says so, and the continuation keeps its own words

A refusal (an RPC answering `unknown command new_session`) and an absence (a harness that does not carry the
capability) are each named in the journal, and in both cases the ordered command is still handed to the fresh
process exactly once and the successor is reported as working in the record it stands on. The change does not
quietly fall back to the old behaviour: the fallback is stated, so the reader can tell a new session from a
continuation without reading the transcript. The identity wording written in the-self-restart-wake-up-opens-
its-session - the continuation sentence may not claim a new session - is re-used rather than rewritten.
