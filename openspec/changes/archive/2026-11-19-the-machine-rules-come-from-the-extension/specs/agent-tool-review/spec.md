# Delta: agent-tool-review

## ADDED Requirements

### Requirement: The standing machine rules arrive from the extension that runs the session

The system SHALL compose the standing machine rules inside the extension every pi process of the machine loads, and
SHALL deliver them to a session as a named part of the prompt the harness can diff and replace. The rules SHALL NOT
depend on a file some installer copied into the machine beforehand.

#### Scenario: A session starts with no rules file installed

- **WHEN** a pi process of this machine starts a run in a machine state where no rules file exists at the agent
  directory
- **THEN** the session is still shown the standing machine rules, as the same named prompt section the extension
  writes, and the harness reports that section among the parts of its prompt

#### Scenario: The standing text changes between two runs

- **WHEN** a session already running is handed a standing text that differs from the one it has
- **THEN** the harness patches only that part of the prompt rather than replaying the whole prompt to the model

### Requirement: The standing rules are measured as they are composed

The system SHALL state the standing rules as one text the tests measure as they ship: a bound on its size, a bound on
the share of its sentences that run long, and an assertion that it names the way to a tool the session was not shown
beside the shell that way comes before. Neither number SHALL be read out of a file the installer owns.

#### Scenario: The standing text grows past its bound

- **WHEN** the composed standing text exceeds the bound the surface check states
- **THEN** the check fails naming the measured character count and the bound, and the text does not ship

#### Scenario: The standing text goes stale against the live surface

- **WHEN** the standing text describes tools or counts of the machine surface that the run-start message also reports
- **THEN** the standing text carries no such copy: the mode, the tool names and the counts come from the message the
  process writes about itself

### Requirement: The installer writes no rules file into the agent directory

The installer of this repository SHALL NOT copy or own a rules file at the agent directory, and its check SHALL NOT
report one. A file at that path belongs to whoever put it there.

#### Scenario: A reader keeps his own rules file

- **WHEN** a file named AGENTS.md sits at the agent directory and this repository's installer runs over it
- **THEN** the installer neither reads it, reports it, nor rewrites it

#### Scenario: The machine used to have the installed copy

- **WHEN** the installed copy is removed from a machine that had it
- **THEN** the installer's check answers that nothing is missing, and a pi process started afterwards still reads the
  standing rules from the extension
