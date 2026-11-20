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

When the calls of a session are carried inside one wrapper tool - the mode in which the model is shown a script tool and every call it really makes sits in that script's text - the instrument SHALL state that mode where the two numbers stand, SHALL answer the doors read out of the scripts as counts of their own beside them, SHALL keep apart the doors whose script came back an error, and SHALL name the deeper reading that goes through the same record and names every script that died with the error it died on. A door count quoted in a report SHALL name the reading that printed it, and the count taken from the names on the calls SHALL NOT be merged with the count read out of the wrapper scripts: the same transcript can answer zero to one and hundreds to the other, so a bare door count names neither reading and cannot be re-taken by the command a later review would run.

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

#### Scenario: A door count names the reading that printed it

- **WHEN** a report quotes how many doors a session called, or how many readings of planning files its shell still did
- **THEN** the report names the reading that printed the figure, and the count read off the names on the calls and the count read out of the wrapper scripts stay apart rather than becoming one number
- **AND** the named reading gives that figure back when the next review runs it, and the other reading is allowed to answer zero for the same transcript only if it says, beside the zero, that this mode hides the doors