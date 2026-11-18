# Delta: agent-tool-review

## ADDED Requirements

### Requirement: The machine rules name the way to a tool, not the tools of one repository

The system SHALL carry, in the machine-wide rules text every session of this machine reads, one named way to reach a
tool that is registered on the machine and not declared to the session, and SHALL NOT list such tools by the names
one repository gave them. The rules SHALL state that a session is to ask that way for tools before it does through
a shell work that a registered tool already answers.

#### Scenario: A registered tool is hidden from the model

- **WHEN** a tool registered on this machine is not declared to a session
- **THEN** the standing rules text names the call that finds it, and no name of that tool appears in that text

#### Scenario: A session is about to rebuild a tool in a shell

- **WHEN** the standing rules text is read by a session about to run a shell command answering something a
  registered tool answers
- **THEN** the rules tell it to ask for tools first, and name that asking as the step before the shell rather than
  an alternative to it

#### Scenario: A list of names is withdrawn from the standing text

- **WHEN** the rules stop naming the tools of one repository
- **THEN** the figures saying what each hidden tool costs or saves every request stay in the standing text or in
  the change that withdrew the list, so the withdrawal reads as a measured trim and not as a lost fact

### Requirement: A session is told which tool mode it runs in

The system SHALL tell a session whose harness runs every tool call through a script what that mode is, at the start of
a run, and SHALL name in the same message the tools the repository registers that the model is not shown, the way a
script calls them, and the counts the process reports for its own surface. A session in another mode SHALL NOT be
handed that message.

#### Scenario: A codemode-only run begins

- **WHEN** a session whose harness reports the script-only tool mode begins a run
- **THEN** the session is handed a message naming that mode, naming the registered tools of this repository that the
  model is not shown, and stating as three numbers how many tools that repository registers, how many are declared to
  the model and how many are hidden

#### Scenario: A run begins in another mode

- **WHEN** a session whose harness does not report the script-only tool mode begins a run
- **THEN** no mode message is handed to it, and the tools of that repository keep the reach their own definitions
  declare

### Requirement: A script-only session is not declared a model-side finding call

The system SHALL keep the model-side tool-finding call out of the tools declared to a session whose harness runs every
tool call through a script, and the standing rules text SHALL name the finding call that lives inside the script as
the way to a tool the session was not shown.

#### Scenario: The model-side finding call is declared to a script-only session

- **WHEN** a session in the script-only tool mode has the model-side finding call among its declared tools
- **THEN** the extension removes it from the declared set, and every tool that repository registers stays registered
  and callable from a script

#### Scenario: A session looks for the way in the standing text

- **WHEN** a session reads the machine rules for the way to a tool it was not shown
- **THEN** the rules name the finding call that answers from inside a script, and name asking it as the step before a
  shell does the same work by hand
