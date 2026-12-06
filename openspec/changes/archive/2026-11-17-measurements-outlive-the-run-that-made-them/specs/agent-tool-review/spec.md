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
later review can re-run.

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

### Requirement: The installed surface names the repository it comes from

An answer reachable from any project on the machine SHALL name the repository that is the source of the agent-side
files this repository installs machine-wide, and the map from each installed file to its source. Where that checkout
is absent from the machine, the answer SHALL say so plainly and SHALL NOT invent a path. The same answer SHALL name
where the harness that runs the session is installed, so that a session reading that program's own code reaches it
without writing the path from memory, and SHALL NOT name a harness path it has not read.

#### Scenario: A session in another project finds the source without a hunt

- **WHEN** a session running in a project that is not this repository asks where the tool surface it is using comes
  from
- **THEN** one answer names the source repository and the installed-file to source map, and no filesystem search
  was needed to get there

#### Scenario: Absent checkout is an honest answer

- **WHEN** the machine carries the installed files but not the repository they came from
- **THEN** the answer names the installed paths and says the source is absent from this machine

#### Scenario: A defect found elsewhere reaches its source

- **WHEN** a session in another project finds a defect in the installed surface and records the finding in its own
  work
- **THEN** the answer it got names the source repository, so the finding can be carried there instead of dying in
  the other project's checklist

#### Scenario: The program running the session is named, not guessed

- **WHEN** a session asks the surface answer where the harness that runs it is installed
- **THEN** one line names that installation path as read from the machine, and the session can read code there
  without a search or a remembered path

## ADDED Requirements

### Requirement: A reach claim is settled by a live probe

A review that claims a session can reach a tool the model is not shown SHALL settle it by starting one session of
the harness with the tools that read the filesystem withheld, asking that tool by its exact call, and quoting what
the probe cost: the project it ran in, the tools withheld, and the number of calls it took. A claim of reachability
read from a harness's documentation alone SHALL say that it is a reading of documentation.

#### Scenario: The probe runs

- **WHEN** a review reports that a door hidden from the model is still reachable
- **THEN** it names the probe: the other project the session ran in, the tools it was denied, the exact call made,
  and the calls it cost

#### Scenario: The price of a search is shown, not assumed

- **WHEN** the probe asks the surface's own counts twice, once before a tool search and once after it
- **THEN** both count-pairs are quoted apart, so that what the search added is visible as a number

#### Scenario: No probe was run

- **WHEN** a reachability claim arrives with no probe behind it
- **THEN** the claim is labelled as a reading of documentation, and the note says what probe would confirm it

### Requirement: A cited failure is reproducible when the row closes

Evidence written under a closed task row that cites a failing run - a test that went red, a count printed - SHALL
name the reading that reproduces that failure at the moment the row closes. Where the subject of that test is
already in the working tree, the reading SHALL be taken against the commit the change starts from, and the note
SHALL say which commit and which file were run. A failure quoted from memory is not evidence, and the row stays
open until the reading is taken.

#### Scenario: The implementation is already in the tree

- **WHEN** a row would close on the words of a red test whose subject the working tree already holds
- **THEN** the evidence names the reading that printed those words now - the previous commit, the file run - and
  the row closes only after that reading exists

#### Scenario: The red is quoted live

- **WHEN** the failing run was watched in the same working tree the change edits
- **THEN** the evidence quotes that run and names the command, with no reproduction asked for

#### Scenario: A reproduction disagrees with the remembered red

- **WHEN** the reproduction prints a different failure from the one the row remembered
- **THEN** the note quotes what was printed, says what was expected, and the row is not closed on the remembered
  words
