# Proposal

## Why

The change make-a-run-choose-the-ready-tool-by-wording-or-by-declaring was archived on 2026-11-19 through our own tool and answered "specsUpdated: false". Its proposal.md names agent-tool-review under Modified Capabilities and promises a requirement about how a run is pointed at ready tools; the change directory holds no specs/ delta, so nothing reached openspec/specs, and the archive step reported no objection. The reader's word on the same day: "вот для этого и нужны наши инструменты, если они допустили такую ситуацию, значит где-то в них баг, который нужно исправить".

## What Changes

- The archive step of openspec_change gains a deterministic check it does not have today: for every capability the change's proposal.md names under New Capabilities or Modified Capabilities, a delta file must exist in the change directory at specs/<capability path>/spec.md. When one is missing, the archive is refused before any command is built, and the refusal lists each missing capability, the path expected, and the route that writes it (openspec_write with kind specs). No judgement is asked of the model and no capability is inferred: an unnamed capability is not checked.
- The same reading prints a warning, without refusing, when the change holds a specs delta that no capability bullet in proposal.md names: the delta still syncs, and the warning says the spec change was not promised.
- The archive tree is audited once with that same reading, and the number of archived changes carrying the hole is quoted - this is how the fix knows whether it closes one change or a pattern.
- This change carries the delta itself, under agent-tool-review, with two requirements: the one the archived change promised and never delivered, and the check the archive now performs.
- No change to what an archive does when the promise and the delta agree: same argv, same sync, same confirmation (the change name repeated) as today.

## Capabilities

### Modified Capabilities

- agent-tool-review: two requirements are added. The first is the one make-a-run-choose-the-ready-tool-by-wording-or-by-declaring promised in its proposal and never wrote as a delta - the way a run is pointed at the ready-made tools of a script-only session is chosen by a reading that states what each candidate costs every request and what it changed in the runs, and the installed form is the one the reading shows effective at the lower cost. The second is the archive check described above, so a promised capability cannot be archived away without its delta.

## Impact

- tools/agent-extensions/openspec-core.js - the action table where archive lives today ("argv: (p) => [\"archive\", p.change, \"--json\", \"--yes\"]", and the comment there explaining that --yes carries the reader's named word). The check belongs next to this table, where the argv is built.
- tools/agent-extensions/workbench.ts - the openspec_change door and its confirm argument (the description of confirm near line 433 says the change name is repeated exactly and without it nothing runs); the refusal text the model reads is written here.
- A new test file tools/agent-extensions/openspec-archive-delta.test.mjs: the reproduction and then the rule.
- openspec/specs/agent-tool-review/spec.md - grows by the two requirements; today it holds six requirements in the family of tool-surface and mode-message checks (measured 2026-11-19 by reading that file).
- openspec/changes/archive/ - audited by the same reading; measured 2026-11-19, an archived change that did update its specs keeps its specs/ directory in the archive (two sibling archives from the same day hold design.md, proposal.md, specs, tasks.md, work.json), while the change under repair holds only proposal.md, tasks.md and work.json, so the audit can tell a synced archive from a silent one.
- Not affected: the CLI itself. Nothing in this change alters what openspec archive does; the check sits in the wrapper this repository owns, which is where the reader's word places the bug.