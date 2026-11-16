# openspec-workflow-access delta

## ADDED Requirements

### Requirement: A checklist row is created with its context

The writing door SHALL refuse a call that adds a row to a change's checklist when that call carries neither the
files the row touches nor a note about it, and the refusal SHALL name the row's Verify line and the argument that
was not given. A refused call writes nothing: neither the checklist nor the record beside it changes.

#### Scenario: A row with no context is refused

- **WHEN** a call adds a row carrying only its text and its Verify line
- **THEN** the call is refused, the checklist keeps its rows untouched, and the refusal quotes the Verify line of
  the row that was asked for

#### Scenario: A note alone is context enough

- **WHEN** a call adds a row with one sentence of note and no files
- **THEN** the row is written, because the note is context the next session can read

#### Scenario: The refusal says which argument was missing

- **WHEN** the row is refused for having no context
- **THEN** the answer names the arguments that carry files and notes, so the caller can make the call again with
  them

### Requirement: One call writes a row and its record entry

The writing door SHALL write a new checklist row and the context attached to it as one act: the row enters the
checklist and the files and notes enter the record beside it under the row's number, or neither is written. The
answer SHALL carry the counts of the checklist after the write and the number of the row it wrote.

#### Scenario: Both halves appear together

- **WHEN** a row is written with its files and its notes
- **THEN** the checklist holds the row and the record holds that row's number with the same files and notes

#### Scenario: A record that cannot be written leaves no row

- **WHEN** the record beside the checklist cannot be written
- **THEN** the checklist keeps its previous rows, and the answer says the write did not happen

#### Scenario: The row just written is the row offered next

- **WHEN** the work door is asked for the next task after the write, and that row is the first open row of the
  checklist
- **THEN** it offers that row with the criterion the writing call carried and the files and notes it attached

### Requirement: A written row joins the shape of its checklist

The writing door SHALL take the group, the row number, the checkbox and the indent of the Verify continuation from
the checklist file it writes into, and it SHALL place the row in the group the call names or, when the call names
none, in the last group the file holds.

#### Scenario: A file that indents its Verify line keeps that indent

- **WHEN** a row is written into a checklist whose Verify lines are indented by two spaces
- **THEN** the new row's Verify line carries the same two spaces, and the file parses as it did before

#### Scenario: The number follows the group

- **WHEN** a row is added to a group that already holds three rows
- **THEN** the new row carries the group's next number, and no existing row is renumbered

### Requirement: An artifact is written whole through the door

The writing door SHALL write a change's `proposal.md`, `design.md` and `tasks.md`, and a delta under
`specs/<capability>/spec.md`, from content the call carries, and it SHALL refuse a delta whose capability has no
directory under `openspec/specs/`, naming the capabilities that do.

#### Scenario: A named capability that does not exist is refused

- **WHEN** a call writes a delta under a capability directory that is not in the project's specs
- **THEN** the call is refused, no file is created, and the answer lists the capabilities the project holds

#### Scenario: The guidance of the kind reaches the caller

- **WHEN** the caller asks the project door for the instructions of an artifact kind
- **THEN** the same kind written through this door keeps the sections those instructions name

### Requirement: The doors name each other's questions

The system SHALL carry in the description and the argument list of each OpenSpec door - the door that asks the
project's questions, the door that answers where the work stands, and the door that writes artifacts - the
questions that door does not answer and the door and call that do. No question is offered at a door that cannot
answer it.

#### Scenario: An agent hunting for the next row reads the project door first

- **WHEN** the questions and arguments of the project door are read by a session looking for the next row to work
- **THEN** that text names the work door and spells out the call that asks the next task there

#### Scenario: An agent hunting for validation reads the work door first

- **WHEN** the questions and arguments of the work door are read by a session looking for the change's strict
  validation
- **THEN** that text names the project door and spells out the call that asks the validation there

#### Scenario: An agent hunting for a row that is not written yet reads the writing door

- **WHEN** the questions and arguments of the writing door are read by a session that has a row to add
- **THEN** that text names the context the row must carry and the call that closes a row once it is done

#### Scenario: No question lives at two doors

- **WHEN** the argument lists of the three doors are read together
- **THEN** no question appears in two lists, and each list names the door where the missing question lives

## REMOVED Requirements

### Requirement: The two doors say which questions belong to which

(Reason: superseded by "The doors name each other's questions", which covers the writing door added by this change instead of only the reading and the work doors.)
