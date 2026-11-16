# statusline-element-placement

## MODIFIED Requirements

### Requirement: The status line offers a change element and a progress element

The system SHALL make the change an OpenSpec project's work stands on, and the share of that change's tasks
closed, two elements a status line is made of, each with its own visibility and position, defaulting to
visible and in the footer like every other element. The count is spoken as tasks, because the checklist the
reader sees is `tasks.md` and the workflow calls its entries tasks; the figures it counts do not change.

#### Scenario: A chat that configured nothing gains both

- **WHEN** a chat that has touched no statusline setting renders a status line for a project holding an open change
- **THEN** the footer carries the change's name and the share of its tasks closed, among the other default elements

#### Scenario: The progress element says what it counts

- **WHEN** the progress element is rendered for a change with 12 tasks closed of 40
- **THEN** its text identifies both the closed count and the total, and reads as a share of tasks rather than of any other thing

#### Scenario: A name that is not an element is refused with the names that are

- **WHEN** a setting names a status line part the machine does not hold
- **THEN** the refusal lists every element the machine holds, including the change and the progress elements

#### Scenario: Both elements switch off separately

- **WHEN** the reader turns the progress element off and leaves the change element on
- **THEN** the status line carries the change's name and no share of tasks, and the choice survives a restart

## ADDED Requirements

### Requirement: What a status line waits on is named a task

The system SHALL name a checklist entry a task in every sentence a status line or a `/status` answer speaks
to the reader: the line that says what a paused or blocked goal waits on, and the line that says a change
has no checklist written yet. A change whose checklist holds nothing is told to the reader as holding no
tasks written yet, and not as holding no rows.

#### Scenario: A goal that waits names the task it waits on

- **WHEN** a change's goal is blocked on an entry of its checklist and the reader asks for the project's work
- **THEN** the answer names that entry as the task the work waits on, in the words the checklist holds it in

#### Scenario: A change with nothing written yet says so about tasks

- **WHEN** the reader asks for the work of a change whose `tasks.md` holds no entries
- **THEN** the answer says no tasks are written yet, and no line of it calls the missing entries rows
