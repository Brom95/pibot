# Spec Delta

## Purpose

Keeps a session's first run informed about the work in the project it opened in, whether that work is open, closed
or archived, so the first calls go to a door and not to a shell.

## REMOVED Requirements

### Requirement: A fresh context window starts from the state of the work

**Reason**: Its scenario "A project with no open change briefs nothing" mandates the silence this change measured
as costly. A session that began in a repository whose changes were all archived spent its opening calls on
`ls openspec/`, `cat openspec/specs/message-footer-statusline/spec.md` and
`wc -l openspec/specs/*/spec.md && grep -n '^### Requirement' …`, and across that transcript the scan prints 15
shell readings of planning files against 62 calls at the openspec doors, out of 777 calls. The requirement cannot be modified to say the opposite and keep
that scenario heading, because the heading is the identity the CLI checks.

**Migration**: The requirement "A first run hears the state of the work, open or quiet" below replaces it whole. It
carries the open-work briefing and the one-briefing-per-session rule unchanged, replaces only the silence-over-
nothing-open scenario, and is implemented by the same `workBriefing` path in `tools/agent-extensions/workbench.ts`.

## ADDED Requirements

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
  closed, open and total counts, and names the doors that answer the questions about specs, changes and rows

#### Scenario: An active change with every row closed still briefs

- **WHEN** a session begins its first run in a project whose only active change holds no open rows
- **THEN** that run carries a briefing that says so, with the counts that say it, and no row is invented as next

#### Scenario: The quiet briefing is small and names where to ask

- **WHEN** the quiet briefing is read
- **THEN** it stays inside the bound the open briefing keeps, and it names the doors by the calls the session would
  make at them

#### Scenario: A project with no planning at all briefs nothing

- **WHEN** a session begins its first run in a directory with no OpenSpec root
- **THEN** no briefing of either kind is added to its first run

#### Scenario: The briefing is one run per session

- **WHEN** a second and later runs of the same session come to their boundaries
- **THEN** no further briefing of that kind is added, and the pushing still answers to the state as it is then
