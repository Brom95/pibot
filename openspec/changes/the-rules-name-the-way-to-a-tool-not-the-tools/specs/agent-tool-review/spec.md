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