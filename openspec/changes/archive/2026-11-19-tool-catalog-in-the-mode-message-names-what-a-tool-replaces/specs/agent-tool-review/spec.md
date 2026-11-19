## ADDED Requirements

### Requirement: The mode message names what a ready-made tool replaces in the shell

The system SHALL carry, in the message that tells a script-only session its tool mode, a catalog of the ready-made tools the process reports, with one line for each kind of work those tools answer and a tag on every line naming the shell work it replaces. The catalog SHALL be built from what the process reports, and the machine SHALL refuse a ready-made tool that has no line and no tag, naming that tool.

#### Scenario: A script-only run begins where tools are reported

- **WHEN** a session in the script-only tool mode begins a run and the process reports ready-made tools the model is not shown
- **THEN** the message names those tools grouped by the work they answer, and each group says in its tag which work in the shell it takes over

#### Scenario: A tool arrives with no line in the catalog

- **WHEN** a tool is registered in the machine's extension and the catalog built for a script-only session carries no line for it
- **THEN** the check over the message fails, naming that tool, and the tool stays out of the session until the line and its tag are written

#### Scenario: The run expects a tool this process does not report

- **WHEN** the message is composed for a process that reports no such tool, whatever the run has seen of that name elsewhere
- **THEN** the message does not name the tool, and the refusal a script gets for calling it says what the process does offer instead

### Requirement: A reading counts the shell work a tagged tool would have answered

The system SHALL offer a reading, over the session files the machine already writes, that counts the runs reaching for the shell for work the catalog tags to a ready-made tool, and that reading SHALL print its own baseline so the next reading compares against a number and not against memory.

#### Scenario: The reading is taken after the catalog arrives

- **WHEN** the reading runs over session files written after the catalog reached the mode message
- **THEN** it prints the runs carrying a shell call for tagged work and the calls made to those tools, next to the baseline figures the reading itself names