# Proposal

> WITHDRAWN 2026-11-13, on the Master's word, after it was done. Its mechanism - a skill naming the phrase that loads
> it, a dispatcher reading that declaration, the repository's copy of the rules beside it - is deleted with the skills
> themselves on this day: this repository ships no skills now, and the machine's listing no longer carries the ones it
> wrote. The rows stay ticked as they closed.


## Why

The machine's behaviour is steered today by three things that do not reach each other. `~/.pi/agent/APPEND_SYSTEM.md`
is a hand-written prompt append, machine-local, read only when a process starts. Skills are files the model may or
may not open: pi puts their names and descriptions in the prompt and waits for the model to read one
(`docs/skills.md`: «When a task matches, the model reads SKILL.md»). And the guards - route-guard, artifact-hints,
finish-guard, the hand-tick refusal - each carry their own sentence for their own moment, hardcoded.

Measured 2026-11-12 over three sessions of this project: 168 of 3 620 direct calls were OpenSpec questions aimed at
generic tools, 16 of them rows closed without evidence, and the guards commented on the rest. A warning does not
change a habit; the reader said so plainly: «Я постоянно вижу bash и прямые read, write и edit вместо инструментов…
Ты постоянно что-то тестируешь, измеряешь, выставляешь им предупреждения, но результата я не вижу».

What the reader asked for instead, on 2026-11-12: a mechanism that hands the agent the right skill at the moment the
situation happens - the tool-using skill when we catch it on a direct call, the answer-shaping skill before it
answers, a map of skills and tools when it wakes - with skills declaring their own trigger, everything observed in a
journal, and the whole thing steerable without starting a new session, so `APPEND_SYSTEM.md` can go away.

## What Changes

- A skill declares its own trigger in its frontmatter, under the `metadata` field the Agent Skills spec already
  defines: `pibot-trigger: direct-call`, `path:openspec/**`, `phrase:<regex>`, `session-start`, `every-turn`,
  `before-answer`, `off`.
- The machine has its own rule file, `<agent-dir>/skill-triggers.json`, installed from this repository. It attaches
  triggers to skills that cannot speak for themselves (ripwire's, pi-lens's, anything a package installs) and sets
  each rule's mode and budget. It is re-read when its bytes change, so a rule edit reaches the run that is already
  going - no new session.
- A dispatcher extension reads both, decides once per situation, and hands the skill over in one of three modes:
  `hint` (name, why, path - the model reads it), `inject` (the skill's own text, for the moments where reading is
  too late), `remind` (a few hundred characters kept in the window until the answer is composed).
- The map of skills and tools, generated from the lists the census already reads, is given to a woken run.
- Every decision is journaled, and the rules can be replayed over old transcripts before they are turned on, so the
  tuning happens on the reader's own answers and not on his patience.
- `APPEND_SYSTEM.md` is not removed here. Its content is moved into a skill the dispatcher can hold in the window,
  and the row that removes the file stays open until the reading says the behaviour held.

## Capabilities

- `skill-trigger-dispatch`: skills declare when they are wanted, the machine says it for the rest, and the right
  skill arrives at the moment the situation does - in a running session, with the decisions kept where a review can
  read them.

## Impact

- New: `tools/agent-extensions/skill-dispatch-core.js`, `skill-dispatch.ts` and their tests;
  `tools/measure/skill-map.mjs` (the map and the replay) and its test; `tools/agent-rules/skill-triggers.json`;
  the skills it hands over (`tools/agent-skills/own-the-tool/`, `tools/agent-skills/answer-shape/`).
- `tools/agent-extensions/install.sh` and `tools/agent-skills/install.sh` gain the new surface; the installer tests
  hold both.
- Existing skills gain a `pibot-trigger` line in their frontmatter: `plain-russian-prose`,
  `openspec-artifact-writing`, `self-review`, `ask-the-master` and this repository's own.
- Nothing in pi changes. The dispatcher works at pi's documented boundaries (`before_agent_start`, `tool_call`,
  `context`, `turn_end`, `session_start`) and pi's skill frontmatter stays portable - the trigger lives under the
  spec's own `metadata` field.
