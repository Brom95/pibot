# Spec delta: openspec-workflow-access

## ADDED Requirements

### Requirement: A row's criterion reaches the agent in full

The query call SHALL read a row's Verify line as the whole criterion the file holds: the label line and every
line indented deeper beneath it, joined into one sentence. It SHALL print that sentence whole wherever it
quotes a criterion - in the answer of open rows, in the whole-change answer, and in the refusal to close a row
without evidence. It SHALL NOT read a note that is not part of the criterion, the measured evidence a closed
row carries or the next row of the file, as part of a Verify line.

#### Scenario: a criterion that wraps over three lines

- **WHEN** a row's Verify sentence is written on a label line and two lines indented deeper
- **THEN** the answer carries all three as one sentence, joined with single spaces
- **AND** the words that sit only on the last line are present in the answer

#### Scenario: a closed row's evidence is not part of the criterion

- **WHEN** a closed row carries a measured note under its Verify line
- **THEN** the Verify the answer quotes ends where the criterion ends
- **AND** the note is not joined into it

#### Scenario: the closer refuses a tick without evidence

- **WHEN** a call asks to close a row and carries no evidence
- **THEN** the refusal quotes that row's Verify line whole
- **AND** the sentence it quotes is the one the file holds, not its first clause

#### Scenario: a criterion written on one line

- **WHEN** a row's Verify fits the line its label sits on
- **THEN** the Verify is that line, unchanged
