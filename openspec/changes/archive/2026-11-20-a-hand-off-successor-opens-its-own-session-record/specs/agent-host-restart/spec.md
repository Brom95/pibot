## MODIFIED Requirements

### Requirement: The carried-out order opens a session that is not the one that ended

The session the command reaches SHALL be a new session of that conversation: the conversation is bound to the fresh
session record, the process answering it is raised afresh in the conversation's project directory, and the record of
the session that ordered the act stays as that session left it. Before the command is put in front of that process,
the bridge SHALL ask the fresh process to open a session of its own, naming the record that carried the order as its
parent - the equivalent of the reader typing /new, asked on the ordering session's behalf. The bridge SHALL bind the
conversation to the session record the fresh process reports, including when this process holds no session for that
conversation at the moment it asks, and SHALL say in the conversation which of the two identities the successor works
in - the record that carried the order, or another one - naming the record it named in its own reading. Where the
harness answers no such ask or refuses it, the bridge SHALL say that in the journal and carry on handing the order
to the fresh process: the successor keeps the record it stands on, and the reading that names the two identities is
what the reader decides from, never an assumption.

#### Scenario: The act opens a new session

- **WHEN** the bridge carries out an order recorded by a run of a live conversation
- **THEN** that conversation's host is ended and a fresh process is raised for it, and the conversation is bound to
  the session that process reports, which differs from the session that ordered the act

#### Scenario: The fresh process is asked for its own record before it is given the command

- **WHEN** the bridge raises the fresh process for an order a run recorded
- **THEN** it asks that process to open a session of its own naming the ordering record as its parent, and the ask
  stands in the record of the act before the ordered command is delivered

#### Scenario: A harness that cannot open a record says so

- **WHEN** the harness of a conversation answers no ask for a session of its own, or refuses one
- **THEN** the ordered command still reaches the fresh process exactly once, the journal names the refusal or the
  absence, and the conversation is told which record the successor works in

#### Scenario: The successor identity is taken from the process that stands

- **WHEN** the host of a conversation was replaced and this process no longer holds a session for that conversation
  when it asks which record the successor works in
- **THEN** the answer comes from the agent side, the conversation is bound to the record it names, and the record the
  replaced host left behind is not kept by default

#### Scenario: A successor reading the ordering record is said as itself

- **WHEN** the fresh process reports the same session record that carried the order
- **THEN** the conversation receives a line naming that fact and the record it names, and no line claims a new
  session was opened
