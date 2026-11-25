# Spec Delta

## MODIFIED Requirements

### Requirement: The standing machine rules arrive from the extension that runs the session

The system SHALL compose the standing machine rules inside the extension every pi process of the machine loads, and
SHALL deliver them to a session as a named part of the prompt the harness can diff and replace. The rules SHALL NOT
depend on a file some installer copied into the machine beforehand. The standing rules SHALL also state the boundary
of a run's own history: a tool result and a notice the harness added are not a turn of the reader's, and a run that
finds no earlier reasoning of its own names that once and continues the task.

#### Scenario: A session starts with no rules file installed

- **WHEN** a pi process of this machine starts a run in a machine state where no rules file exists at the agent
  directory
- **THEN** the session is still shown the standing machine rules, as the same named prompt section the extension
  writes, and the harness reports that section among the parts of its prompt

#### Scenario: The standing text changes between two runs

- **WHEN** a session already running is handed a standing text that differs from the one it has
- **THEN** the harness patches only that part of the prompt rather than replaying the whole prompt to the model

#### Scenario: The run is told what a tool result is

- **WHEN** the standing machine rules a session is given are read
- **THEN** they name a tool result and a harness-added notice as not a turn of the reader's, and name what a run
  owes when it finds no earlier reasoning of its own: one sentence about that fact and the task continued

## ADDED Requirements

### Requirement: What a run narrates about its own history is measurable over the machine's sessions

The system SHALL provide one standing script that reads the machine's own session records and answers, for a window
it is given, how many thinking blocks it read, how many carry a marker of the remembered-instructions narration,
the rate per checkpoint per one thousand thinking blocks, and what each marked block followed.

#### Scenario: The narration rate is asked in one call

- **WHEN** a review asks how often this narration happens on this machine
- **THEN** one script prints the thinking blocks read, the marked blocks, the per-checkpoint rate per one thousand
  thinking blocks, and the shape each marked block followed, naming the window it read

#### Scenario: The measurement leaves the records as it found them

- **WHEN** the script has read a session store
- **THEN** every file it read is byte-identical to what it was before the run, and the answer says so by naming
  the window and the files it read

#### Scenario: A checkpoint is cleared of the narration

- **WHEN** the per-checkpoint numbers show one checkpoint at zero marked blocks over a window where it produced
  thinking blocks
- **THEN** the answer names that checkpoint with its block count, so the choice between checkpoints is made with
  a number rather than with an impression