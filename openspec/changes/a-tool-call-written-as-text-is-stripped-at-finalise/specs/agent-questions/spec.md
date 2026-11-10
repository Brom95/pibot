## ADDED Requirements

### Requirement: The asking skill names the calling form the session can take

The skill that carries the asking rules of this project SHALL state which calling form a run uses to ask, and
SHALL say that a run without direct tool calls asks through the form its harness does execute. A question that
is written as prose instead of called reaches no dialog and no reader-side control, so the skill SHALL NOT
leave the calling form to be guessed from the run's own habits.

#### Scenario: A codemode-only run asks the Master

- **WHEN** an agent works in a run whose harness gives it no direct tool calls and asks the Master a question
- **THEN** the skill it reads names the script-callable form as the one that reaches the bridge, and the agent
  does not write the call into its answer text

#### Scenario: A run with direct calls asks the same question

- **WHEN** an agent works in a run that is given the question tool directly and asks the Master
- **THEN** the skill names that direct call as the form to use, and the same dialog reaches the reader
