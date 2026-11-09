# One skill carries the OpenSpec pipeline

## Why, measured

The six `openspec-*` skills exist to tell the agent which CLI command to run. Measured
(`python3 tools/measure/openspec_skill_mentions.py`): 110 CLI mentions across 1 357 lines - 84 questions the
tools answer, 21 setup or maintenance verbs the tools do not own, 5 verbs the installed CLI 1.16.1 does not have as
commands (`propose`, `apply`, `sync`, `explore`, `implement` as commands). The measured leak
the pointer was built to close was 6 shell runs in a window of 130 tool calls (4,4%), and the pointer holds it
(`2026-11-09-the-openspec-skills-call-the-tools-not-the-shell`). The pull that produces such runs is this text.

The content the skills carry is largely available natively, and the reader chose the shape: one hand-owned skill plus a
tool surface with no shell step left in it. Measured, the native channel already carries the artifact guidance:

| one call | the answer's size |
|---|---|
| `openspec_query { action: "instructions", args: { kind: "proposal", change: X } }` | 5 672 characters |
| `kind: "specs"` | 8 531 |
| `kind: "tasks"` | 4 463 |
| `kind: "design"` | 3 426 |
| `kind: "apply"` | 3 265 |

Three steps still push an agent to the shell, and the tool does not answer them: the store rule (repeated in all six
skills: discover a store with `openspec store list --json`, then append `--store <id>` to twelve commands),
`init` for a project without a root, and `templates`. Measured against the CLI's own help, `--store <id>`
is accepted by `status`, `list`, `show`, `context`, `instructions`, `schemas`, `doctor`,
`validate`, `archive` and `new change`, and not by `store list`, `templates` or `init`. On this
machine `openspec store list --json` answers `\"stores\": [], \"status\": []` - the rule is dead weight today, and
native support is what makes it cheap to keep.

**Deleting the generated files is durable, measured here.** In a scratch project: `openspec init --tools pi` writes
6 skills and 6 prompts; deleting all of them and running `openspec update --force` answers `No configured tools
found. Run "openspec init" to set up tools.` and writes nothing. The global settings do not gate this: with
`delivery` set to `commands`, to `skills`, and with `workflows` set to `[]`, `update --dry-run --json`
planned the same 12 files (`/tmp/osx_experiment.py`, `/tmp/openspec_probe.py`). So the generator is stopped by
removing what it configured, not by editing settings - which is why the previous requirement's rule (do not carry a local
edit to a generated skill) survives this change untouched.

## What changes

- The tool answers the three remaining questions: a `store` argument on the ten actions whose CLI accepts it (refused
  where the CLI has no such flag), a `store list` read action, `templates` as a read action, and `init` as a
  write gated on a confirm equal to the project path - always `--tools none`, so an initialization through the tool
  never brings the generated instruction files back.
- The six generated skills and the six generated prompts (`.pi/prompts/opsx-*.md`, same recipes) go away. One
  hand-written skill stays: `.pi/skills/openspec-pipeline/SKILL.md` - the order of the pipeline, what each artifact
  owes, the row and evidence discipline, what belongs to the reader's word, the store rule and the no-root rule, each
  pointing at a tool action. It carries no shell step.
- `AGENTS.md` says the same: no `/opsx-*` reference, and the tools are the surface.

## Capabilities

- **Modified**: `openspec-workflow-access` - the requirement about generated skills is reworded to cover retiring the
  surface instead of only not editing it; three requirements added (store as a named argument, initialization asked for,
  one skill carrying the pipeline).

## Out of scope

- **Editing any generated file.** Nothing is patched; the generated files are removed whole and the generator, asked,
  reports it has nothing configured.
- **`openspec update` as a tool action.** The generator refreshes the instruction files, which is exactly the surface
  this project is stepping away from; `openspec_tool_update` keeps planning the version update in words.
- **The machine-wide config.** The probes changed nothing lasting: `/home/brom/.config/openspec/config.json` was
  restored and re-read as `delivery: both`, `workflows: propose, explore, apply, update, sync, archive`; the
  original copy is at `/tmp/openspec-global-config.backup.yaml`.
