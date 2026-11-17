# Proposal

## Why

The session that deferred three doors decided it from numbers produced by a script written into `/tmp`, and that
script died with the run; the probes that later proved a hidden door was reachable ran inside one `bash` call and so
were invisible to the instrument the repository already keeps for counting what a session did. A review after this
one therefore re-argues the deferral instead of re-measuring it, and the reach question - which doors a session was
*shown*, which it *called* - has no home in the repository at all.

## What Changes

- Widen the hand measurement tool that already lives in this repository (`tools/measure/session-scan.mjs`) with two
  readings it lacks: a reach view over the sessions of a window (for each tool: registered, declared, called), and
  one line that counts a nested non-interactive harness run as a session of its own rather than as the single shell
  call that started it.
- Write the live probe of reachability into the review standard as a named technique: start a session of the harness
  with the file tools withheld, ask the hidden door by its exact call, quote the calls it took and the counts before
  and after a search. This is how the claim "a deferred door is reachable without a search" was actually settled, and
  none of it is written down.
- A closed row that cites a failing run names the reading that reproduces that failure *now*: when the implementation
  is already in the working tree, the red is quoted from a run against the commit before the change, not from memory.
  Measured cost of skipping this: a red this session quoted from memory was a different failure from the one the row
  named, and had to be reproduced afterwards anyway.
- The surface answer `agent_surface` also names where the harness that runs the session is installed, so a session
  reading the harness's own source is not writing that path from memory. Measured in one run: two `cd` attempts at
  the same path, both wrong, both from memory.
- The machine's rules file takes the evidence practice into rule 5, and the review skill carries the probe technique;
  both stay the only places those norms are stated.

No breaking changes: nothing installed into sessions changes shape except one added line in one answer.

## Capabilities

### New Capabilities

None. Every finding this change works is a rework of something the machine already has.

### Modified Capabilities

- `agent-tool-review`: the instrument that reads a session also answers the reach question across sessions and
  counts a nested harness run as what it is; a reachability claim is settled by a live probe with its call counts;
  the installed-surface answer also names the harness installation path; a row's cited failure must be reproducible
  at the moment the row closes. One capability, because all four are standards the machine keeps for its own
  review work - no door's behaviour changes.

## Impact

- `tools/measure/session-scan.mjs` and `tools/measure/session-scan.test.mjs` - the two new readings and the
  classifiers that keep them honest.
- `tools/agent-extensions/workbench.ts` and `tools/agent-extensions/surface-provenance.test.mjs` - one more line in
  the `agent_surface` answer, and the test that holds it.
- `tools/agent-rules/AGENTS.md` - rule 5 gains the reproduction sentence; the installed copy is replaced by the
  installer as usual.
- `tools/agent-skills/review-agent-tools/SKILL.md` - the probe technique in its "How to measure" section, installed
  machine-wide by the skills installer.
- No Go bridge code, no schema change, no new tool and no new door: everything here widens a thing that exists.
