## ADDED Requirements

### Requirement: The layer rules of this repository have one home

The rules that say what a package may know - the allowed arrows, the transitional arrows with the reason each was
signed for, what the composition root decides, who states an ending and who closes a draft, and the order the drain
spends its window in - SHALL be requirements of this capability spec. A guard that checks them SHALL read the table
this spec states, and no instruction file or document SHALL hold a copy of a rule this spec states.

#### Scenario: An import crosses a stated arrow

- **WHEN** a package imports another package the spec's table does not allow
- **THEN** the guard fails naming the package pair and the reason the table carries for it

#### Scenario: A rule is written in a document beside the spec

- **WHEN** a document states a layer rule this capability spec does not state
- **THEN** the guard fails naming the rule and the spec it belongs to, and the document is not the place it lives

### Requirement: A transitional arrow is recorded with the reason it was signed for

Every transitional arrow the boundary guard carries SHALL be recorded with the reason it stands and the work that ends
it, in the words the guard reads. An arrow whose record states no reason is a violation, not an exemption.

#### Scenario: An exemption carries no reason

- **WHEN** the guard meets a transitional arrow whose record names no reason and no ending
- **THEN** the guard fails naming that arrow

#### Scenario: The reason an arrow carries is read

- **WHEN** a reader asks why a package pair is allowed today
- **THEN** the answer is the record the guard reads, naming what the arrow excuses and what ends it
