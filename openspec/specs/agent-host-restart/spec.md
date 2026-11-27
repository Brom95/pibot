# agent-host-restart Specification

## Purpose
Lets the run that is answering a chat end the one process that is answering it, so code the project has already
installed is read without restarting every other chat with it — and bounds that act so it cannot become a loop. A run may also
order the next session of this conversation to carry on the work it did not finish, which ends this host and raises a fresh
process for the same chat; the same bounds keep a chain of such orders from running.

## Requirements

### Requirement: A run ends the host that answers it and no other process

The system SHALL offer a capability that a session can call to end the agent host process serving that session,
and its reach SHALL be that one process: no rebuild, no transient unit, and no signal, command or request that
reaches the service, the bridge, or another session's host. The ask is the reader's word taken at its word, so
the bound the machine holds is the window in the third scenario, and the act is bounded by what it can touch.

#### Scenario: The reach is the calling process and no further

- **WHEN** an ask is accepted
- **THEN** the only process that ends is the agent host that asked, and the service, the bridge and every other
  session's host keep running with their runs in flight
- **AND** no build, install or unit-starting command is run by this capability at any point

#### Scenario: The answer reaches the chat before the host ends

- **WHEN** a run asks in the middle of a turn
- **THEN** the host is asked to close only once the run has settled, so the reader receives the answer the run was
  writing when it asked
- **AND** the session is not left marked running, and the reader's next message reaches a fresh host that reads
  the code the deployment now holds

#### Scenario: One accepted ask per project directory per window

- **WHEN** an ask arrives for a project directory whose accepted ask is younger than the window (ten minutes
  unless the deployment sets another)
- **THEN** the ask is refused, no process ends, and the refusal names the age it measured and the moment the
  window clears
- **AND** the marker of an accepted ask is kept outside the process that asked, because the process that restarted
  is the one that must not restart again

#### Scenario: Where no host is asked to close, the ask says so

- **WHEN** the capability is reached where the harness offers no shutdown request — a terminal session, a test
  harness —
- **THEN** the ask is refused with that reason, no marker of an accepted ask is written, and no process ends

#### Scenario: The reader hears it from the run, the journal hears it from the tool

- **WHEN** an ask is accepted
- **THEN** the tool's answer tells the run to say in the chat, before its turn ends, that its host is ending and
  why, in the reader's language
- **AND** one journal line records the accepted ask with the window it wrote, and one line records each refusal
  with the age that caused it

#### Scenario: The fresh host reads a whole record and is not told a turn was cut

- **WHEN** the reader's next message raises a fresh host after an accepted ask
- **THEN** that host opens the same session record with the ask and the answer in it
- **AND** the bridge carries it no notice that a restart cut its turn, because nothing was cut: the turn ended and
  delivered its answer before the host closed

### Requirement: The host that ends itself leaves no draft open behind it

Where a run has settled and delivered its answer and the host serving that chat then ends, the chat SHALL hold no
open draft at the moment that ending is recorded, and no block of that run SHALL reach the chat after it. A draft
the ending leaves with no run behind it SHALL be closed at that ending, by the same delivery a closed draft already
uses, and SHALL NOT be kept alive by the replay timer. A draft's ending is read from the agent side's statement
about its run, not from its process exit.

#### Scenario: The ending is recorded with nothing open

- **WHEN** the host that was answering a chat ends after that run settled, and the bridge records the ending of
  that process
- **THEN** the line recording the ending names no open draft for that chat
- **AND** the chat is not sent a line about a process that exited unexpectedly, because the run had ended first

#### Scenario: A successor draft with no run behind it does not ride the timer

- **GIVEN** the closing of the run's draft opened a successor draft for a block the run will never carry, and the
  host that would have carried it is gone
- **WHEN** that ending is recorded
- **THEN** the successor draft is closed at that ending, its content delivered or left out by the rule this
  project already holds for a closed draft
- **AND** the periodic replay finds no live draft to refresh for that chat

#### Scenario: Nothing unsettled is left behind the ending

- **WHEN** a restart was held behind that run, or the reader's next message reaches the chat
- **THEN** the ledger counts no unsettled record for the run whose host ended
- **AND** the fresh host answers without the bridge waiting on the record of a process that is gone

#### Scenario: The ending the host left behind was stated by the run itself

- **GIVEN** the run of that chat stated its own ending - that it wrote its answer, and which kind of ending it
  reached - and the host then ended at the boundary its accepted self-restart ask chose
- **WHEN** the bridge records that exit and finds a draft mark on the session
- **THEN** the draft is closed on the strength of that statement, and no ending without words is published over the
  answer the run delivered
- **AND** the line recording the exit names the stated kind and says the ending was left alone because of it

### Requirement: The end of the host is said in the conversation, not only in the journal

The system SHALL say in the conversation whose host ended by its own accepted ask that the host ended and that
the next message will be read by a fresh process, and SHALL say at the wake-up of that conversation's session that
the reload has been read. Neither fact may live only in the daemon journal.

#### Scenario: The conversation is not left in silence after its host ends

- **WHEN** the host of a conversation ends at a settle boundary following an accepted self-restart ask
- **THEN** that conversation receives one line naming the end of the host and the fresh process the next message
  will find
- **AND** the line is said by the same handling that ends the conversation's open draft, not minutes later

#### Scenario: The silence of 2026-11-14 20:42:05 is not repeated

- **WHEN** the host ended at 20:42:05 and the reader's next message reached the bridge at 20:44:50
- **THEN** under this requirement the conversation holds the one line inside the quiet window the bridge already
  keeps for a draft, where the measured act left nothing at all for 2 min 45 s

### Requirement: A self-restarted host wakes its own conversation with a prompt

The system SHALL, when the host of a conversation ends by its own accepted self-restart ask, start a run of that
conversation in the next process from a wake-up prompt built from the ask that marker carries, and SHALL say in
that conversation one line naming the wake-up, the age of the window and the ask that caused it. The obligation is
owed once per accepted ask, and only to the conversation whose host ended that way. The obligation is spent at the
ending of a run that reached the conversation with something delivered, and not at the moment the drive picks the
debt up: a woken process that exits with an empty ending has delivered no wake-up, whatever it began.

#### Scenario: The fresh process continues without waiting for a reader message

- **WHEN** the session of a conversation starts in the fresh process after that conversation's host ended by an
  accepted self-restart ask
- **THEN** the bridge hands the session a wake-up prompt built from the ask stored in the marker, and the run begins
- **AND** the conversation receives one line naming the wake-up, the age of the window and who asked for the restart

#### Scenario: The wake-up is owed once, not at every session start

- **WHEN** the session of that conversation starts again later for an ordinary reader message
- **THEN** no wake-up prompt is sent and no wake-up line is said, the owed fact having been consumed by the first one

#### Scenario: A woken process that ends with nothing delivered does not spend the debt

- **WHEN** the process started from the wake-up prompt exits while its run is still running, and the ending that
  reaches the chat for that run carries no text
- **THEN** the debt is owed again rather than spent, and the marker keeps the ask
- **AND** the next start of that conversation offers the same wake-up, inside the window the accepted ask wrote

#### Scenario: The retry stays inside the window one accepted ask wrote

- **WHEN** a woken process ends without delivering, twice for one accepted ask
- **THEN** the ask is not re-offered a third time while the window of that accepted ask still stands, and the
  conversation is told that this ask's wake-up was given up on

#### Scenario: A bridge restart the reader asked for is not woken by this requirement

- **WHEN** the reader asks `/restart` or `/reboot` and the bridge's own process is replaced
- **THEN** no wake-up prompt is sent by this requirement, and the resume path the bridge already has for a cut run
  stays the only continuation it offers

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

### Requirement: A raise that gives up names the read it asked and what it answered

The system SHALL, when a raise gives up after two unusable state reads, carry for each attempt the read it asked, what that read answered or errored with, how long it took, the wait that read was given and what the channel to that process carried while the read waited; and it SHALL name the process the raise started - the command, its arguments and the directory it was started in. A verdict naming no read and no timing SHALL NOT stand as the whole answer.

#### Scenario: The failed raise is read as two attempts
- **WHEN** a raise gives up after two unusable state reads
- **THEN** its failure names the state read it asked, quotes what each attempt answered or errored with,
  states how long each took, and names the wait each read was given before it was called a failure

#### Scenario: A slow read and a dead process are told apart
- **WHEN** one attempt answers after a long wait and another fails at once because the process is gone
- **THEN** the two readings appear apart in the failure, with their own timings, and the reader of the
  failure can say which shape happened

#### Scenario: The process that was asked is named
- **WHEN** a raise gives up and reports its attempts
- **THEN** the failure names the command it started the harness as, with the arguments and the working
  directory it was given

#### Scenario: Silence and a wrong reply are told apart
- **WHEN** one attempt timed out with the process alive and the channel silent, and another timed out with
  the process alive while the channel produced lines that were not the reply asked for
- **THEN** the failure says, for each attempt, that the process was alive and whether the channel answered
  with nothing or with something else, counting only what the channel carried while that read waited

### Requirement: A wake-up whose raise could not open its session reaches its conversation

The system SHALL, when the wake-up owed to a conversation for an accepted self-restart ask cannot open that conversation's session, say that fact in the conversation and in the journal: the reason the raise gave, and the control the reader can use to bring the service back, named in the conversation as well as in the journal. A wake-up failure known only in the journal is not a failure the reader can act on.

#### Scenario: The blocked wake-up is reported with its reason and its control

- **WHEN** the drive of a owed self-restart wake-up ends because the raise gave up
- **THEN** the conversation receives a line naming the failure, carrying the reason the harness gave, and naming the control the reader can pull
- **AND** the journal line for the same act names the unit that runs the bridge and that control

#### Scenario: The debt stands and says so

- **WHEN** the wake-up could not open the session
- **THEN** the obligation stays owed inside the window the accepted ask wrote, and the conversation has already been told it stands owed rather than learning it by receiving nothing

### Requirement: An owed wake-up says what it waits for and which tool the reader can reach

While a self-restart obligation is owed and no run of that conversation has been woken from it to a delivered
ending, the system SHALL say in that conversation and in the journal what is owed and how long it has stood, and
SHALL name in the journal the unit that runs the bridge and the control the reader can use for it. A reader who
decides the wait has run long enough SHALL be able to learn both from the journal of the moment, without searching
the machine for the name of the thing to stop.

#### Scenario: The wait is named with its age and its tool

- **WHEN** a self-restart obligation has stood owed past the settling of the run that armed it
- **THEN** the conversation carries one line naming the owed wake-up and the age of the wait
- **AND** the journal carries the same fact with the unit name and the control named in words

#### Scenario: A reader who moves the service by hand is met by the wake-up, not by silence

- **WHEN** the reader stops or restarts that unit while the obligation is still owed
- **THEN** the process that starts next begins the owed run from the ask, and the conversation is told that this
  wake-up answers the ask it was already waiting on

### Requirement: A raise bounds each readiness read by the process it is asking

The system SHALL bound the readiness read of a process a raise has just started by the wait a healthy raise was measured to need, shorter than the bound that waits out a process which may be wedged; SHALL NOT ask a state read of a process it already knows has ended; and SHALL give up after those two reads rather than asking a third.

#### Scenario: A fresh process is not given the wedged process's bound
- **WHEN** a raise replaces a process that answered nothing and asks the process it has just started the
  same state read
- **THEN** that read is bounded by the shorter wait a healthy raise was measured to need, and the raise
  gives up after the two reads rather than asking a third

#### Scenario: A process known gone is not waited on
- **WHEN** a readiness probe reaches a process the bridge already knows has ended
- **THEN** the attempt is reported at once with its shape named, and no part of the read's bound is spent
  waiting for a reply that cannot arrive
