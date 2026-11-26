# Proposal

## Why

Measured 2026-11-26 with agent_surface { action: "installed" }: «installed skills compared with their sources: 6 match,
0 differ, 7 not installed». All seven carry no source in this checkout - machine-rules, answer-shape, how-to-work,
plan-before-code, own-the-tool, self-review, plain-russian-prose - skills the machine withdrew earlier and the record
keeps listing. The question the backlog left open (2026-11-25, findings of the-agent-surface-door-reads-the-machine):
should a record of skills the checkout no longer builds stay in the counted answer at all?

## What Changes

- The installed-surface answer separates a skill the repository no longer builds from a skill it builds and the machine
  lacks, so the count a run reads is about the work it could do.
- The decision - name them, drop them from the count, or keep them with a reason - is made once and written into the
  requirement rather than left to each reading.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-tool-review`: the requirement that names the installed surface for the repository it comes from gains the
  withdrawn-skill state.

## Impact

- The surface reading of the workbench unit and its provenance tests; the skills record beside what is installed.