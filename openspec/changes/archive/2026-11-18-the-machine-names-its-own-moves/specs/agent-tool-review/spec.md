# Spec Delta

## MODIFIED Requirements

### Requirement: A claim about a tool carries where its number can be re-run

Every claim a review rests on a measurement SHALL be recorded with its evidence in a dated research note kept with
the change that made the claim, naming what the next review is to re-measure rather than re-argue, and the review
SHALL state plainly which of its findings were measured and which were read off the shape of the code. When the
claim is about what a session spent, the note SHALL name the transcript it was read from and the window it was read
with, and the machine SHALL carry the instrument that reads a session transcript and counts the doors the agent
called and the shell readings they were to replace as two numbers, per window and for the whole session. The same
instrument SHALL answer the reach question across the sessions of a window - for each tool of the machine: was it
registered, was it declared to the model, was it called - and SHALL treat a session of the harness started from
inside another session as a session of its own, naming the call that started it, rather than as one shell call.
A measurement written for one run only, in a place the repository does not keep, SHALL NOT be cited as evidence a
later review can re-run. Every class the instrument counts SHALL be named in words that say what its pattern
matches, and a class quoted in a report SHALL NOT gather documents the machine's own doors do not answer. A check
written to show that something is absent SHALL be reported as a check that answered, when the absence is the
answer asked for, and SHALL NOT be counted among the wasted moves.

#### Scenario: A finding is written down

- **WHEN** a review reports a gap it measured in a tool's use
- **THEN** the note carries the source of the outside claim, the evidence quoted from the agent's own surface, and
  the number the next review re-runs

#### Scenario: A finding is inferred, not measured

- **WHEN** a finding rests on how names or text are shaped rather than on an observed call
- **THEN** the note says so, and says what sighting would confirm or close it

#### Scenario: The next review reads the note first

- **WHEN** a later review begins work on the same surface
- **THEN** it reads the newest dated note that touches tools, and disagrees with a number by re-measuring it

#### Scenario: A cost claim is read again from a later session

- **WHEN** a later review wants to know whether the doors it added took the shell readings down
- **THEN** it runs the instrument over the newest transcript, and the answer prints the door calls and the shell
  readings of planning files as two numbers for the window asked and for the session, beside the counts the earlier
  note recorded

#### Scenario: The reach question is re-measured, not remembered

- **WHEN** a review asks whether the doors kept out of the model's sight cost a session anything
- **THEN** the instrument answers, over the sessions of the window it is given, with the three counts per tool -
  registered, declared, called - and lists the nested harness sessions separately from the shell calls that
  started them

#### Scenario: A measurement that cannot outlive its run is not evidence

- **WHEN** a review would cite a figure produced by a script kept outside the repository
- **THEN** the figure is either re-taken by the instrument the repository keeps, or the finding is written as read
  off the code and says so

#### Scenario: a class name that promises more than the pattern matches

- **WHEN** the instrument prints a count of shell readings of planning files
- **THEN** the pattern behind that count names the files the doors answer - the checklist, the proposal, the
  design, a spec delta, the work record - and not any path under the planning directory
- **AND** the printed line names the class, so that a report can quote it without widening its meaning

#### Scenario: an absence that is the wanted answer

- **WHEN** a command in the session exists to show that a pattern occurs zero times, and it exits nonzero for
  exactly that reason
- **THEN** the instrument reports it as a check that answered, naming the count it returned
- **AND** the wasted-move count does not grow by it

#### Scenario: a call the harness sent back for another attempt

- **WHEN** a call in the session was returned by the harness to be tried again - a read record that expired, an
  anchor that was not in the file, a submit that applied in part
- **THEN** the instrument reports it in a class named for what happened, with its count for the window and for the
  session
- **AND** the wasted-move count does not grow by it, because the call was retried rather than wasted

#### Scenario: a sighting quoted from the record it came from

- **WHEN** a report quotes the calls that surrounded one numbered call of a transcript, and a later review wants
  that quote re-taken
- **THEN** the instrument prints those calls from the same walk it already makes, given the call number, and no
  second script is needed
- **AND** the figure or quotation in the report is re-taken by that one command

### Requirement: Text meant for another program travels as its own value

A measurement or a tool call that carries a longer text - an evidence note, a commit message, a line quoted from
a log - SHALL pass that text as a value of its own, and SHALL NOT fold it into the source of the script that
carries it, where the script's quoting can end it early. Text that would reach a file still carrying an
unresolved substitution marker SHALL be refused before the file is written, and the refusal SHALL name the marker
and where it stands in the text; the same text sent again, with the marker replaced by the value it was meant to
carry, runs, with one journal line for the event.

#### Scenario: The text is longer than the script that carries it

- **WHEN** a note or a quoted line is given to a script as part of the script's own source
- **THEN** the call is refused or the text is corrupted, and this is measured rather than assumed
- **AND** the same text passed as one value of its own reaches the program unchanged

#### Scenario: a marker reaches for a file

- **WHEN** a write or an edit carries text with an unresolved substitution marker in it
- **THEN** the first attempt is refused, naming the marker and the place it stands in the text
- **AND** the file is left unwritten, and the repeated call writes it with one journal line for the event

## ADDED Requirements

### Requirement: A check that reads the project's own work files survives the work finishing

A check that reads the project's own work files - a task checklist, a work record - SHALL ask about the shape of
those files, not about the state of the work in them, and SHALL NOT fail because the work it reads has finished.
Where nothing is left open, the check SHALL read the finished artifact whole, or say the work is finished and pass.

#### Scenario: the last row closed today

- **WHEN** such a check runs on the day its own change reached every row closed
- **THEN** it answers from the finished checklist's rows, or states that the work is finished and passes
- **AND** no test fails for want of open work

#### Scenario: a wrong path is not mistaken for finished work

- **WHEN** the check finds no work file at all where it looks
- **THEN** it fails, naming the directory it read
- **AND** finished work and a wrong path are told apart

### Requirement: A fixture for a shape of text is quoted from where it was seen

A test that pins a detector of text shapes - a prose tell, a class of calls, a pattern over documents - SHALL take
its failing fixture from the document or record where the shape was seen, so the red run can be checked against a
real sighting. A fixture invented from memory that passes against the un-fixed instrument is a vacuous fixture and
SHALL be replaced by the quoted one before the row that adds it closes.

#### Scenario: the invented fixture goes green too early

- **WHEN** a fixture written from memory passes against the instrument as it stands, before any code of the row is
  written
- **THEN** the row stays open, and the fixture copied out of the measured document - which goes red for the reason
  the row names - replaces it
- **AND** the replaced fixture and the document it came from are named in the row's evidence

#### Scenario: the red run is quoted as evidence

- **WHEN** the row's evidence quotes the failing test
- **THEN** it names the document the fixture was copied from, so a later reader can open that document and see the
  shape the test now pins
