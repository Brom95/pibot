## ADDED Requirements

### Requirement: A long answer in the reader's own language carries its draft on record

An answer to the reader that is prose above the declared length and not in English MUST NOT be delivered while no draft record for it is on record. The gate MUST speak to the run rather than to the reader, and what it asked for MUST be written where the session can read it back.

#### Scenario: An undrafted long answer is redone, not delivered

- **WHEN** an assistant turn ends with prose above the declared length in a language other than English, and no record names a measured draft for it
- **THEN** an entry is appended to the session naming the missing draft and the numbers wanted, and the run is asked to continue
- **AND** the reader is not sent that text

#### Scenario: A drafted answer is delivered untouched

- **WHEN** the turn has a draft record naming a measured draft, or the answer is short, or it is in English
- **THEN** the answer is delivered as it stands and no entry is appended