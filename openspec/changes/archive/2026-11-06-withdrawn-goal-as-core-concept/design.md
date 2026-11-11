# Design

## Context

Goal behaviour has to survive a daemon restart, survive context compaction, keep working while a run is in
flight, and never depend on a harness plugin whose model-facing tools this bridge cannot reach (measured: no
goal tool was ever executed; see research.md). The Master's direction: goal is a concept of the core, and the
agent facade recognises that an interaction is aimed at that concept rather than being wired to one plugin.

## Decisions

### D1. The centre owns goal state; the adapter only recognises intent

Goal state (objective, status, revision, budgets, focus, evidence, blocker) lives in the centre and is written
durably; adapters never hold goal state of their own. An adapter's whole job is to turn a foreign interaction
into a core goal action, or to report it unmapped. Rationale: goal behaviour must work with a bare harness,
and state held by a plugin is unreachable for the guards the centre must enforce.

Alternative rejected: making the harness plugin authoritative and mirroring its state. The plugin's tools do
not reach us at all, so the mirror would be read-only and its guards unenforceable.

### D2. Goal concepts are named in the contract, foreign names are not

Goal, objective, status, pause reason, evidence, blocker, budget, focus and goal directive join the shared
vocabulary the project publishes, guarded by the vocabulary test. A foreign name (`goal_status`,
`awaiting_user`, a plugin's tool name) may appear only inside an adapter's mapping table, never in the
centre's wording or in the reader's chat. Vocabulary collision rule recorded here: an OpenSpec change's tasks
and a goal's steps are **different** concepts and keep different names, so that a spec checklist and a goal's
progress cannot be confused in either direction.

### D3. Intent, not names, carries the mapping

Each adapter carries a small dictionary that classifies an interaction by what it would change: the objective
text, the status, the pause reason, the budget, the evidence, the focus. Classification is by slot, so two
harnesses that name the same thing differently land on the same core action, and a harness the project adds
later needs only its own dictionary. Anything that cannot be classified is reported as unmapped and changes
nothing — an honest silence beats a guessed mutation.

### D4. Closure is guarded, and a refusal is a real answer

"achieved" requires recorded evidence; "unmet" requires a named blocker; anything else is refused with the
missing piece named. This copies what OpenCode's goal plugin does well and what our own OpenSpec discipline
already demands (a row is not closed without a recorded proof). The refusal is delivered to the agent as a
named refusal, not silently swallowed.

### D5. Pause and continuation semantics come from the idle signal this daemon already sees

The centre already observes the agent going quiet (agent settled / agent end events on the bus). Continuation
is one queued prompt issued through the existing prompt queue when a goal is active and the agent is idle,
and it says in the chat that the system is continuing on its own. Guards: repeating continuation without
substantive work pauses the goal; a spent budget produces a wrap-up turn that names what remains and then
closes or pauses. A goal paused on "waits for the person" stays paused through unrelated messages, and only an
answer that plainly clears the named wait resumes it — the OpenCode plugin's rule, kept because our own
measured question lifecycle shows answers arriving late and out of order.

Budgets are fed by the statistics this adapter already collects for a run, so no new accounting source is
invented.

### D6. Visibility reuses what already exists

The indicator rides the footer statusline the bridge already renders; goal state changes ride the stream
report blocks the bridge already delivers; goal controls are ordinary dialog controls answered on the answer
side, so a press works while a run is standing (the behaviour this project just fixed). No new transport
mechanism is introduced for goals.

### D7. Persistence mirrors the shape that survived in the plugin, without its text leaks

State and events are separate durable files under this project's state directory: current state (with revision
and focus) and an append-only event history. Trigger/checkpoint records never carry objective text, step text,
contracts, budget strings or policy text — the authoritative state is presented once per turn instead, which
is what the plugin did and what keeps the history readable. Files carry owner-only permissions.

### D8. The goal is presented to the agent each turn by the centre

Each turn is given the goal block (objective, status, budget remaining, what is awaited). This replaces the
plugin's before-turn injection, and it is also what survives compaction: the state is re-supplied rather than
remembered inside a summarised transcript.

## Risks

- **Ordering against `layered-module-architecture`**: this change places state in packages that change is
  still moving, so implementation starts only after it is archived. Planning now costs nothing and lets the
  spec be reviewed before code exists.
- **Continuation loops**: an unguarded idle trigger can burn a run after run. The no-progress guard and the
  budget wrap-up are requirements, not options.
- **Stale controls**: a press that lands after the goal moved must not resume or overwrite a goal; the
  visibility spec carries that case.
- **Vocabulary drift**: a plugin's name sneaking into the centre's wording would couple us to it again; the
  vocabulary guard is the test that catches it.

## Open questions

- Which idle signal is authoritative for continuation when a run was cut by `/stop` or a restart: quiet after
  a finished answer, or also quiet after an aborted run. Decide during apply with the journal in hand.
- Whether more than one conversation may hold the same goal. Deliberately out of scope for this change; focus
  is per conversation.
