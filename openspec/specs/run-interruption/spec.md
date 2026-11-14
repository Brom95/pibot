# run-interruption Specification

## Purpose

Defines what a stop command means for a run in flight: how fast it takes effect, what it promises, and what it reports.

## Requirements

### Requirement: A stop command reaches a busy chat

The system SHALL recognise a stop request before the handling that belongs to the run in progress, so that a chat which is streaming can interrupt that run instead of queueing the stop behind it.

#### Scenario: Stop arrives while a run streams

- **WHEN** a user sends a stop request while the chat is receiving a run answer
- **THEN** the request reaches the interruption path in the same handling pass, and the run in progress is the thing being stopped

### Requirement: Emergency controls cut without spending the window

The system SHALL offer a reboot control that ends the run in flight and requests the process be replaced without a
grace phase and without waiting for that run's delivery, and SHALL say in one line what was cut and that the
process is being replaced.

#### Scenario: Reboot issued while a run streams

- **WHEN** a user sends a reboot request while the chat is receiving a run answer
- **THEN** the run is given up on in that handling pass rather than at the end of a wait window, its record is
  closed as cut, and the process replacement is requested
- **AND** the chat receives the one line naming what was cut before the process goes

#### Scenario: Reboot asked of a process that cannot be replaced

- **WHEN** a reboot request arrives in a process the composition root did not declare restartable
- **THEN** the request is refused with the reason the restart door itself gives, and no run is ended on the way to
  a restart that will not happen

#### Scenario: A held restart and an emergency reboot are different requests

- **WHEN** one chat asks for a held restart while another asks for an emergency reboot, both with runs in flight
- **THEN** the held restart's own conversation keeps its answer's grace and is not cut by the other chat's
  emergency, while the emergency reboot cuts its own run at once
- **AND** the replacement the emergency ask asked supersedes the request still held, so the two requests together
  ask the process replacement once

### Requirement: A stop reports what it did

The system SHALL answer a stop request with one line stating what was stopped and what is still in flight, and SHALL NOT state that a run ended when the agent program has only been asked to stop.

#### Scenario: The agent is mid-step

- **WHEN** a stop request is accepted while the agent program is mid-step
- **THEN** the chat says the stop was requested and names what is still in flight, rather than claiming the run is finished

#### Scenario: Nothing is running

- **WHEN** a stop request arrives for a chat with no run in progress
- **THEN** the chat is told that plainly, and no run is claimed to have been stopped

### Requirement: A run the agent program will not end is ended by the daemon

The system SHALL end a run a reader asked to stop within the bound the daemon names: either the agent program ended it, or
the daemon ended it - closing the run's record as cut, delivering that run's own outcome line, and leaving no
process of that session behind for the init system to kill.

#### Scenario: The agent program never acknowledges the cut

- **WHEN** a cut was asked of a run and no end of that run arrived before the bound
- **THEN** the daemon closes that run as cut, says so in the run's outcome line, and ends the agent process it
  owns for that chat

#### Scenario: Another chat keeps its run

- **WHEN** the valve fires for one chat whose agent program ignored the cut
- **THEN** no other chat's session, run or process is touched, and no other chat is told anything

#### Scenario: The reserve stays a reserve

- **WHEN** the daemon leaves by the valve rather than by its own clean exit
- **THEN** the init system's stop deadline is not what ended the run, and nothing in the journal shows the
  daemon's own children being killed by the init system in that stop

### Requirement: Standing still is not how a stop or a reboot spends its time

The system SHALL give up on a run that ignored a cut at the bound of the cut rather than at the end of the
shutdown window, SHALL keep the grace a run still answering is owed, and SHALL leave the process within the
bound a reader named for that control. A drain's window SHALL begin in the moment the drain is asked for,
whichever park the loop that feeds the working sides happens to stand in.

#### Scenario: A run that ignored the cut does not hold the window

- **WHEN** a drain asked a run to end and the bound of that cut passed with the run still in flight
- **THEN** the drain gives up on that run, the process leaves, and the reader's line names the cut at once

#### Scenario: A run still answering keeps its grace

- **WHEN** a drain begins while a run is delivering an answer that is arriving
- **THEN** the answer is delivered whole, and the run's record is closed before the process leaves

#### Scenario: A reboot is not a wait

- **WHEN** a reader asks for a reboot while a run is in flight
- **THEN** the process is gone within the bound that control names, with no grace phase spent, and the chat is
  told what was cut

#### Scenario: A drain does not inherit the bound of a fetch it never asked for

- **WHEN** a drain is asked for while the bridge is parked in a long poll
- **THEN** that poll is let go, the window starts counting in the same moment, and the updates the fetch was
  holding stay unacknowledged for the process that starts next

#### Scenario: A drain does not wait on a working side that stands inside the run it is draining

- **WHEN** a drain is asked for while the bridge is handing a fetched update to a working side whose worker
  is standing inside the very run that drain was asked to stand behind
- **THEN** that hand-off is let go, the window starts counting in the same moment, and the update that could
  not be handed over stays unacknowledged for the process that starts next

#### Scenario: A shutdown that ends the same hand-off is not called a drain

- **WHEN** the process is told to stop while an update is waiting for room in the working queue
- **THEN** the loop ends without reporting a problem, and the journal does not describe that shutdown as a
  drain nobody asked for

### Requirement: The end a run reported is where a held restart is handed over

The system SHALL issue a restart that is held behind a run at the moment that run reports its end,
whichever of the two endings it reported — its answer, or its failure — and SHALL keep holding the request
while no ending was reported for the run it was asked during.

#### Scenario: A run the stop ended in failure hands the restart over

- **WHEN** a reader's stop cut a run, that run reported its end as a failure, and a restart was held
  behind that run
- **THEN** the restart door is asked once, at that ending, and the chat is not left waiting on a request
  whose run is already over

#### Scenario: A cut nobody acknowledged hands nothing over

- **WHEN** the bridge cut a run and the agent never acknowledged the cut
- **THEN** the held request stays held, no door is asked, and the drain of the shutdown window is what
  decides what becomes of the run

### Requirement: An ask the bridge gave up on is ended by the bridge

When the bridge waits out its grace for the answer a closing ask may still produce, closes the run without it,
and tells the reader that no answer came, the bridge SHALL also end the turn that ask opened, through the same
cut the reader's stop control drives, and SHALL record in the journal what that cut reported. The line the
reader reads about his run SHALL stay the line written for that ending.

#### Scenario: The reader's next message opens its own run

- **WHEN** a closing ask brings no continuation within the grace, the run closes with its outcome line, and the
  reader then sends a message
- **THEN** the turn the ask opened is ended, and the reader's message opens a run of its own instead of waiting
  behind the abandoned turn

#### Scenario: A compaction is never the bridge's to throw away

- **WHEN** the session's compaction clock is running when that grace expires
- **THEN** nothing is sent to that session, the journal says the turn was left standing with the valve closed,
  and the state the valve reports is read before the run's close - the close clears the compaction clock, and a
  give-up that asked afterwards would report a clock it erased itself

#### Scenario: A cut the agent does not confirm is still not a claim

- **WHEN** the agent does not confirm the end of the abandoned turn within the bound the bridge states
- **THEN** the journal carries that verdict and the reader is told nothing new about it

### Requirement: The bound of that cut travels in a field

The wait the bridge allows itself for the end of an abandoned ask SHALL arrive to the code as a value it is
given, so a test states the number and never sits through the production wait.

#### Scenario: A test holds the number

- **WHEN** a test drives the grace expiry of a closing ask
- **THEN** the cut it asserts on is bounded by the value the test supplied, and no test waits on a real clock

### Requirement: A name with the nested shape is answered with the form

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name it read out of
that text has the shape of a nested tool (`tools_<name>`), the ask SHALL also state the form that reaches that tool
and that no top-level call of that name exists. A name without that shape keeps the sentence as it is worded today,
the empty-name case keeps the form-only sentence, and the reader's line does not change.

#### Scenario: The agent writes a nested tool at the top level

- **WHEN** a run ends having written a call named `tools_write` and the bridge reads that name out of the text
- **THEN** the ask names the tool, says that this session declares no top-level call of that name, and states the
  script form that does reach it

#### Scenario: A name the bridge has no story about

- **WHEN** the name read out of the text is not of that shape
- **THEN** the ask is today's sentence, unchanged, and no form is claimed

### Requirement: An argument in the wrong place is refused, not ignored

An OpenSpec query argument that belongs under `args` and arrives at the top level of the call SHALL be refused with
the place named, and the tool SHALL NOT run the CLI on such a call. A silently ignored argument is the case this
row answers: measured 2026-11-09, `item` given at the top level produced a whole-tree validation reported as the
answer to a one-change question.

#### Scenario: The shape is guessed wrong

- **WHEN** a validate call carries `item` at the top level and an empty `args`
- **THEN** the call refuses, names where the argument belongs, and no CLI run happens

#### Scenario: The shape is right

- **WHEN** the same question is asked with `args.item` naming one change
- **THEN** the answer covers that one change and the CLI run named in the answer is the one-change form

### Requirement: An emergency ask escalates the restart it finds held

Where a restart is already held behind a conversation's run, an emergency reboot naming that same conversation
SHALL escalate that held request rather than be collapsed into it: the run is cut, its record is closed as cut,
and the process replacement is asked in the same handling pass. Exactly one replacement is asked for the held
request and the emergency ask together, and the chat is told which of the two paths acted.

#### Scenario: The same chat asks for a held restart, then for the emergency one

- **WHEN** a conversation asks for a held restart while its run is in flight, and then asks for the emergency
  reboot before that run reported any ending
- **THEN** the emergency ask cuts that run and gives up on its record in that pass, and the process replacement is
  asked
- **AND** the chat is answered with the line naming the run it cut and the process being replaced, not with a
  refusal that a restart is already planned

#### Scenario: The held request does not fire a second time

- **WHEN** the record the held request was waiting behind is closed as cut by that escalation, and the run later
  reports an ending anyway
- **THEN** the restart door is asked once in total for the two requests, and the journal says in words that the
  held request was escalated rather than left to fire again

#### Scenario: Another chat's held restart is not this emergency's business

- **WHEN** an emergency reboot names a conversation whose run is in flight while a restart is held behind a
  different conversation's run
- **THEN** the emergency ask cuts only the conversation it names, and the other conversation's run keeps the
  ordinary grace this capability already gives it
- **AND** the request held behind that other run is superseded by the replacement the emergency ask asked, so no
  ending of that run asks a second replacement

#### Scenario: An emergency ask with nothing held still cuts in one pass

- **WHEN** an emergency reboot arrives with no restart held at all
- **THEN** the behaviour is what this capability already requires: the run is given up on in that pass, its record
  is closed as cut, and the replacement is requested
