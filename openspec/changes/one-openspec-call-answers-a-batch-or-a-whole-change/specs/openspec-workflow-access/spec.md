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

### Requirement: A question asked of a read never writes to the project

The system SHALL answer the read verbs from the read call and refuse its write verbs there in words that name the tool
which asks for the caller's named word first, running no command for a refused verb and offering no write verb in the
schema of the read call.

#### Scenario: A read is asked to archive

- **WHEN** the read call carries the archive verb with a change name
- **THEN** the answer refuses in the reader's words, sends the caller to the tool that asks for the name to be
  repeated, and 0 commands ran

#### Scenario: The reads stay available

- **WHEN** the schema of the read call is read
- **THEN** it offers the read verbs and no write verb

## MODIFIED Requirements

### Requirement: The wrapper works wherever OpenSpec lives

The system SHALL take the repository as an argument and answer for that repository, so that the same tool serves
projects other than the one it was written in, and SHALL say plainly when the given directory holds no OpenSpec root.
The command the answer is built from SHALL run in the repository the call named, so that one answer never carries
counts from one project and words from another.

#### Scenario: A different repository

- **WHEN** the call names another repository that uses OpenSpec
- **THEN** the counts and statuses come from that repository

#### Scenario: No OpenSpec root

- **WHEN** the named directory has no OpenSpec root
- **THEN** the answer says that, and creates nothing

#### Scenario: The command runs where the call pointed

- **WHEN** the call names a repository that is not the one this process works in
- **THEN** the command producing the answer runs in the named repository, and the answer carries neither the process's
  own directory nor its change names

### Requirement: One call returns what is linked to a change

The system SHALL answer, for a named change, in one call: its identity (root, schema, change name), the state of its
artifacts in the CLI's own words, its open rows with the Verify lines they demand, the spec capabilities its delta
touches, the result of validating the change, and its row counts. Each part SHALL name the command or the file it came
from, so that a report can quote one part and say where that number stands. This requirement replaces the narrower
promise this same file carried before (the linked set without identity, without counts, and without the source of each
part): one text, not two that say different amounts.

#### Scenario: Picking up a change after a restart

- **WHEN** the agent resumes work on a change it has not read in this process
- **THEN** one call gives the open rows, the Verify lines they demand, the artifact states and the delta's capabilities

#### Scenario: A part has no answer

- **WHEN** the change has no delta directory, or the CLI refuses to validate it
- **THEN** that part says what it is (no delta, or the CLI's own refusal), and the other parts are answered anyway

#### Scenario: The counts ride with the parts

- **WHEN** an agent reads a linked answer in order to write its report
- **THEN** the row counts come with it, stamped with the file they were counted from, and no second question is needed
