# Proposal

## Why

The four skills of this machine are installed machine-wide (tools/agent-skills/install.sh into
/home/brom/.pi/agent/skills, measured: four skill directories stand there today) and every session's prompt lists all
of them whatever that session is about. The cost is paid by every run, the benefit by the few that plan work.
The reader's item Q3 of 2026-11-23 asks which skills a run is told about, chosen from what the run is doing, and
whether the exploration a change's first rows need is carried by a skill of its own.
The harness already carries the doors for this: per-run loading with --skill and --no-skills, and per-package
resource filters in the settings; the workbench already rewrites what a session is told about its surface at run start.

## What Changes

- A rule, written where a run reads it, for what makes a change need exploration: a capability the specs do not hold,
  a file the session has not read, a fact no local file carries.
- The skills a session is told about are chosen from what that session is working on, and the choice is stated in the
  session rather than left to discovery.
- The exploration a change's first rows need has a home, and what it owes the change is written into the row notes
  rather than remembered.

## Capabilities

### New Capabilities

- `session-skill-selection`: which skills a run is told about, chosen from the work the run is doing.

### Modified Capabilities

- `agent-tool-review`: the machine skill requirements (its three parts, the measured edit gate, the installed copy)
  gain the selection rule the skills are chosen under.

## Impact

- The skills installer and the skills themselves; the workbench composition that decides what a session is told.
- A measure of what a session loads and what it used it for - the mechanism the Skill-Pro item left un-taken because
  nothing recorded per-skill invocations.