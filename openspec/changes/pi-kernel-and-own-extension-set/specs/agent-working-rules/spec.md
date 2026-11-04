# Spec Delta

## ADDED Requirements

### Requirement: A change of substance runs through the pipeline
The system SHALL require that work which changes this project's code, its configuration, or its observable behaviour runs through the project's pipeline - a change proposed first, then implemented from that change, then archived - and the agent MAY do work that changes no substance (reading, measuring, answering a question) without a change open.

#### Scenario: An edit is attempted with no change open
- **WHEN** the agent tries to modify project code or app configuration while no change in the pipeline covers it
- **THEN** the modification does not happen, and the agent is told which target was refused and which pipeline step opens it

#### Scenario: An open change covers the target
- **WHEN** the file the agent modifies is inside the scope of a change that is active in the pipeline
- **THEN** the modification proceeds and no refusal is stated

#### Scenario: The work changes no substance
- **WHEN** the agent reads the codebase, measures a behaviour, answers a question, or reports what it found
- **THEN** nothing is refused and no change is required

### Requirement: The gate states its refusal and its price
The system SHALL refuse a gated modification with a reason that names the target and the pipeline step that opens it, and SHALL keep stating the refusal for each distinct target rather than silently allowing the work the refusal was about.

#### Scenario: A refusal is read by the agent
- **WHEN** a gated call is blocked
- **THEN** the reason names the tool, the target, and the step to run, so the agent can satisfy the pipeline instead of working around the refusal

#### Scenario: The same target is attempted again
- **WHEN** the agent repeats a gated attempt on a target already refused in this session
- **THEN** the refusal is stated again with the same reason, and the attempt still does not modify the target

### Requirement: The gate never blocks the pipeline it enforces
The system SHALL NOT refuse the pipeline's own work - reading a change, its artifacts, its status or instructions, validating them, creating a change, archiving a finished change - and MUST NOT require a change to be open in order to create one.

#### Scenario: Proposing a change
- **WHEN** the agent creates a change in the pipeline
- **THEN** the creation proceeds, because no gate demands an open change before the first one exists

#### Scenario: Reading the pipeline while gated
- **WHEN** a gated modification is being refused in the same session
- **THEN** reading a change, its tasks, or its validation still works normally

### Requirement: The pipeline gate is the project's own
The system SHALL provide this gate from an extension this project ships and installs, and it MUST NOT depend on a third-party package that only suggests discipline in a prompt.

#### Scenario: No outside discipline package is installed
- **WHEN** the agent's home carries no third package that injects working discipline
- **THEN** a gated modification is still refused, and the refusal names the project's own gate

#### Scenario: A reader asks what enforces the rule
- **WHEN** a reader asks who refuses the gated edit
- **THEN** the answer names the project's extension and the rule it carries, not a package the person installed
