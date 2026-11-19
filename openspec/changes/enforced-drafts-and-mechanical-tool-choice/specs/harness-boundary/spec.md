## ADDED Requirements

### Requirement: The tools a coding session needs are declared without the model deciding

At session start the code-pattern search tools offered by the repository's lens extension are in the tool set declared to the model. Where nothing is offered, the tool set is left as it is and the journal says so.

#### Scenario: A session starts where the tools are offered

- **WHEN** a session of this repository starts and the lens extension declares its situational tools
- **THEN** the code-pattern search tool stands declared before the model asks for anything, and the model's own activation call is not needed

#### Scenario: A session starts where nothing is offered

- **WHEN** the lens extension declares no such tool
- **THEN** the declared set is unchanged and the journal names that nothing was offered

### Requirement: A text search aimed at source files is refused with its replacement named

A shell call that text-searches source files is blocked before it runs, with a reason naming the code-pattern tool and the pattern that matched. The same shape of call over logs, configuration or work records runs unchanged.

#### Scenario: A source search is refused

- **WHEN** a tool call runs a text search over files of a source kind
- **THEN** the call is blocked with a reason naming the code-pattern tool and the matched pattern

#### Scenario: A reading of logs or work records is not refused

- **WHEN** the same shape of call searches a log, a configuration file or a work record
- **THEN** the call runs unchanged

### Requirement: A compaction leaves the way back in the session's own record

When a session compacts, one entry is appended naming the recall door and the arguments that make it travel: the session identity, the work tree, and the instruments this repository ships for measuring its own sessions.

#### Scenario: A compaction leaves one pointer

- **WHEN** a compaction of the session finishes
- **THEN** exactly one such entry stands appended, and a later compaction appends its own entry rather than repeating the first