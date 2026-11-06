# Spec Delta

## Purpose

Goal-directed interaction reaches the centre through the agent adapter: the adapter recognises what an
interaction is aimed at and translates it into core goal concepts, without knowing which plugin produced it.

## ADDED Requirements

### Requirement: Recognise a goal-directed interaction by what it does

An agent adapter MUST decide that an interaction concerns the goal from what the interaction asks to change
about goal state — objective, status, pause reason, budget, evidence, focus — and NOT from the identity of a
plugin, a tool name it was told about, or the wording of one harness. Interactions that two harnesses name
differently MUST arrive as the same core action; an interaction the adapter cannot place MUST be reported as
unmapped and MUST NOT change goal state.

#### Scenario: Two harnesses name the same pause

- **WHEN** one harness reports a goal pause as a status update and another as a tool call with its own name
- **THEN** both arrive at the centre as the same pause action on the same goal
- **AND** neither name appears in the conversation the person reads

#### Scenario: An interaction cannot be placed

- **WHEN** an agent-side goal interaction arrives whose intent the adapter cannot name
- **THEN** the adapter reports it as unmapped
- **AND** goal state is left unchanged

### Requirement: Carry goal state changes into the centre's state

An agent-side goal interaction MUST be applied to the goal state the centre owns, under the centre's guards.
An agent claim that fails a guard MUST come back to the agent as a named refusal, and MUST NOT be carried to
the person as though it had succeeded.

#### Scenario: An agent-side closure without proof

- **WHEN** an agent-side interaction claims a goal is achieved and no evidence is recorded
- **THEN** the centre refuses the closure and names the missing evidence to the agent
- **AND** the conversation is not told the goal was achieved

### Requirement: Work when no harness supplies a goal concept

Goal behaviour MUST remain complete when the agent harness offers no goal facility at all: the person's own
commands in the conversation create, hold, pause, resume and close a goal, and no requirement of this
capability depends on a harness-side tool being present.

#### Scenario: A conversation with a bare harness

- **WHEN** the agent runs on a harness that has no goal concept and no goal plugin
- **THEN** the person can still create a goal from the conversation and see its state
- **AND** continuation and pause rules still apply to it

### Requirement: Name every concept the adapter maps

Each goal concept an adapter maps from a foreign harness MUST appear in the shared vocabulary the project
publishes, and a foreign name MUST NOT enter the centre's own wording as though it were a core concept.

#### Scenario: A new harness is added

- **WHEN** an adapter for a new harness maps a goal concept this project had not carried
- **THEN** the concept name joins the shared vocabulary before the adapter may use it
- **AND** the foreign name stays out of the centre's wording and out of the reader's chat

#### Scenario: A foreign name reaches the reader

- **WHEN** an unmapped foreign goal interaction would otherwise be shown by its foreign name
- **THEN** it is shown as what the system could not map, not as a core concept
