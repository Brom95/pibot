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

The reader answered on 2026-11-27, in his own words, in place of the two options this proposal offered: create a
file the extension inserts into every run and re-reads each time it inserts it, so the extension can rewrite the
rules and watch their effect. The half that belongs to the bridge is what that decision leaves here:

- The bridge installs no rules file into the agent directory and keeps no install-record line for one. The line that
  stands today points at a checkout that no longer exists, and it is removed rather than repointed.
- The agent surface reading answers `source gone 0` for the rules file, because there is no installed rules file
  left to have a gone source. The machine-wide rules text has one source, and it is a file a repository owns - the
  reading that counts it is `agent_files { action: "installed" }`.
- The rules text itself and the act of inserting it are the extension's business, worked in the pi-workbench store
  under `the-standing-rules-come-from-a-file-the-extension-re-reads-each-run`.

## Capabilities

- `agent-surface-install`: what this machine declares as its agent surface, and where each installed part came from.

## Impact

- pibot unit: `tools/agent-environment/agent-env.sh` (its PARTS table and the record it writes), the machine's
  `/home/brom/.pi/agent/AGENTS.md` and `/home/brom/.pi/agent/.installed-record`.
- pi-workbench unit, if the rules move there: its workbench extension and the standing-machine-rules block it composes
  into every run's prompt.
- No Go bridge code and no chat behaviour is touched.