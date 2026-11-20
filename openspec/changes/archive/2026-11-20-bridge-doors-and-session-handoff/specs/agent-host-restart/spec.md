# Spec Delta

## ADDED Requirements

### Requirement: A run orders a fresh session for its conversation and names the command it is given

The system SHALL offer a session the capability to order that a fresh session be opened for its own conversation when its run ends, carrying one command written by the ordering run. The command SHALL be measured before anything is recorded: an order that carries no command is refused with what is missing named, and no act is owed to that conversation.

#### Scenario: An order is accepted

- **WHEN** a run asks for the next session of its conversation with a command
- **THEN** the order is recorded for that conversation, and the answer says the command will be put in front of a session that does not exist yet, after this run ends, and not at the moment of the ask

#### Scenario: An order carries no command

- **WHEN** a run asks for the next session and names no command
- **THEN** the call is refused naming what it looked for, and the conversation is owed no act

### Requirement: The order names whose act carries it out

The answer to an accepted order SHALL name the part of the machine that performs the act - the bridge that reads the record the agent keeps about its own session - and SHALL say plainly that where no such reader stands behind a session, the order is recorded and nothing further happens. The answer SHALL NOT promise an act the answering process could perform by itself.

#### Scenario: A session not run by the bridge asks

- **WHEN** a pi session started apart from the bridge records the same order
- **THEN** the answer names that the order stands in the session record and that no act follows it there, so the run expects no new session

### Requirement: The order outlives the process that wrote it

The order SHALL be left in the record the agent keeps about its own session, and not only in the memory of the process that answered the call, so the act still happens when that process ends before the bridge reaches the order, and when the bridge is restarted in between.

#### Scenario: The ordering host ends before the act

- **WHEN** the host of the ordering conversation ends after a run that recorded the order, and no act was taken
- **THEN** the bridge reads the order out of that session record and carries it out

#### Scenario: The bridge is restarted between the order and the act

- **WHEN** the bridge process ends after the order was recorded, and a fresh bridge process wakes that conversation again
- **THEN** the fresh bridge process finds the same standing order and carries it out once

### Requirement: The carried-out order opens a session that is not the one that ended

The session the command reaches SHALL be a new session of that conversation: the conversation is bound to the fresh session record, the process answering it is raised afresh in the conversation's project directory, and the record of the session that ordered the act stays as that session left it.

#### Scenario: The act opens a new session

- **WHEN** the bridge carries out an order recorded by a run of a live conversation
- **THEN** that conversation's host is ended and a fresh process is raised for it, and the conversation is bound to the session that process reports, which differs from the session that ordered the act

### Requirement: The command reaches the new session as its first words, named as the bridge's own

The command SHALL travel to that new session as a prompt the bridge writes. The prompt SHALL begin with the tag every prompt this bridge writes names itself with, SHALL name the session that ended as the one that ordered it, and SHALL carry the command whole rather than a description of it.

#### Scenario: The new session is greeted by the command

- **WHEN** the fresh session of a conversation whose previous session ordered the act is put in front of its first prompt
- **THEN** that prompt begins with the bridge's own tag, names the ordering session, and carries the command text unchanged

### Requirement: One accepted order ends one host, and a chain of orders is bounded

The act SHALL be spent once per recorded order. An order that would be carried out while the window of a previously carried-out order of that same conversation still stands SHALL be refused, and the refusal SHALL name the window that stands, how long it has stood, and the control the reader can reach for it.

#### Scenario: The same order is read twice

- **WHEN** the bridge reads an order it has already carried out
- **THEN** no second session is opened and the conversation is told nothing new

#### Scenario: A chain of orders stands in one window

- **WHEN** a session the bridge opened asks in its turn for a further session while the window of the order that opened it still stands
- **THEN** the act is refused, the conversation is told the order was refused, and the answer names the window, its age and the control the reader holds

### Requirement: The conversation is told what became of the order

The conversation whose run recorded the order SHALL be told in the conversation - not only in the journal - that a fresh session was opened for it, or that the order was refused and for what bound. The journal SHALL carry one line naming the conversation, the session that ordered, the session opened or the bound that refused, and the order's own moment.

#### Scenario: A carried-out order is announced

- **WHEN** the fresh session of a conversation has been raised and its command handed over
- **THEN** the conversation carries one report naming the fresh session and the age of the order, and the journal carries the pair of session records the act moved between

#### Scenario: A refused order is announced

- **WHEN** an order is refused because a bound stands over that conversation
- **THEN** the conversation carries a report naming the bound, and the journal names the same bound with the age of the window
