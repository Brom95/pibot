# OpenSpec 2 takes the CLI and its skill shape

## Why

The machine runs OpenSpec 1.16.1 (binary dated 2026-11-07) while upstream published v2.0.0 on 2026-11-11. Two of
the changes between them touch this project's work directly, and one of them changes the shape of the surface.

The 2.0.0 patch reads a `tasks.md` row that wraps onto several lines as one task; `openspec instructions apply` used
to cut such a row off at its first line break. Every criterion in this repository's checklists is a wrapped
paragraph, including the Verify lines written for the two changes open now, so the guidance an agent is given today
truncates the very text it is told to satisfy. The 1.16.1 patch already made `validate` fail and `archive` refuse
when a delta puts a requirement under an unrecognised `## ... Requirements` section, which is the rule today's
deltas were written to. And 2.0.0 retires command files and the `delivery` setting in favour of one shared skill
folder, `.agents/skills/`, with a link for each tool: that is a decision this project has already made in the
opposite direction, since its rules hold that the tool surface is the surface and that a root opened through the
door acquires no generated instruction files.

The reader named the upgrade and the move on 2026-11-16: include the update and the move to the new version in the
work list, then implement.

## What Changes

- The standalone binary is replaced by `openspec install 2.0.0`, on the reader's named word, and the answer quotes
  the version pair with its dates: 1.16.1 dated 2026-11-07 becoming 2.0.0 published 2026-11-11.
- Every answer the wrapper carries is re-asked against the new CLI - the read door's actions, the work door's reads,
  and the extension's own tests. A path remembered from the old install is read from the new one: the artifact
  templates live under a directory named by a build hash (`e8128936d26c5787` today), and a remembered hash resolves
  to nothing after the install.
- The skill shape 2.0 brings is decided rather than inherited: this project keeps the skills it writes in
  `tools/agent-skills/`, takes no second copy of the CLI's skills under `.agents/skills/`, and leaves the retired
  `delivery` and `workflows` keys in the machine's config as accepted no-ops rather than rewriting the reader's file.
- The fix 2.0 brings is measured on this repository's own checklist: a row whose Verify line wraps over four lines
  reaches the agent whole, where the old CLI answered the first line.

## Capabilities

- `openspec-workflow-access`

## Impact

- `~/.local/bin/openspec` is replaced; no project file is rewritten by it.
- `tools/agent-extensions/openspec-core.js` re-reads anything the old install's shape was relied on (template paths,
  the `instructions` output for each kind, the CLI's own words in answers), with its tests in
  `tools/agent-extensions/openspec-core.test.js` and `tools/agent-extensions/workbench.wiring.test.mjs` re-run.
- `install.sh` and `tools/agent-rules/AGENTS.md`: the installer's claim on the rules file must still answer `same`.
- The three open changes' deltas were written under the 1.16.1 section rules and must validate strictly under 2.0.0
  with the same capability names.
