# Design

## Context

An artifact's shape is a contract, but nothing in this repository states it where an agent meets it. The
CLI's own guidance (`openspec_query` action=instructions, kinds proposal, specs, design, tasks) describes
the files a schema resolves to and is the standard for structure; what no one wrote down is the quality
inside that structure - that a `Verify:` line has to be able to fail, that a MODIFIED requirement is copied
whole, that a requirement is named by what changes. Those were folklore: each session inferred them from
whichever change it happened to have read, and the artifacts show it.

Two existing files own neighbouring ground, and the design has to keep them where they are.
`openspec-workflow-access` is about reaching the pipeline - counts, rows, archive, instructions. The
project skill `openspec-pipeline` carries the order of the steps, the measurement bar for closing a row,
and what stays the reader's word. Neither is a home for the shape of an artifact, and neither should become
one: the same rule written in two places is a rule that drifts, which is what the repository's own
knowledge-hygiene capability forbids.

## Decisions

**1. The rules go in a skill, not in the repository's rule file.** A rule file is injected into every run
of every session and its bytes are a cost the reader pays whether or not he is writing a change; a skill is
loaded when its description matches the work in front of the agent, and the description says exactly when:
opening a change, editing proposal.md, tasks.md, design.md or a specs delta, about to archive. So the
cost lands on the runs that write artifacts and on nobody else.

**2. The extension points; it does not speak.** The line the extension attaches names the rule in one
sentence and the skill that holds it. This is the same shape the repository already uses for the shell
pointer in the openspec wrapper - a call that reaches for the wrong door meets a pointer, not a lecture -
and it is what the one-home rule requires: a copy of the rule in the extension's source is a rule nobody
maintains, and the test on the pointer's length is what keeps the line from growing into a copy by
accumulation.

**3. The pointer rides the result, not the prompt.** Adding the rules to the system prompt spends tokens on
every run of every chat; adding them to the tool result spends one line on the one call that touched an
artifact file. The result is also where the writing just happened, so the pointer lands next to the thing
it is about. `tool_result` chains and takes partial patches, so the tool's own content and its structured
content are left untouched - the docs warn that replacing content without structuredContent drops it, and
no reminder is worth breaking a renderer.

**4. The state is in memory, and one change earns each line once.** A file would let one pi session silence
the pointer for every other session, and would need a rule about who owns it. A restarted session hearing
the pointer again is the wanted behaviour, not a defect: the session that restarts is the one that lost the
rule from view. The cap exists so a run that walks the whole archive cannot grow the set forever; past it
the oldest changes are forgotten, which is exactly the ones no longer being edited.

**5. The artifact files the pointer answers for are the ones the validator reads.** `tasks.md`,
`proposal.md` and a `specs/` delta earn a line; `design.md` does not, because the validator checks no
contract of its own on it and a line per file would spend its welcome on the one artifact that is
deliberately free-form. An archived change answers nothing either - the delta has already grown into the
main spec.

**6. The pipeline skill keeps the order and the measurement bar; the new skill keeps the shape.** Where the
two touch - what a Verify line owes, and what a closed row's evidence must contain - the pipeline skill
points at the shape skill instead of restating it, and the shape skill points back for how a row is closed
and what stays the reader's word. The test in `tools/agent-skills/` is what keeps that arrangement from
drifting back into duplication: it reads both skills and fails if a rule is written down in both.

**7. The skill and the extension travel by the installer, behind the existing skip switch.** The reader's
`install.sh` already carries the agent tools into pi's directory; the rules are the same kind of thing -
repository-owned, machine-installed, loaded by a new pi process - and putting them behind the same switch
means a machine that skips one skips both, and a fresh checkout cannot end up with the tools and not the
rules. Neither installer writes an installed file that differs from the repository's copy without
`--force`, which is the same refusal the extensions installer has always made.

## What was rejected

- **Putting the rules in `AGENTS.md` or in a rule file.** Decision 1: a cost on every run for a rule one
  kind of run needs. It is also where the repository already stopped duplicating: the rule file holds the
  contract, not observations.
- **A skill only, no extension.** A skill is loaded on the agent's judgement of its description. Today's
  evidence is that the judgement is made from a distance - the shape was inferred while a change was being
  written - and the moment of inference is not the moment of reading.
- **An extension that states the rules.** Decision 2; it is the duplication the repository's own capability
  forbids, and it makes the extension the thing to edit when a rule changes.
- **Firing on `tool_call` instead of `tool_result`.** Before the tool runs, the file's content is unknown:
  the same path can be a `tasks.md` of a live change or a name in a bash command, and `tool_call` cannot
  block-or-mutate a result it has not seen.
- **Persisting the "already said" set in a cache file.** Decision 4.
- **Installing into `~/.claude/skills`.** It was tried here first, and nothing reads it: pi collects skills
  from its own directory, and the repository's tracked project skills stay where they are, next to the
  pipeline they describe.

## Risks

The pointer is attached to tool results, so a harness whose read/write/edit tools name their path
differently earns nothing - the three path keys this repository's own tools use are covered, and a new
spelling is one line in the glue. The other risk is the opposite one: the pointer firing on a file nobody
is writing. Both are visible in the journal line the extension writes, which names the change and the kind
of line it attached.
