# self-review

## ADDED Requirements

### Requirement: The review runs on finished work and on the reader's word

A review phase SHALL run after a unit of work has finished and only when the reader has asked for it. It SHALL NOT
run while work is open, and no automatic trigger SHALL start it.

#### Scenario: Work is still open

- **WHEN** the agent has unfinished work in front of it and the numbers look worth reading
- **THEN** the review is not run, and the agent says the phase waits for the work and for the reader's word

#### Scenario: The reader asks

- **WHEN** the reader asks for the review of the work that just finished
- **THEN** the phase runs against the window since the previous reading, and its numbers come from the instrument, not from recollection

### Requirement: Every number the review quotes comes from one instrument

The review SHALL take its numbers from the census reading, kept in a ledger row with the two instants of the window
it counted, and SHALL print each number as the instrument printed it. A number held only in prose SHALL NOT be
restated as a measurement.

#### Scenario: A reading exists from before

- **WHEN** the ledger holds an earlier row
- **THEN** the report prints the earlier window beside this one, with `better` or `worse` on each share it compares

#### Scenario: The ledger holds something unreadable

- **WHEN** a ledger line is not a row the instrument wrote
- **THEN** the reading is refused by path and line number, and nothing is written to the ledger

### Requirement: What the sessions said was missing is read from what they wrote

The inventory of what a user is short of SHALL be built from the machine's own records: the declared passes quoted
with their reasons, the shell calls no row of the routing table covers, and the guard's refusals and substitutions.
A proposed change that is not traceable to one of these SHALL be labelled as the agent's own guess.

#### Scenario: No session declared a pass

- **WHEN** the window holds zero declared passes
- **THEN** the review says the inventory is empty, and any change it proposes is marked as a guess rather than a complaint

### Requirement: A change is proposed as a prediction, applied on the reader's word, and judged at the next reading

Every proposed change SHALL carry a metric, the number it holds now, the number it must reach, and the window it will
be measured in. Nothing SHALL be applied before the reader asks for it. At the next reading each open prediction
SHALL be judged against the number, and one that failed SHALL be reverted with the reason recorded.

#### Scenario: A prediction fails

- **WHEN** the next reading shows a metric moved the wrong way
- **THEN** the change is reverted, and the failure is written where the next review will read it before proposing the same thing again

#### Scenario: A change is proposed without a number

- **WHEN** a proposal states an intention but names no metric
- **THEN** it is not recorded as a prediction, and it cannot be confirmed or refused by the next reading
