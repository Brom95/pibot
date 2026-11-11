## Why

Today three changes were written by an agent re-deriving the shape of an artifact from the last one it
happened to have seen: which sections `proposal.md` carries, what a `Verify:` line has to promise, that a
MODIFIED requirement repeats the whole requirement it changes. Nothing in this repository states those
rules in one place an agent reads **while** it writes the file. `openspec-workflow-access` covers reaching
the pipeline - counts, rows, archive, instructions - and the project's own skills cover running the steps;
the shape of the artifacts themselves was memory, and the cost showed up in the artifacts: a MODIFIED block
written from a remembered scenario instead of a copied one, a Verify line that says where to look rather
than what fails.

The same day, an empty change directory - `a-question-written-as-text-brings-one-nudge`, a README and
nothing else - made every validation run answer `Change must have at least one delta`. It is deleted in
7fbd6e7; the reason it could exist is the reason this change exists: the rules of a change were never
written down where the next agent would meet them.

The reader's standing instruction is that rules like this be general and travel: an artifact's shape is an
OpenSpec rule, not a pibot rule. So the rules go into a skill this repository ships and installs beside its
agent tools, and a pointer meets the agent at the file it is writing.

## What Changes

- **A skill holds the artifact shape once.** `openspec-artifact-writing`: the four files and the sections
  each carries; the naming rule (a requirement and a task row are named by what changes and by the effect
  the reader can see, never by the mechanism or a word borrowed from another ecosystem); the Verify rule
  (the line names the thing that fails when the requirement does not hold, and a closed row keeps the
  number that line asked for); the copy rule (MODIFIED repeats the requirement whole, heading, body and
  every scenario); what an agent does before archiving. Worked examples sit beside it, and the OpenSpec
  words - change, delta, requirement, scenario, row, archive - in a third file.
- **A pointer meets the agent at the artifact.** The extension `artifact-hints` watches the result of a
  read, a write or an edit that touched one of a change's artifact files, and adds one line: the rule in a
  sentence and where the whole rule is. One line per change and per kind of artifact, and it names the
  skill instead of restating it - so the skill stays the only home of the rule.
- **Both travel.** `install.sh` installs the skill and the extension into pi's own directory, through the
  same switch as the agent extensions, so a checkout on another machine leaves the same rules behind.
- The bridge's Go code, the reader's wording and the daemon's behaviour are untouched. Nothing in this
  change reaches Telegram.

## Capabilities

- `openspec-workflow-access`: three requirements added - the shape of an artifact is written down once in a
  skill this repository carries; the agent is pointed at it while it writes an artifact, and not handed a
  second copy of the rule; the rules travel with the repository the way its agent tools do.

## Impact

- `tools/agent-skills/openspec-artifact-writing/` - `SKILL.md`, `examples.md`, `glossary.md`. Installed by
  the new `tools/agent-skills/install.sh` into `<pi dir>/skills/`.
- `tools/agent-extensions/artifact-hints.ts`, `artifact-hints-core.js` and their two test files; installed
  as `artifact-hints/index.ts` plus its core, in the layout pi loads.
- `install.sh` and `tools/agent-extensions/install.sh` gain the two new entries.
- `tools/measure/pi-jiti.mjs` - where the installed pi and the loader it ships are asked of the machine.
  Found while running this change's wiring tests: `tools/measure/agent-tool-cost.mjs` imported jiti from a
  pinned release directory, and when pi updated itself that directory stopped existing, so importing the
  measure for a byte count was enough to fail `repo-index.wiring.test.mjs` wholesale (measured 2026-11-10:
  ERR_MODULE_NOT_FOUND under `~/.pi/agent/install/releases/1.5.0`). The pinned home paths in the same file
  follow the same lookup. It is the same mistake this change exists to stop - a rule, or a path, written
  down twice and maintained once.
- No daemon code, no schema, no setting, no word the reader sees.
