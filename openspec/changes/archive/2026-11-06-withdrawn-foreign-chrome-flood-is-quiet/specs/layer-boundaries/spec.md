# layer-boundaries Specification Delta

## ADDED Requirements

### Requirement: The daemon own record of the agent stream is counted, not transcribed
The system SHALL keep the daemon own record of what the agent said bounded in time: per conversation and per named
interval, one record naming the event kinds that arrived, how many of each, and how many one-way requests for
terminal chrome were refused in that interval. The running default of the daemon SHALL NOT be one record per agent
event.

#### Scenario: A package that speaks every second does not set the pace of the log
- **WHEN** an extension asks for terminal chrome once a second while a conversation sits idle
- **THEN** the journal for that conversation carries the interval record with the count of what arrived, and not one
  line per request

### Requirement: An agent record is written once, and the line-by-line form is a switch
The system SHALL write one record of an agent record it passes onward, not one where it enters and another where it
is received, and SHALL keep the per-event record available behind a named switch so a run that has to be followed
line by line can still be followed.

#### Scenario: A run has to be followed line by line
- **WHEN** the named switch is turned on for a run
- **THEN** every agent event of that run is recorded as it arrives, with its kind, and the switch off returns the
  daemon to the counted form

#### Scenario: The same record reaches the session through two places
- **WHEN** the bus carries a record onward and the receiver writes it too
- **THEN** the journal holds one record of that fact, naming the conversation and the kind

### Requirement: A refused terminal chrome request says whose request it was
The system SHALL name, in what it records about a refused one-way request for terminal chrome, the method, the count
of refusals, and where the request came from - this project or the agent environment the reader assembled - when the
record the agent emitted carries that provenance. The system SHALL NOT turn the request into chat text, SHALL NOT
invent a value for it, and SHALL NOT leave the reader with a count he cannot attribute.

#### Scenario: A widget request from a package the reader installed
- **WHEN** an extension the reader installed asks for a widget this transport cannot carry
- **THEN** the refusal record names the method, the running count, and the package the request came from, and the
  chat receives no message about it

#### Scenario: The same request repeats
- **WHEN** the same chrome request repeats for minutes on end
- **THEN** the refusal is stated once and carried as a count inside the interval record afterwards

### Requirement: A one-way notice repeated verbatim is told once
The system SHALL carry a one-way notice to the reader once per interval when its text is identical to a notice
already carried in that interval, and SHALL keep the number of repetitions visible as a count rather than as
repeated messages. A one-way status whose text did not change SHALL keep arriving nowhere, and clearing a status SHALL
stay not news.

#### Scenario: A plugin notifies the same sentence in a loop
- **WHEN** an extension notifies the identical sentence several times within one interval
- **THEN** the reader is carried that notice once, and the interval record names how many times it came

#### Scenario: A status restated with the same words
- **WHEN** an extension sets the same status text repeatedly
- **THEN** no further notice reaches the reader and no message is sent to clear it
