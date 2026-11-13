# Proposal: descriptions name the call they replace

## Why

Measured on 2026-11-13, in one session of this project: two shell runs were spent on `openspec list` and
`openspec list --json` before the agent found out that the questions belong to `openspec_query`, and both
refusals arrived after the mistake, as lessons rather than as prevention. The same session carried a routing
advisory at call time telling the agent which tool answers which intent - and that apparatus was withdrawn the
same day on the reader's word, so nothing prevents the next wasted call but the agent's memory.

The reader's other sighting is from `dsh`, where a tool description says in words which shell command the tool
stands in for. Anthropic's *Writing effective tools for AI agents* (2025-09-11) says the same thing as its
highest-yield principle: the description and the parameter names are the cheapest lever, precise description
refinements alone took Claude Sonnet 3.5 to state-of-the-art on SWE-bench Verified, and a tool that merely wraps
an existing command rarely earns the context its description costs. What our tools already do well - one tool
answering fourteen questions, refusal texts that name the door and its condition, counts stated as counts - the
research note in this change records with its evidence, so the next review re-measures instead of re-arguing.

The gaps are small and specific: no description names the call it replaces; `openspec_query`'s `args` is an open
object whose wrong use is answered without naming the arguments that action takes; two tools are named as if
they were about the tool itself rather than about the OpenSpec installation; and `path` means a project
directory in our tools while every other tool on this machine uses it for a file.

## What Changes

- Each of the seven tools this project adds to a session - the six OpenSpec ones and the reader's question tool -
  carries in its own description the call or the shell command it stands in for, in words the agent reads before
  it reaches for the shell.
- An answer to a wrongly-filled call names the arguments that *this* action takes, so the correction is a
  replacement rather than a guess. No strict union schema: fourteen argument shapes paid in every request is the
  same mistake in another place.
- The two tools about the OpenSpec installation are named for what they inspect: `openspec_tool_state` becomes
  `openspec_install_state`, `openspec_tool_update` becomes `openspec_install_update`. The repository argument of
  the query tool becomes `project`, so that `path` means a file everywhere on this machine.
- A run that asks the tools about their own use is answerable in numbers: one script, ~12 tasks taken from real
  asks, printing four numbers per task - calls made, calls wasted, expected refusals, tokens carried - run by
  hand when a description changes, and writing nothing as a standing surface.
- The durable material - what our surface already satisfies, the gaps with their evidence, what was deliberately
  not taken from the article, and the five numbers the next review should re-measure - lives in a dated research
  note in this change and in the machine-wide skill `review-agent-tools`, which the rules file now points at.

## Capabilities

- `openspec-workflow-access` - the contract of the tools that answer OpenSpec questions: descriptions name the
  calls they replace, refusals name the arguments, and names say what they are about.
- `agent-tool-review` - the machine carries a checklist for the tools a repository adds to an agent's session, and
  a claim about a tool carries the number it rests on where the next review can re-run it.
- `agent-tool-evaluation` - one hand-run run of realistic tasks prints the four numbers a tool change is judged
  by, and leaves nothing installed in the session's context.

## Impact

- `tools/agent-extensions/workbench.ts` - six descriptions, the two renamed tools, the renamed argument, the
  refusal text that lists an action's arguments.
- `tools/agent-extensions/user-ask.ts` - its description names the calling form it replaces.
- `tools/agent-extensions/openspec-core.js`, `tools/agent-extensions/openspec-core.test.js`,
  `tools/agent-extensions/workbench.wiring.test.mjs` - the action table the refusal reads, and tests that assert a
  description carries the line it is required to carry.
- `tools/tool-eval/` - new: the task set and the runner. Nothing else in the repository runs it.
- `tools/agent-skills/review-agent-tools/SKILL.md`, `tools/agent-rules/AGENTS.md` - the checklist and the pointer,
  installed machine-wide (written 2026-11-13, recorded in rows 1.2 and 1.3).
- No daemon code, no wire format, no migration of stored data: the surface being changed is what the agent reads.
