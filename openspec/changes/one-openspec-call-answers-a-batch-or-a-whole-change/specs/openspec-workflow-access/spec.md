# openspec-workflow-access Specification Delta

## ADDED Requirements

### Requirement: A list of OpenSpec questions answers in one call

The system SHALL answer a list of questions about one OpenSpec project in a single call, each answer under the question
that produced it, in the order the caller gave. The call SHALL NOT write anything, whatever the list holds. A list the
answer would not fit SHALL be refused whole, naming its length, and nothing runs for it.

#### Scenario: A change is picked up after a restart

- **WHEN** one call asks for the open rows, the artifact states, the validation and the counts of one change
- **THEN** four answers come back under four headings from one call, and no shell command ran between them

#### Scenario: The list is too long for one answer

- **WHEN** a list arrives whose answers would not fit the cap the answer is allowed
- **THEN** the call is refused, the refusal names how many questions were asked, and 0 commands ran

#### Scenario: One question of the list is malformed

- **WHEN** one element names an action that does not exist or is missing the argument it needs
- **THEN** that element answers with the refusal the same question would get alone, and the other elements are answered

### Requirement: A linked answer carries the whole change

The system SHALL answer, for a named change, in one call: its identity (root, schema, change name), the state of its
artifacts in the CLI's own words, its open rows with the Verify lines they demand, the spec capabilities its delta
touches, the result of validating the change, and its row counts. Each part SHALL name the command or the file it came
from, so that a report can quote one part and say where that number stands.

#### Scenario: Picking a change back up

- **WHEN** the agent resumes a change it has not read in this process
- **THEN** one call gives the rows and their Verify lines, the artifact states, the delta's capabilities and the
  validation result, and the run needs no second question to start working

#### Scenario: A part has no answer

- **WHEN** the change has no delta directory, or the CLI refuses to validate it
- **THEN** that part says what it is (no delta, or the CLI's own refusal), and the other parts are answered anyway
