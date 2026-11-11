# Proposal

> WITHDRAWN 2026-11-06. This direction is cancelled, not implemented: goal never became a core concept of this project, and the continuation prompt it planned to issue through the prompt queue is the mechanism that kept a stopped chat running. The reader ruled it the
> same day (Master: "не надо goal и вообще не надо плагинов, удали их все и отмени связанные с ними changes";
> "тащить pi прям в проект тоже больше не нужды, можем работать с глобальным"). The direction now lives in
> pibot-wraps-the-global-pi. Its task rows below are left exactly as they were written - open, unticked, not to be
> implemented. The change is kept in the archive because the measurements inside it cannot be redone.

## Why

Goal today exists only inside a harness plugin, and that plugin's model-facing tools never reach this bot:
measured over a working day the daemon journal names executed tools as `bash`, `codemode`,
`ask_user_question`, `recall`, `read`, `mcp__ripwire__grep` — and fifteen calls with an empty tool name,
all of them goal tools, none executed. A goal can therefore be started (its commands do run) but never
confirmed, never read back, and never continued: the durable behaviour the Master depends on has no owner in
this system. Other harnesses have already moved the concept into their core — OpenCode 2.2.1+ ships `/goal`
natively and its third-party goal plugin exists only for the versions that cannot — so the concept belongs in
this project's core, with agent adapters recognising goal-directed interactions instead of coupling to one
plugin.

## What Changes

- Goal becomes state the centre owns: one focused objective per conversation, with status, revision, budgets,
  completion evidence and a named blocker, persisted so it survives a daemon restart.
- Closing a goal is guarded: "achieved" requires recorded evidence, "unmet" requires a named blocker, and a
  refusal states what is missing instead of closing quietly.
- A goal that waits for the person pauses and stays paused: an unrelated message does not resume it, only an
  answer that clears the named wait does.
- An active goal continues the conversation when the agent goes idle, with a no-progress guard and a wrap-up
  turn when a budget is spent.
- The goal survives restart and context compaction: its state is presented to the agent at the start of each
  turn instead of relying on a plugin hook.
- Agent adapters recognise goal-directed interactions by what they do rather than by which plugin produced
  them, and name what they cannot map instead of guessing.
- Goal behaviour keeps working with no plugin at all: conversation commands alone create, hold, pause, resume
  and close a goal.
- Goal state becomes visible in the chat: an indicator, controls that work while a run is standing, and goal
  events as their own stream blocks.
- The goal plugin stops being load-bearing. It stays an optional harness-side convenience; no behaviour in
  these specs requires a harness-side goal tool.

No breaking change to how a conversation is started or how prompts are handed over: goal behaviour is added
beside them.

## Capabilities

### New Capabilities

- `goal-lifecycle`: the goal as durable core state — objective, status and transitions, focus, budgets,
  closure guards, restart and compaction survival, idle continuation and pause rules.
- `goal-concept-mapping`: how an agent adapter recognises a goal-directed interaction from any harness or
  plugin and translates it into the centre's goal state, naming what it cannot map.
- `goal-visibility`: what the chat sees of a goal — indicator content, controls that survive a standing run,
  goal events as stream blocks, and the rule that goal traffic never displaces a question or a run's answer.

### Modified Capabilities

None. `telegram-bridge`, `agent-message-streaming` and `message-footer-statusline` are used as existing
mechanisms, not redefined here; their requirements stay as they are. design.md names each place this change
leans on one.

## Impact

- **Contract layer**: new concept names (goal, objective, status, pause reason, evidence, blocker, budget,
  focus, goal directive) join the shared vocabulary list the vocabulary guard checks.
- **Centre**: owns goal state, its persistence and its guards; gains the continuation decision when a run
  goes idle.
- **Agent adapters**: a per-agent concept dictionary that maps foreign goal interactions onto core goal
  concepts; the pi adapter stops assuming the goal plugin is present.
- **Presentation**: goal indicator and goal controls, built on the control machinery the bridge already has.
- **Runtime**: goal state and goal events get durable files under this project's state directory; the restart
  path is extended to restore them.
- **Dependency**: implementation starts after `layered-module-architecture` is archived, because this change
  places its state in packages that change is still moving.
- **Third party**: the goal plugin becomes optional. research.md records the measured inability of this bridge
  to reach harness-extension model tools as the reason no goal behaviour is built on it.
