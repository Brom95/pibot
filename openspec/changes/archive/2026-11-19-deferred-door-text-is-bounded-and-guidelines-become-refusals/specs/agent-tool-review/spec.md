# agent-tool-review

## ADDED Requirements

### Requirement: The text a door costs is bounded where it is actually paid

The machine SHALL bound the text of the doors it registers on the surface a session actually pays for: a door
that is deferred and loaded on demand is measured and bounded as deferred text, and the figure before any trim
is recorded with the date it was measured and the reading that produced it, so a later run can tell a shrink from
a drift.

#### Scenario: A deferred door grows back

- **WHEN** a row adds prose to a door that pi does not declare to the model
- **THEN** the surface test fails naming the deferred total, the bound it is over, and the reading that printed
  both

#### Scenario: A trimmed door says what it cost before

- **WHEN** a change lowers the text a door carries
- **THEN** the recorded figure names the number before the trim, the number after it, the day each was read, and
  the part of the door - description, parameter descriptions, guidelines, snippet - that lost the characters

### Requirement: Guidance a door gives in prose has a refusal where the rule bites

When a door's text warns the model away from a call the code can detect, the machine SHALL move that warning into
the refusal the code returns, whose text names what was wrong, what was wanted, and the exact call to send
instead. Prose that prevents something no code can detect stays in the door's text.

#### Scenario: A moved warning is still teachable

- **WHEN** a guideline sentence is removed from a door
- **THEN** a test makes the call that sentence warned against and quotes the refusal it now receives

#### Scenario: A rule no code can see is left in prose

- **WHEN** a guideline prevents a mistake the door cannot notice
- **THEN** the sentence stays in the door's text, and the change that removed it is not closed until the refusal
  exists