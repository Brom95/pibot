# diagnostic-journal

## ADDED Requirements

### Requirement: An agent-side journal line is written where a reader of the stream exists

A unit that runs inside the harness process SHALL write its journal line to that process's error stream when the session runs in a mode whose streams the daemon reads and logs, and SHALL NOT write such a line when the session runs in the terminal the reader is working in. Where nothing states which mode the session runs in, the line SHALL be written.

#### Scenario: The session is the one the bridge launched

- **WHEN** the bridge runs the harness in its rpc mode and the unit has a line to journal about the run
- **THEN** the line reaches the daemon's log naming the process it came from, word for word as it reads today

#### Scenario: The session is the terminal the reader works in

- **WHEN** the harness runs in the reader's own terminal and the unit has a line to journal about the run
- **THEN** nothing is written to the terminal's streams, and the area the terminal is drawing is left whole

#### Scenario: Nothing states which mode the session runs in

- **WHEN** neither the harness nor the run's boundary hands the unit a mode for the session
- **THEN** the line is written as it is today, and no journal a machine reads loses it

### Requirement: A fact a journal line states reaches its reader by the path that already carries it

Where a unit writes no journal line, the fact that line stated SHALL stand in the record entry the unit appends to the session's own record, and in the answer of the tool call the fact came from. A unit SHALL NOT open a second channel - a published status, a notification, a message of its own - to repeat a fact those two already carry.

#### Scenario: A run ends in the reader's terminal

- **WHEN** a run of the unit ends in a session whose error stream no reader logs
- **THEN** the ending is readable as the entry the session keeps, and no second copy of it is drawn for the reader

#### Scenario: An ask is refused in the reader's terminal

- **WHEN** the unit's own tool refuses an ask in such a session
- **THEN** the refusal reaches the reader as the answer of that call, and the line the daemon would have logged is not written
