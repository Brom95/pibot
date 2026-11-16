# agent-tool-review Specification

## Purpose
Keeps the standards by which a tool the repository adds to an agent's own session is written and reviewed present
in the machine rather than in one conversation, so a later review re-measures the earlier one instead of arguing
it again.

## Requirements

### Requirement: The machine carries the checklist for its own tools

The system SHALL install, machine-wide and for every project a session runs in, the checklist a review of the
tools a repository adds to an agent's own session works through. The checklist SHALL be found by the moment it
applies - a tool added, a tool changed, a review of the tool surface written - and SHALL NOT be a standing rule
repeated into every request. The checklist SHALL reach the text of a tool as well as its shape: the four parts a
description owes, and the source of any standard in it that this project did not measure itself.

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

### Requirement: A claim about a tool carries where its number can be re-run

Every claim a review rests on a measurement SHALL be recorded with its evidence in a dated research note kept with
the change that made the claim, naming what the next review is to re-measure rather than re-argue, and the review
SHALL state plainly which of its findings were measured and which were read off the shape of the code. When the
claim is about what a session spent, the note SHALL name the transcript it was read from and the window it was read
with, and the machine SHALL carry the instrument that reads a session transcript and counts the doors the agent
called and the shell readings they were to replace as two numbers, per window and for the whole session.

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
