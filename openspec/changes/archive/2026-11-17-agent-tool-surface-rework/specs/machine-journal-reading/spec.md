# Delta: machine-journal-reading

## MODIFIED Requirements

### Requirement: Repetition is folded and a payload match is not counted as signal

The tool SHALL be able to collapse lines that repeat the same shape into one group carrying the count of that group
and the time of its first and last line. The tool SHALL read a pattern against the beginning of the line's own text
by default, reporting lines dropped by that anchor as dropped rather than leaving them out without a word, and SHALL
offer an unanchored reading only when the caller asks for it by name. A search over a window SHALL answer for the
lines around a match as an argument of that same search rather than as a separate action, and one such call SHALL
carry the number that matched, the number dropped as payload and the number shown, so that asking how many lines
carry a phrase and how many of them are payload does not take a second call.

#### Scenario: Fifty look-alike lines become one group

- **WHEN** a window holds fifty lines whose text differs only in numbers and identifiers
- **THEN** the fold reading returns one group with a count of fifty, the first and last time, and one example line

#### Scenario: The agent's own words do not become a signal

- **WHEN** a pattern matches text that lies inside a line's payload rather than at the start of its message
- **THEN** an anchored reading excludes that line and says how many lines it dropped that way

#### Scenario: Around a match, with the window named

- **WHEN** the session asks for the lines around one match
- **THEN** the answer carries the lines either side of it and names the window those lines were read from

#### Scenario: One question about a window is answered by one call

- **WHEN** a session asks how many lines of a window carry a phrase, and whether any of them are the caller's own
  quoted words
- **THEN** one call answers both numbers and names the window read, and a second call over the same window and
  pattern is not needed

#### Scenario: The raw reading is still reachable, by name

- **WHEN** a caller asks for the reading that counts payload matches as matches
- **THEN** the tool answers it and says that it was asked for by name, so the number cannot be read as the anchored
  one

### Requirement: The tool answers what artifact a unit runs and whether the process carries it

The tool SHALL report the artifact the unit's start command runs, when that artifact was last written, whether the
unit builds or replaces anything as it starts, and when the running process entered its active state; and SHALL
state the derived fact of whether the artifact now on disk is newer than the process that was started from it. For an
artifact carrying a stamped revision, the answer SHALL report that revision and whether its build tree was modified.
The answer SHALL also report the agent-side counterpart of the same question - the installed copy of the agent
surface this repository installs, and the start stamp of the process answering the session - so that a deploy
question about the agent's own surface is answered without a second reading. The answer SHALL name the program it
ran to read the unit and the scope flag it passed, so that any number in the answer can be traced to a machine
command.

#### Scenario: A restart that rebuilds nothing says so

- **WHEN** the session asks the state of a unit whose start has no build step
- **THEN** the answer says the restart rebuilds nothing
- **AND** it carries the artifact path with its build time beside the process' own start time

#### Scenario: The fix on disk is not the fix in the process

- **WHEN** the artifact on disk was written after the running process entered its active state
- **THEN** the answer says plainly that the running process does not carry what is on disk

#### Scenario: A unit that is not loaded is answered as not loaded

- **WHEN** the named unit does not exist in the scope asked about
- **THEN** the tool says that, names the scope it read, and offers the units that do match the name

#### Scenario: The answer says which program it ran

- **WHEN** the state of a unit is read
- **THEN** the answer carries the program and the scope flag it passed, in the form it was run
- **AND** no answer is offered that was reached through another program

#### Scenario: The revision stamped into the artifact is reported

- **WHEN** the artifact was built from a source tree and carries a stamped revision
- **THEN** the answer names that revision and whether the tree was modified when it was built, and a modified tree
  is reported as stamped rather than smoothed into a clean build

#### Scenario: The agent-side half of the deploy question is in the same answer

- **WHEN** a session asks, after installing a change to its own tool surface, whether the code it built is the code
  that runs
- **THEN** one answer names the installed copy it is loaded from and the start stamp of the answering process, and
  says which program read each half
