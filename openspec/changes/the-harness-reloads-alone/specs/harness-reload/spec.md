# Spec Delta

## ADDED Requirements

### Requirement: One chat's harness is retired and brought back without the service

The system SHALL retire the agent process of one chat and start a new one in its place, while the bridge that
carries the chats keeps running and no other chat's process is touched. The new process SHALL be started on the
session file the retired one was carrying, so the conversation continues where it was and the tools, skills and
rules are the ones the machine holds now.

#### Scenario: The reader asks for a reload

- **WHEN** the reader asks that a chat's harness be reloaded
- **THEN** that chat's process is stopped, a fresh process is started on the same session file, and the bridge
  that answered is the same bridge that answered before

#### Scenario: The conversation is the same conversation

- **WHEN** the reloaded harness is asked its next question
- **THEN** the answer is given with the earlier turns of that chat in front of it, and no new session file is
  begun by the reload

#### Scenario: Another chat is working

- **WHEN** a harness is reloaded while a different chat has a run in flight
- **THEN** that run is not interrupted, and nothing about its answer says a reload happened

### Requirement: A reload is asked for through a named door, and no run is cut by one

The system SHALL offer the reload through two doors and no others: the reader's own control in the chat, and a
tool an agent may call to *ask* for a reload. Neither door SHALL retire a process that is answering; the
bridge performs what either door asked once the run in that chat has settled. A run SHALL NOT be able to end
the process it is running in: the process that owns a run is not the one that decides when that run dies.

#### Scenario: The reader taps the control

- **WHEN** the reader presses the reload control of a chat
- **THEN** the bridge carries that press as the reader's decision, and the reload follows it

#### Scenario: An agent asks at the end of its work

- **WHEN** an agent's answer says the tool it needs is not in the surface it was given, and it asks for a
  reload
- **THEN** the ask is recorded in the session, the answer of that run is delivered untouched, and the harness
  of that chat is brought back on the tools it now holds once the run has settled

#### Scenario: An agent asks in the middle of a run

- **WHEN** the ask arrives while the asking run is still working
- **THEN** nothing is retired, the run continues with the tools it started with, and the ask is either
  carried to the settle point or refused with its reason stated - it is never a way to end the asking turn

#### Scenario: A reload is asked for outside both doors

- **WHEN** a request to retire a harness reaches the bridge from anywhere else - a shell command an agent
  runs, a file it writes, a signal an agent sends
- **THEN** the bridge does not act on it, since the doors it named are the only ones it honours

### Requirement: A run in flight is not cut short by a reload

The system SHALL NOT retire a harness whose run has not settled. A reload asked of such a chat SHALL wait for
the run to settle before the process is retired, and SHALL say that it is waiting; the reader who cannot afford
the wait keeps the heavier door of the service restart, which stays the only way to cut a run that will not
settle.

#### Scenario: The chat is idle

- **WHEN** the reader asks for a reload and no run of that chat is in flight
- **THEN** the harness is retired at once

#### Scenario: The chat is answering

- **WHEN** the reader asks for a reload while that chat's answer is still being written
- **THEN** the answer is finished and delivered, the reload follows it, and the reader is told the reload is
  waiting rather than left to wonder whether the press did anything

#### Scenario: The run will not settle

- **WHEN** a reader wants a harness reloaded and the run in it will not end
- **THEN** the reload does not become a second emergency door: the stop and the service restart remain the
  controls that end a run, and each says what it ends

### Requirement: The reload answers with what the new harness came up with

The system SHALL tell the reader what the reloaded harness loaded: the release of the harness, how many tools
it was given, how many instructions it was offered to pick from, and the session file it resumed. The numbers
SHALL be read from what the new harness itself reported, and the reader's question of whether a change reached
this chat SHALL be answerable from that line rather than from a guess.

#### Scenario: A tool surface change was installed

- **WHEN** a harness is reloaded after the machine's tool surface changed
- **THEN** the answer carries the counts the new harness reported, and a count that did not move says the change
  did not reach it

#### Scenario: The fresh process does not come up

- **WHEN** the replacement process fails to start
- **THEN** the reader is told plainly, with the session file named, and the next message of that chat starts a
  process the ordinary way rather than finding the chat without a door

### Requirement: The idle harnesses of the bridge are reloaded in one word

The system SHALL offer the same reload over every harness the bridge is holding and no chat is using, so that a
change to what a harness loads reaches those chats without waiting for each of them to be spoken to again. A
chat with a run in flight SHALL be left as it is and named in the answer, and the reader's own console session
is the reader's to restart.

#### Scenario: A new tool is installed

- **WHEN** the reader asks for the idle harnesses to be reloaded after installing a tool
- **THEN** every held harness is retired and started again on the session file it carried, and the answer counts
  how many

#### Scenario: One of the chats is answering

- **WHEN** the sweep finds a chat with a run in flight
- **THEN** that chat's harness is not retired, the answer names the chat, and the run is delivered as it would
  have been
