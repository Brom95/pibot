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

### Requirement: The route table meets the shell call it routes

The system SHALL apply the routing table at the moment a shell call is made, rather than only stating it where
a session may or may not read it: at most one refusal per row per session, and that row's question answered
better in place afterwards, by the program the row points at. The guard SHALL invent nothing: it runs a program
and keeps the caller's own command as the fallback.

#### Scenario: A row is asked of the shell for the first time in a session

- **WHEN** a session asks the shell a question the table assigns to another tool, and the row has not been
  spoken about this session
- **THEN** the call is refused, the refusal names the tool that answers the row, and it says the row is refused
  once so that sending the command again is a way through rather than a wall

#### Scenario: The same row comes back after the refusal

- **WHEN** the row is asked again in the same session and a better answer to the same question exists
- **THEN** the call runs the program the row points at, the answer carries the sentence naming what was
  substituted and why, and the command the caller asked for stands behind it and answers if the better one finds
  nothing

#### Scenario: The call is the shell's own, or the guard would only make it worse

- **WHEN** the search is for a literal phrase the table gives to the shell, or the command changes something on
  disk, or the call is more than one question at once, or the row's answer is the index program the shell runs
- **THEN** the command runs unchanged, in every policy the guard can be set to

#### Scenario: A sentence the guard states is a claim about the session

- **WHEN** the guard annotates a call, or states how many calls of a row the session has seen
- **THEN** the tally moved once for that call, not once per half of the mechanism that meets it, and a result
  the guard never saw asked is not annotated at all

#### Scenario: The stance is the machine's to set, not the file's

- **WHEN** a session is started with the policy or the ceiling on refusals set in its environment
- **THEN** both are read at the call, a policy the file does not name is reported rather than obeyed, a ceiling
  of zero refuses nothing and answers the row from its first call, and a number that is not a number falls back
  to the default of one
