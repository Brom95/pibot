# An empty journal window answers zero, not a refusal

## Why

The journal tool was carried to the machine the same day it was written, and the machine answered two questions
wrong. The second one is this change. Asked for a pattern that matches nothing in the window - the most ordinary
question an agent asks, because finding nothing is how an agent learns a window is clean - journalctl on this
machine exits 1 with an empty stdout and an empty stderr. The core reads a non-zero exit as the machine refusing
the reading, so both `count` and `find` answered:

```
journalctl refused the reading (exit 1): no reason given - no partial answer is offered for this scope.
```

That sentence is indistinguishable from the answer the tool gives when the journal is genuinely unreadable, which
is the answer the specification asks for there and only there. Measured live on 2026-11-16 at 14:20 with the
installed copy: `count` and `find` over `pibot.service` since 2 hours for a pattern that cannot match both printed
that refusal, and the same command without the tool showed why - exit status 1, zero bytes of stdout, empty
stderr. An agent that reads that answer will conclude it could not look, and will look no further; the correct
conclusion is that it looked and found nothing.

The refusal rule is right for the machine that has no journal. What is missing is the other half: a read that ran
and matched nothing is a measured answer, not a refusal.

## What Changes

- A read that reaches the journal and matches nothing in the window answers its measured zero: the count, the
  window it read, and no refusal wording anywhere.
- The refusal sentence stays exactly where the specification puts it: no journal to read, or a scope that cannot
  be reached, or a command the machine answered with a cause.

## Capabilities

- `machine-journal-reading`: the requirement about a machine with no journal gains the case of a read that ran and
  found nothing, with its own scenario.

## Impact

- `tools/agent-extensions/journal-core.js` - the place that decides between a refusal and a measured zero.
- `tools/agent-extensions/journal-core.test.mjs` - the journalctl shape this machine answers for an empty window
  (exit 1, empty stdout, empty stderr) becomes a fixture.
- `tools/agent-extensions/journal.live.mjs` - gains the no-match question, so the live answer can be re-run and
  quoted.
- The installed copy under `~/.pi/agent/extensions/workbench/` is re-installed from this source.
