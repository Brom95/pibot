# Delta: agent-tool-review

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: The installed surface names the repository it comes from

An answer reachable from any project on the machine SHALL name the repository that is the source of the agent-side
files this repository installs machine-wide, and the map from each installed file to its source. Where that checkout
is absent from the machine, the answer SHALL say so plainly and SHALL NOT invent a path.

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
