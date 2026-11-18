# agent-tool-review Specification

## Purpose
Keeps the standards by which a tool the repository adds to an agent's own session is written and reviewed present
in the machine rather than in one conversation, so a later review re-measures the earlier one instead of arguing
it again.

## Requirements

### Requirement: The machine carries the checklist for its own tools

The system SHALL install, machine-wide and for every project a session runs in, the checklist a review of the tools
a repository adds to an agent's own session works through. The checklist SHALL be found by the moment it applies - a
tool added, a tool changed, a review of the tool surface written - and SHALL NOT be a standing rule repeated into
every request. The checklist SHALL reach the text of a tool as well as its shape: the four parts a description owes,
and the source of any standard in it that this project did not measure itself. A review of the surface SHALL state
what that surface costs every request, measured as characters and approximate tokens of the descriptions it sends,
and SHALL keep a budget for that cost in the repository, where a later run re-measures it against the baseline a
dated note records. A trim that removes a sentence carrying a measurement is a loss and not a saving.

#### Scenario: The checklist is complete enough to review against

- **WHEN** the checklist is opened to review or to write such a tool
- **THEN** it covers naming the call the tool replaces, the shape of a workflow over an API passthrough, names that
  do not clash across the machine, signal over plumbing, bounded answers with honest counts, refusals that teach,
  where the agent's authority boundary belongs, and what a description must say about its own actions

#### Scenario: A tool is added

- **WHEN** a session adds or changes a tool it intends the agent to call
- **THEN** the checklist is available to that session under the machine's own skills, with no path of this
  repository in it

#### Scenario: A review of the tool surface is written

- **WHEN** the reader asks what to improve about the agent's tools, or a review of them is being written
- **THEN** the review works through the checklist and names the number each of its claims rests on

#### Scenario: The apparatus that used to route the agent is gone

- **WHEN** a standing routing table or measuring apparatus is withdrawn from the machine
- **THEN** what it knew moves into the descriptions of the tools it steered, and no smaller table takes its place

#### Scenario: A description is checked as text

- **WHEN** the checklist is worked through the description of one tool
- **THEN** it asks for four things in that text: what the tool answers, the call it stands in for, which argument
  each action reads with what it answers, and what the tool does not answer and where that belongs instead

#### Scenario: A standard comes from outside this project

- **WHEN** the checklist or a review states a standard this project did not measure itself
- **THEN** it names where the standard came from and when it was read, beside the number this project measured

#### Scenario: The cost of the surface is measured, not felt

- **WHEN** a review reports that the surface's descriptions grew or were trimmed
- **THEN** it names the character and token figures, the file they were measured from, and that the figure is
  multiplied by every project the surface is installed into

#### Scenario: The budget is re-measured rather than re-argued

- **WHEN** a later change adds or rewrites a description
- **THEN** a run in the repository answers the current figures against the recorded baseline, and the change is
  refused only when a bound it states is crossed

#### Scenario: A sentence carrying a measurement survives a trim

- **WHEN** shortening a description would remove the measured case that put a sentence there
- **THEN** the review keeps the sentence and names the measurement, rather than reporting the token saving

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

### Requirement: A measurement that changes code names the text it changes

A measurement that changes a file in order to show what a test would catch - a mutation, a probe, a temporary
break - SHALL take the text it means to replace from the file it is about to change, SHALL refuse when that text
is not in the file, and SHALL name the file and the text it looked for in the refusal. Such a measurement SHALL
NOT report the absence of an effect as a result.

#### Scenario: The anchor moved

- **WHEN** the text the measurement means to replace is not in the file, because an earlier edit or an automated
  rewrite changed it
- **THEN** the measurement refuses, names the file and the text it looked for
- **AND** no byte of the file is written

#### Scenario: The anchor is there

- **WHEN** the anchor is found in the file
- **THEN** the measurement applies the change, runs the named test, and prints the anchor it used with the result
- **AND** the file is left as it was found

### Requirement: Text meant for another program travels as its own value

A measurement or a tool call that carries a longer text - an evidence note, a commit message, a line quoted from
a log - SHALL pass that text as a value of its own, and SHALL NOT fold it into the source of the script that
carries it, where the script's quoting can end it early.

#### Scenario: The text is longer than the script that carries it

- **WHEN** a note or a quoted line is given to a script as part of the script's own source
- **THEN** the call is refused or the text is corrupted, and this is measured rather than assumed
- **AND** the same text passed as one value of its own reaches the program unchanged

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
