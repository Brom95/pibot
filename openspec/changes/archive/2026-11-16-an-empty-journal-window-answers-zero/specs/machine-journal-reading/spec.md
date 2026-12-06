# machine-journal-reading - delta

## MODIFIED Requirements

### Requirement: A machine with no journal is answered with a refusal

When the machine offers no journal the tool can read, or the asked scope is not reachable, the tool SHALL say that
in one sentence and SHALL NOT return a partial answer that reads like a complete one. A read that reached the
journal and found no line matching in the window is not such a case: the tool SHALL answer it with the count it
measured - zero - over the window it names, and SHALL NOT use refusal wording for it.

#### Scenario: No journal on the machine

- **WHEN** no journal reader exists on this machine or the asked scope cannot be reached
- **THEN** the answer says which of the two it is
- **AND** no other section of the answer is produced

#### Scenario: A window where nothing matches

- **WHEN** the read reaches the journal and the pattern matches no line in the window
- **THEN** the answer carries the measured zero and names the window it read
- **AND** the answer says nothing about the reading being refused
