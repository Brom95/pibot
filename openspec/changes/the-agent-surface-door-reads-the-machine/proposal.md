# Proposal

## Why

Answering one question - what the installed agent surface of this machine is, and whether a session started
after an install registers the doors it registered before - cost six shell calls, one attempt killed at 383
seconds with no answer, and one 200-second harness run started inside the project directory, which handed an
unattended session this repository's doors and its work loop. The door that already answers the surface
answers only the process calling it, and says so in its own words.

## What Changes

- The surface door gains an action that answers the installed machine in one bounded answer: what the harness
  lists as packages, the installer's own check line for this repository's files, and what a session started
  after the install registers, with its counts.
- That reading asks the harness outside any project directory, in a scratch directory, with a timeout the door
  owns. A caller cannot point it at the project being measured.
- A reading that could not be taken is named - the command it asked, what came back, and that nothing was read
  - rather than answered as an empty result.
- No new tool is added, and no shell wrapper: the action lives on the door that already answers this subject.

## Capabilities

- **New Capabilities**: none.
- **Modified Capabilities**: `agent-tool-review` - the requirement that answers where the installed surface
  comes from gains the machine-side reading, and a new requirement covers where that reading runs and what it
  owes when it cannot read.

## Impact

- `tools/agent-extensions/workbench.ts` - the surface door and its seams (the harness binary, the check runner,
  the starter of the fresh reading).
- `tools/agent-extensions/` tests - a new test file for the machine reading; the existing surface-provenance
  tests keep answering what they answer today.
- `ARCHITECTURE.md` - one paragraph naming the reading and the scratch-directory rule.
- The evidence of rows 4.1 and 4.2 of `2026-11-25-agent-surface-travels-as-one-declared-package` becomes
  reproducible with one call instead of six commands.