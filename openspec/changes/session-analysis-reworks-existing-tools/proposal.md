# Proposal

## Why

The analysis the machine's rules ask for after an archive offers tools and skills, and the reader's word on
2026-11-17 is that this is too narrow: "Твой разбор не только должен предлагать новые навыки, но и
пересобирать/адаптировать/оптимизировать старые". Tonight shows the cost of the narrow reading. The session spent
its largest part re-reading the journal with one tool (service_journal) in six different shapes - state, find,
count, fold, around, and twice with the counting trap of quoted payloads separating anchor from non-anchor reads -
and an analysis that only looked for something new would have proposed another wrapper over the same journal while
the tool it was already using had two shapes that could have been merged and a counting hazard that could have
been built into it instead of written into a note.

## What Changes

- The requirement that governs a session analysis gains a duty: the analysis examines what the session already
  used - tools, skills, rules - and says for each whether it is kept, reworked, narrowed, widened or retired, and
  what would change in it. Proposing only new things no longer satisfies it.
- The rules text that carries this duty for every session (the machine's rules file, rule 3) is amended in its
  source in this repository, and the installed copy follows it.
- The skill that the rules point at for tool review (`review-agent-tools`) gains the same duty in its checklist,
  so a review of the tool surface examines existing tools as well as candidate new ones.
- No code changes in the bridge or the extension: this is the shape of an analysis, and the artifacts that carry
  it are the spec requirement, the rules text and the skill checklist.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-session-analysis`: its single requirement gains the duty to examine what already exists and say what to
  change in it, plus one scenario: an analysis that proposes a new tool while an existing one reaches the same
  friction must name that existing one and say what would change in it, or why leaving it is right.

## Impact

- `tools/agent-rules/AGENTS.md` (rule 3, the text every pi process of this machine reads through the installed
  copy at `~/.pi/agent/AGENTS.md`).
- `~/.pi/agent/skills/review-agent-tools/SKILL.md` and its source in this repository (the checklist a tool review
  is worked through).
- `openspec/specs/agent-session-analysis/spec.md` at the archive of this change.
- Depends on nothing; the next analysis after this change archives is the first one the widened requirement
  governs, and its own check is whether it names what already exists and what to do with it.
