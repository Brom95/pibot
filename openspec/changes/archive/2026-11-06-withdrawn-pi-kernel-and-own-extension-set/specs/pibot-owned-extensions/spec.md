# Spec Delta

## Purpose

Defines the extension set pibot ships and loads itself, the agent-facing capability each own extension owns, and the rule for what may still come from an outside package.

## ADDED Requirements

### Requirement: The question a reader answers is the project's own
The system SHALL provide the tool an agent uses to ask the reader a question from an extension this project ships and installs, and the answer SHALL come back to the agent as the option the centre stored, with the refusal path the bridge already gives the reader.

#### Scenario: An agent asks with options
- **WHEN** an agent asks a question that offers choices
- **THEN** the reader gets one message with one control per option, a tap resolves by position, and the agent resumes with the stored option rather than with the label that was displayed

#### Scenario: The reader refuses
- **WHEN** the reader closes the question instead of choosing
- **THEN** the agent is told the question was refused, the question stops holding the run open, and no option invented by the asking side is reported as an answer

#### Scenario: No outside question tool is installed
- **WHEN** the daemon's agent runs in a home where no third-party question tool exists
- **THEN** asking still reaches the reader and still returns the stored answer

### Requirement: Long-running agent work is the project's own capability
The system SHALL provide, through an extension this project ships, the tools that start a long-running command, report its terminal state, read bounded output from it, stop it, and hand work to a background worker whose answer is retrieved later.

#### Scenario: Work outlives the call that started it
- **WHEN** an agent starts work that keeps running after the call that started it returned
- **THEN** its terminal state reaches the agent as a durable notification, and the agent can read its output without waiting for it

#### Scenario: A restart meets work in flight
- **WHEN** the daemon is restarted while such work runs
- **THEN** the daemon drains rather than killing it silently, and what could not be carried is named instead of lost

### Requirement: The project's pipeline is exposed to the agent as tools
The system SHALL expose this project's OpenSpec pipeline to the agent as registered tools - reading a change, its artifacts, its status and its validation - in the manner an indexed code tool is exposed today, so planning work does not depend on the agent guessing file paths or running shell commands to read its own plan.

#### Scenario: Planning work reads the pipeline through the tools
- **WHEN** an agent needs a change's tasks, its status, or the instructions for one artifact
- **THEN** it gets them through the exposed tools, with the same write boundary the pipeline itself enforces

#### Scenario: Validation answers through the same door
- **WHEN** an artifact has been written and the agent checks it
- **THEN** the validation result comes back through the exposed tool with the failure named, not only through an exit code the agent has to interpret

### Requirement: What loads from outside is declared by the project
The system SHALL declare, inside this project, which agent capabilities its daemon may load from outside the repository, load nothing else into pibot's pi home, and treat the person's own package list as not part of the daemon's capability set.

#### Scenario: The person's packages are present in their own home
- **WHEN** the person's own pi carries packages the project never declared
- **THEN** the daemon's agent does not load them, and the agent command inventory the daemon reports comes from the project's own set plus the declared exceptions

#### Scenario: An undeclared capability appears in pibot's home
- **WHEN** something installs an extension into pibot's home that the project never declared
- **THEN** the deployment reports it as not part of the project's set

### Requirement: A kept external package is a dated exception with an end
The system SHALL record every external package it keeps as an exception, name the capability it supplies, name the own extension meant to replace it, and keep the row that ends the exception open until the replacement carries the same capability.

#### Scenario: Web capability is still borrowed
- **WHEN** the daemon's agent reaches the public web through an outside package because the project has no own tool yet
- **THEN** the record names the package, the capability, the rule that requires it, and the row that removes it

#### Scenario: The replacement reaches parity
- **WHEN** the project's own extension carries the capability the exception borrowed
- **THEN** the exception ends, the outside package leaves the installed set, and the record says which measurement proved parity

### Requirement: A package is dropped only after its replacement carries the capability
The system SHALL sequence removal of an outside package after the project's own extension provides what the agent actually uses from it, and a removal that would leave a gap SHALL be recorded as owed rather than performed.

#### Scenario: Parity is not there yet
- **WHEN** removing a package would take away a capability the current work runs through
- **THEN** the removal stays an open row, the gap is named with the tools it would take away, and the package stays installed

#### Scenario: Parity is measured
- **WHEN** the own extension passes the tests that mirror the capability the outside package provided
- **THEN** the outside package is removed, and the removal is recorded with the measurement that allowed it

### Requirement: A removed toggle leaves its effect verified
The system SHALL, when it removes a package whose only job was to switch a capability on or off, verify that the capability is on through the kernel's own settings, and record the setting that now carries it.

#### Scenario: The switch package is gone
- **WHEN** the package that toggled a capability is removed from the installed set
- **THEN** the capability is still reachable to the agent, and the record names the setting that provides it instead of the package that used to
