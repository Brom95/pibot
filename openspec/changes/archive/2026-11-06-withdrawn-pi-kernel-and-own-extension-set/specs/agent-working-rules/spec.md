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

### Requirement: A run closes only when its change closes
The system SHALL hold a run that works inside a change of the pipeline to that change’s task list: a closing report may be written only when the task file carries no unchecked row, or the Master says the work stops, or the row that remains is held by a decision or an action only the Master can take. The system SHALL keep that count readable rather than remembered, so the criterion the run holds to names the change and the number of rows still open in it.

#### Scenario: Rows remain and the next row is the agent’s
- **WHEN** a run reaches the point where it would write its closing report while the task file of the change it works in carries an unchecked row whose next step belongs to the agent
- **THEN** no closing report is written, and the next row is worked in the same run

#### Scenario: Rows remain and the blocker is the Master’s
- **WHEN** an open row cannot move without a decision or an action only the Master can take
- **THEN** the run names the row it holds and what it needs from him, and asks through the dialog bridge rather than in prose

#### Scenario: The Master stops the work with rows still open
- **WHEN** the Master says the work stops while unchecked rows remain
- **THEN** the report says what is done and what remains, and no row is marked closed to make the report look finished
