## MODIFIED Requirements

### Requirement: The carried-out order opens a session that is not the one that ended

The session the command reaches SHALL be a new session of that conversation: the conversation is bound to the fresh session record, the process answering it is raised afresh in the conversation's project directory, and the record of the session that ordered the act stays as that session left it. The bridge SHALL bind the conversation to the session record the fresh process reports, including when this process holds no session for that conversation at the moment it asks, and SHALL say in the conversation which of the two identities the successor works in - the record that carried the order, or another one - naming the record it named in its own reading.

#### Scenario: The act opens a new session

- **WHEN** the bridge carries out an order recorded by a run of a live conversation
- **THEN** that conversation's host is ended and a fresh process is raised for it, and the conversation is bound to the session that process reports, which differs from the session that ordered the act

#### Scenario: The successor identity is taken from the process that stands

- **WHEN** the host of a conversation was replaced and this process no longer holds a session for that conversation when it asks which record the successor works in
- **THEN** the answer comes from the agent side, the conversation is bound to the record it names, and the record the replaced host left behind is not kept by default

#### Scenario: A successor reading the ordering record is said as itself

- **WHEN** the fresh process reports the same session record that carried the order
- **THEN** the conversation receives a line naming that fact and the record it names, and no line claims a new session was opened

## ADDED Requirements

### Requirement: A raise that gives up names the read it asked and what it answered

The system SHALL, when raising a live agent ends because the raised process answered no usable state read twice, carry for each attempt the read it asked, what that read returned or errored with, and how long it took - in the failure it reports, in the journal line it writes and in any report built from that failure. A verdict with no read named and no timing is not evidence about the harness and SHALL NOT stand as the whole answer.

#### Scenario: The failed raise is read as two attempts

- **WHEN** a raise gives up after two unusable state reads
- **THEN** its failure names the state read it asked, quotes what each attempt answered or errored with, and states how long each took

#### Scenario: A slow read and a dead process are told apart

- **WHEN** one attempt answers after a long wait and another fails at once because the process is gone
- **THEN** the two readings appear apart in the failure, with their own timings, and the reader of the failure can say which shape happened

### Requirement: A wake-up whose raise could not open its session reaches its conversation

The system SHALL, when the wake-up owed to a conversation for an accepted self-restart ask cannot open that conversation's session, say that fact in the conversation and in the journal: the reason the raise gave, and the control the reader can use to bring the service back, named in the conversation as well as in the journal. A wake-up failure known only in the journal is not a failure the reader can act on.

#### Scenario: The blocked wake-up is reported with its reason and its control

- **WHEN** the drive of a owed self-restart wake-up ends because the raise gave up
- **THEN** the conversation receives a line naming the failure, carrying the reason the harness gave, and naming the control the reader can pull
- **AND** the journal line for the same act names the unit that runs the bridge and that control

#### Scenario: The debt stands and says so

- **WHEN** the wake-up could not open the session
- **THEN** the obligation stays owed inside the window the accepted ask wrote, and the conversation has already been told it stands owed rather than learning it by receiving nothing