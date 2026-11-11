# Spec Delta

## ADDED Requirements

### Requirement: A code question is asked of a code-intelligence tool before the shell

The system SHALL answer a question about a named program element — where it is defined, who calls it, where
it is used, what its body holds, what an edit would break — with a code-intelligence tool, and SHALL keep
the shell for what only the shell answers: a literal string, a build, a test run, version history, and the
journal of a running service. The rule is about the question, not about the convenience of the tool that
answers it.

#### Scenario: The agent wants the callers of a function

- **WHEN** the question names a program element and asks what refers to it
- **THEN** the answer comes from a tool that reads the code as symbols, and no shell search for the element's
  name is issued

#### Scenario: The agent has a literal string

- **WHEN** the thing to find is a log prefix, a wire field name or a sentence, with no program element to
  resolve
- **THEN** the shell's text search stays the route, and no code-intelligence call is paid for it

#### Scenario: The agent wants the text of a whole file

- **WHEN** the need is to read a file, in part or whole
- **THEN** the file reader is used, and the file is not printed through the shell to be read from its output

#### Scenario: The question is about a machine or a process

- **WHEN** the question is what a service logged, what a build printed, or what version control holds
- **THEN** the shell answers, and the rule above does not pretend otherwise

### Requirement: The route between the shell and the tools is one table the installer writes

The system SHALL carry the routing in one machine-wide table that the repository owns and the installer
installs: for each kind of question, the tool that answers it, and the row for what stays the shell's. The
table SHALL name no tool a session of this machine cannot be given. The measurement that counts what the
agent actually asked SHALL group its numbers by that table's rows, so a number in the report and a row in
the table name the same thing.

#### Scenario: A row is added to the table

- **WHEN** the table grows a row for a kind of question
- **THEN** the tool it names is one a session is declared to hold, and the check over the table refuses the
  row when it is not

#### Scenario: The measurement finds a question no row answers

- **WHEN** the count groups the calls by the table's rows and something falls outside every row
- **THEN** the report names that group, and the change that closes it either adds a row or says why the
  shell keeps it

#### Scenario: A tool leaves the machine

- **WHEN** a tool the table names stops being declared to sessions
- **THEN** the same run either replaces the row or deletes it, and the table is never left pointing at a road
  that closed
