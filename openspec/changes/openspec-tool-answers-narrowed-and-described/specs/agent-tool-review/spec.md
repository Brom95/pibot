# Spec Delta

## MODIFIED Requirements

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
