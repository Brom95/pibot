# telegram-bridge: specification delta

## ADDED Requirements

### Requirement: A run that wrote a tool request as text is told which name it wrote

The bridge SHALL read the tool name out of the request the run wrote as text, and SHALL name that tool in the
line it sends the reader for that ending, together with the fact that the harness declares no tool of that
name. Where the text carries no readable name, the line SHALL stay the sentence written for this ending
without one: the bridge SHALL NOT name a tool it did not read from the text.

#### Scenario: The run reached for a tool this session was not given

- **WHEN** a run ends with its whole assistant text holding a tool request naming `read`, and the harness
  declares no tool of that name
- **THEN** the reader's closing line names `read` and says plainly that no such tool is declared in the run,
  and it still does not show him the markup itself

#### Scenario: The request carries no readable name

- **WHEN** a run ends with tool-request markup that holds no `<function=` name
- **THEN** the reader gets the closing line as it is worded today, with no tool named and nothing invented

### Requirement: The ask the bridge sends for an unexecuted call says what failed

For the ending whose tool request never ran, the bridge SHALL ask the agent in words that name the tool the
run reached for and state that the harness declares no tool of that name. The ask SHALL NOT ask the agent to
re-issue the request in a different form while its name is what the harness could not take.

#### Scenario: The name is what the harness could not take

- **WHEN** the agent of a session is asked for the answer its run did not write, and that run's request named
  `code`
- **THEN** the ask quotes the name `code` and states that no tool of that name is declared, beside the
  standing instruction that the run is not finished and the reader has no answer

#### Scenario: The bound on asking is what it was

- **WHEN** runs of one session end this way one after another
- **THEN** the bridge asks at most as many times in a row as it does today and then stops asking

### Requirement: The journal names the tool the run reached for

The journal line that records an ending whose tool request never ran SHALL carry the tool name read out of the
text, and SHALL record no name when the text carried none.

#### Scenario: A reader diagnoses from the log

- **WHEN** a run of chat 123456789 ends with a request naming `tools.write`
- **THEN** the journal line for that ending carries `tools.write`, so the log alone tells him which name the
  run reached for
