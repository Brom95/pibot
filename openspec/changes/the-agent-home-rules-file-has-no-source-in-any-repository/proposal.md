# Proposal: the agent-home rules file has no source in any repository

## Why

Every run on this machine is greeted by `/home/brom/.pi/agent/AGENTS.md` - the agent-home rules file carrying "Be
recklessly ambitious", "The agent's context is not a reason to stop", and "A message the reader sends during work
becomes one of three things". It has no source.

The install record `/home/brom/.pi/agent/.installed-record` holds one line for it: that file, sha
`443b3253919cf457138bf359362b0629ed4339c51743a06027305ec48c7960ab`, installed from
`/media/brom/storage/Projects/personal/pibot/tools/agent-rules/AGENTS.md` - and that checkout is gone (`ls: cannot
access '/media/brom/storage/Projects/personal/pibot'`, measured 2026-11-27). The agent surface door repeats the fact on
every reading: "rules file: 1 line, same 0, differs 0, not installed 0 ..., source gone 1".

The layer that used to install it stopped doing so. `tools/agent-environment/agent-env.sh` says it at its PARTS table:
"Row 2.1 of the-machine-rules-come-from-the-extension: the machine-wide rules are no longer a file this layer installs.
They are composed by the workbench extension as one named part of every run's prompt ... so a copy at the agent
directory would be the same text paid for twice." What the machine actually runs is two rule sources: one maintained
(the workbench's composed block) and one orphan that no repository can edit, no installer rewrites, and no test guards.
Its content is work rules the reader wrote, kept only in a file no checkout owns - so a clean install loses them and a
session that finds a defect in them has nowhere to write the fix.

## What Changes

- The home of the agent-home rules file is decided - the reader's decision, not this change's. Either the rules come
back as a path the bridge installs from (`pibot/tools/agent-rules/AGENTS.md`, with `agent-env.sh` recording the source
it really read), or the agent-home copy is retired and its rules move into the workbench extension's composed block,
which already owns the machine-wide rules.
- Whichever home wins, the surface reading answers `source gone 0` for the rules file, and the installed rules text is
reproducible from a checkout of a repository on this machine.
- This change carries no task rows. It is queued work: the proposal and its measurement, standing until the reader
names the home.

## Capabilities

- `agent-surface-install`: what this machine declares as its agent surface, and where each installed part came from.

## Impact

- pibot unit: `tools/agent-environment/agent-env.sh` (its PARTS table and the record it writes), the machine's
  `/home/brom/.pi/agent/AGENTS.md` and `/home/brom/.pi/agent/.installed-record`.
- pi-workbench unit, if the rules move there: its workbench extension and the standing-machine-rules block it composes
  into every run's prompt.
- No Go bridge code and no chat behaviour is touched.