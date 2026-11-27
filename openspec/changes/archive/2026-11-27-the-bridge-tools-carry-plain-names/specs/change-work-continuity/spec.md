# change-work-continuity delta

## MODIFIED Requirements

### Requirement: A first run hears the state of the work, open or quiet

The system SHALL give the first run of a session in a project holding an open change a briefing it did not ask for:
the change the work stands on, its closed, open and total row counts with their share, the goal state and the row
that is next. In a project whose OpenSpec root holds no open work, that briefing SHALL name the quiet state instead
of adding nothing. A project with no OpenSpec root gets no briefing, and a session is briefed once.

#### Scenario: A new session in a project with work open

- **WHEN** a session begins its first run in a project whose change holds open rows
- **THEN** that run carries the briefing, and the session asks no question to learn what it says

#### Scenario: A project whose changes are all archived hears the quiet state

- **WHEN** a session begins its first run in a project whose OpenSpec root holds no active change and whose archive
  holds at least one change
- **THEN** that run carries a briefing that says no change is open, names the most recent archived change with its
  closed, open and total counts, and names the tools that answer the questions about specs, changes and rows

#### Scenario: An active change with every row closed still briefs

- **WHEN** a session begins its first run in a project whose only active change holds no open rows
- **THEN** that run carries a briefing that says so, with the counts that say it, and no row is invented as next

#### Scenario: The quiet briefing is small and names where to ask

- **WHEN** the quiet briefing is read
- **THEN** it stays inside the bound the open briefing keeps, and it names the tools by the calls the session would
  make at them

#### Scenario: A project with no planning at all briefs nothing

- **WHEN** a session begins its first run in a directory with no OpenSpec root
- **THEN** no briefing of either kind is added to its first run

#### Scenario: The briefing is one run per session

- **WHEN** a second and later runs of the same session come to their boundaries
- **THEN** no further briefing of that kind is added, and the pushing still answers to the state as it is then

### Requirement: The age of a goal and its way out are said where the work is reported

The status line of a change and the reminder that meets a run SHALL name how long the active goal has stood, the
open row it stands on, and the closed share of the checklist, and SHALL offer the two controls that rest the work
and resume it. Age, row and share are read from the record beside the checklist and from the checklist itself,
never estimated.

#### Scenario: A standing goal shows its age

- **WHEN** the reader asks the status of a change whose goal was set two hours earlier and whose checklist holds open rows
- **THEN** the line names the two hours, the number of the open row, and the closed share of the checklist

#### Scenario: The way out is in the same line

- **WHEN** the status line or the reminder speaks of an active goal
- **THEN** it quotes the call that pauses the work and the call that resumes it, so an active goal is never read as a tool with no handle
