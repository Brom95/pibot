# openspec-workflow-access Specification Delta

## ADDED Requirements

### Requirement: Counts come from one call

The system SHALL answer, in a single call, how many task rows are open and how many are closed in each active change
and in a named change, reading the files at the moment of the call. The answer SHALL name the file each count came
from, so that a report and a re-check cannot disagree by silence.

#### Scenario: The closing report needs a number

- **WHEN** the agent is about to report the state of a change
- **THEN** one call gives the open count of that change with the file it counted, and the report uses that number

#### Scenario: Several changes are open

- **WHEN** the agent asks what is open in the repository
- **THEN** one call lists every active change with its open and closed counts, and no shell command was run to build
  the table

#### Scenario: A row is changed while the answer is being built

- **WHEN** the file on disk no longer matches what the call read
- **THEN** the answer says so rather than reporting a count that is no longer true

### Requirement: Closing a row carries its evidence

The system SHALL close one named row only together with the evidence line that row's own Verify line asked for, SHALL
write that evidence as the note under the row, and SHALL return the row as it was, the row as it became, and the counts
after the change. A row without a Verify line SHALL NOT be closed silently.

#### Scenario: Evidence given

- **WHEN** the agent closes a row and gives the measured output that satisfies its Verify line
- **THEN** the row is ticked, the evidence stands under it, and the answer carries the new open count

#### Scenario: No evidence given

- **WHEN** a close request arrives without evidence
- **THEN** nothing is written and the answer quotes the row's Verify line as the thing that is missing

#### Scenario: The row name is not there

- **WHEN** the named row does not exist in that file
- **THEN** nothing is written and the answer lists the nearest row names it did find

### Requirement: The wrapper answers in the CLI's own words

For every question the CLI can answer, the system SHALL run that CLI and pass its answer through, including its
failure. The system SHALL NOT invent an answer a failed CLI did not give, and SHALL NOT rephrase a schema or a template
it was given.

#### Scenario: The CLI answers

- **WHEN** the agent asks for a change's status, a spec, or an artifact's instructions
- **THEN** the answer is the CLI's own content, addressed by change name and the command that produced it

#### Scenario: The CLI refuses

- **WHEN** the CLI exits non-zero
- **THEN** the answer carries the exit code and the CLI's own message, and adds nothing

### Requirement: One call returns what is linked to a change

The system SHALL answer, in one call, the linked set of a change: its open rows with their Verify lines, the status of
its artifacts, the spec capabilities its delta touches, and the validation result.

#### Scenario: Picking up a change after a restart

- **WHEN** the agent resumes work on a change it has not read in this process
- **THEN** one call gives the open rows, the Verify lines they demand, the artifact states and the delta's capabilities

### Requirement: The wrapper's own version is visible and updated by word

The system SHALL report the installed OpenSpec version and the latest release published upstream, and SHALL answer an
update request with the exact command it would run, changing nothing until the reader asks for the named action.

#### Scenario: The agent asks what version this is

- **WHEN** the state is asked
- **THEN** the answer names the installed version, the latest upstream release, their dates, and whether this machine
  is behind

#### Scenario: An update exists

- **WHEN** the upstream release is newer than the installed version
- **THEN** the answer names the install command and no file was written

#### Scenario: Upstream cannot be reached

- **WHEN** the release query fails
- **THEN** the installed version is still reported and the answer names the unreachable part

### Requirement: The wrapper works wherever OpenSpec lives

The system SHALL take the repository as an argument and answer for that repository, so that the same tool serves
projects other than the one it was written in, and SHALL say plainly when the given directory holds no OpenSpec root.

#### Scenario: A different repository

- **WHEN** the call names another repository that uses OpenSpec
- **THEN** the counts and statuses come from that repository

#### Scenario: No OpenSpec root

- **WHEN** the named directory has no OpenSpec root
- **THEN** the answer says that, and creates nothing
