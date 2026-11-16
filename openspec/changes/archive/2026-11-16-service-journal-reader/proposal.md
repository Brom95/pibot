## Why

A session that debugs a running service reads its log by hand, and this session measured how that goes: 604 tool
calls over 20 reader messages, 350 of them shell calls, 23 of those `journalctl`. Most of the 23 were the same
question asked again in a new shape - what opened, what closed, what refused, what the drain saw - and each new
shape pulled another unbounded dump into context. One dump of a single 4 KB log line (an `emit run_end` carrying a
whole answer) entered the context twice, and the session compacted three times.

Two measured failures came out of reading this way. The first is a false positive: `grep -c 'nothing to keep'`
answered 1 for a run that had written no such line, because the phrase appeared inside the payload of my own
report, which the journal stores as a message. The second is worse and is what the reader felt: at 11:45 I armed a
service restart believing the unit rebuilds the binary, because the daemon's log said `restartable, rebuild
happens in <dir>`. The unit is `ExecStart=/home/brom/.local/bin/pibot` with no `ExecStartPre`, the binary on disk
was built at 10:58, the restart happened at 11:46, and the fix I had committed was not in the running process. I
found that at 12:17; the reader's empty screen covered that whole window. Neither question is about this project:
"what artifact is actually running" and "what did this unit's log say in that window, and how many such lines were
there" are questions any project on any systemd machine asks.

## What Changes

- One new tool, `service_journal`, reads a systemd unit's journal and its running artifact, and every answer it
  gives is a measured number with a bounded list: `state`, `units`, `find`, `count`, `tail`, `around`, `fold`.
- `state` answers the deploy question directly: the artifact path the unit starts, its build time, whether the
  unit rebuilds anything at start, when the running process started, and the derived fact that says whether the
  artifact now on disk is newer than the process that was started from it.
- `count` and `find` never let a list's length pass for the number: the count is its own answer, and a truncated
  list says "showing K of N", with an explicit "at least" wording when the counting ceiling was reached.
- `fold` collapses look-alike lines into one group with its count and its first and last time, because a chatty
  service's journal is mostly repetition.
- A reading can be anchored to the start of the log line's own text, and lines whose match lies inside a payload
  are reported as dropped rather than counted as signal - that is the 12:22 false positive, made impossible.
- The machine's rules file gains a rule for the end-of-session analysis: it must name the transferable shape of a
  friction, and where it would live so that other projects get it, before proposing anything project-local.

## Capabilities

### New Capabilities

- `machine-journal-reading`: one tool answers what a unit's journal says and what artifact its process runs, with
  measured counts, bounded output, folded repetition, and a refusal when the machine has no journal.
- `agent-session-analysis`: a session analysis states the shape that transfers to other projects, not only the
  tool that would have helped in this one.

### Modified Capabilities

_None._

## Impact

- `tools/agent-extensions/journal-core.js` - the new reading, with the command built and the answer interpreted
  apart, so both are testable without a journal.
- `tools/agent-extensions/workbench.ts` - the tool is added to the same surface the OpenSpec tools travel on.
- `tools/agent-extensions/journal-core.test.mjs` and `workbench.wiring.test.mjs` - the measurement the next review
  re-runs with one command.
- `tools/agent-rules/AGENTS.md` - one rule added, installed machine-wide to `~/.pi/agent/AGENTS.md`.
- The tool is installed under `~/.pi/agent/extensions/workbench`, so every project's session gets it; no Go file
  changes, no service restart is needed, only the next host process reads the new extension text.
