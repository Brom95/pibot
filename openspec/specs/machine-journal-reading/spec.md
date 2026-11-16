# machine-journal-reading Specification

## Purpose
Give a session one bounded, measured way to ask what a systemd unit's journal says about a window and what artifact
its process actually runs, so that a diagnosis of a running service does not depend on hand-built log greps.

## Requirements

### Requirement: The journal of a unit is read through one tool that states what it measured

A session SHALL be able to ask one tool what a systemd unit's journal says about a window, and every answer SHALL
name the window it read, the number of lines that matched in it, and how many of those lines it showed. A list the
tool showed SHALL NOT be readable as that number.

#### Scenario: A count is its own answer

- **WHEN** the session asks how many lines in a window match a pattern
- **THEN** the answer is that number, measured over the whole window the tool read
- **AND** it says so when the counting stopped at a ceiling, in words that cannot be read as an exact count

#### Scenario: A list says how much of it was shown

- **WHEN** the tool shows lines for a pattern and more matched than its cap allows
- **THEN** the answer carries "showing K of N" with both numbers
- **AND** it names the window and says how to narrow the reading

#### Scenario: A long line does not arrive whole

- **WHEN** a matched line is longer than the per-line bound the tool was given
- **THEN** the line arrives cut to that bound with a marker that says it was cut
- **AND** the answer states the line's full length

### Requirement: The tool answers what artifact a unit runs and whether the process carries it

The tool SHALL report the artifact the unit's start command runs, when that artifact was last written, whether the
unit builds or replaces anything as it starts, and when the running process entered its active state; and SHALL
state the derived fact of whether the artifact now on disk is newer than the process that was started from it.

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

### Requirement: Repetition is folded and a payload match is not counted as signal

The tool SHALL be able to collapse lines that repeat the same shape into one group carrying the count of that
group and the time of its first and last line, and SHALL offer a reading anchored to the beginning of the line's
own text, reporting lines dropped by that anchor as dropped rather than leaving them out without a word.

#### Scenario: Fifty look-alike lines become one group

- **WHEN** a window holds fifty lines whose text differs only in numbers and identifiers
- **THEN** the fold reading returns one group with a count of fifty, the first and last time, and one example line

#### Scenario: The agent's own words do not become a signal

- **WHEN** a pattern matches text that lies inside a line's payload rather than at the start of its message
- **THEN** an anchored reading excludes that line and says how many lines it dropped that way

#### Scenario: Around a match, with the window named

- **WHEN** the session asks for the lines around one match
- **THEN** the answer carries the lines either side of it and names the window those lines were read from

### Requirement: A machine with no journal is answered with a refusal

When the machine offers no journal the tool can read, or the asked scope is not reachable, the tool SHALL say that
in one sentence and SHALL NOT return a partial answer that reads like a complete one. A read that reached the
journal and found no line matching in the window is not such a case: the tool SHALL answer it with the count it
measured - zero - over the window it names, and SHALL NOT use refusal wording for it.

#### Scenario: No journal on the machine

- **WHEN** no journal reader exists on this machine or the asked scope cannot be reached
- **THEN** the answer says which of the two it is
- **AND** no other section of the answer is produced

#### Scenario: A window where nothing matches

- **WHEN** the read reaches the journal and the pattern matches no line in the window
- **THEN** the answer carries the measured zero and names the window it read
- **AND** the answer says nothing about the reading being refused
