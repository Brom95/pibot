## ADDED Requirements

### Requirement: A cut tool block shows the call from its arguments

When the text of a tool action runs past what one block of this presentation carries, the part shown SHALL begin at
the arguments the call carried, and the tool's name SHALL be carried once, in the block's summary line, and SHALL NOT
head the shown text a second time. What the block leaves out stays stated by its cut note, with the measured size.

#### Scenario: A long call's shown text starts at its arguments

- **WHEN** a tool call whose text runs past the block budget is rendered at the full detail level
- **THEN** the shown body begins with the arguments the call carried

#### Scenario: The tool's name is carried once

- **WHEN** a tool call block is rendered at the full detail level
- **THEN** the block's summary line names the tool and the shown body does not name it again at its head
