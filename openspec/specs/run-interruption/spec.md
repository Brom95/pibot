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
- **THEN** the request is refused with the reason the restart tool itself gives, and no run is ended on the way to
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
whichever park the loop that feeds the working sides happens to stand in. Having reported that it is leaving, the
process SHALL be gone within the bound that leaving names: a stop that lives on until its supervisor's kill timer
spends itself has not left, whatever it said in the journal first.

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

#### Scenario: Giving up on a run is followed by leaving, not by waiting to be killed

- **WHEN** a drain has given up on a run and the process has said it is leaving without waiting for the drain
- **THEN** the process is gone before the stop timeout of its supervisor can fire, and the journal of that unit
  carries no kill-from-timeout line for that stop
- **AND** the give-up line names the bound the leaving runs inside, so the two can be compared in the journal

#### Scenario: The bound the process gives itself is the smallest bound in sight

- **WHEN** the drain window the process was given, the bound it names for its own leaving, and the stop timeout
  of the unit that supervises it are read together
- **THEN** the bound for its own leaving is the smallest of the three, and the reading prints all three so a
  reader can see which one would fire first

### Requirement: The end a run reported is where a held restart is handed over

The system SHALL issue a restart that is held behind a run at the moment that run reports its end,
whichever of the two endings it reported — its answer, or its failure — and SHALL keep holding the request
while no ending was reported for the run it was asked during.

#### Scenario: A run the stop ended in failure hands the restart over

- **WHEN** a reader's stop cut a run, that run reported its end as a failure, and a restart was held
  behind that run
- **THEN** the restart tool is asked once, at that ending, and the chat is not left waiting on a request
  whose run is already over

#### Scenario: A cut nobody acknowledged hands nothing over

- **WHEN** the bridge cut a run and the agent never acknowledged the cut
- **THEN** the held request stays held, no tool is asked, and the drain of the shutdown window is what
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

When the bridge tells the agent about a tool call it wrote as text and did not execute, and the name carries the nested shape - `tools` then underscores and an inner name - the ask SHALL state that this session declares no top-level call of that name, and SHALL offer a script form only when the run's script declares that form. Where it offers no form, the ask names no tool, reading or finding call of another program. A name outside the shape keeps today's sentence, and the reader's line does not change.

#### Scenario: The agent writes a nested tool at the top level

- **WHEN** a run ends having written a call named `tools_write` and the bridge reads that name out of the text
- **THEN** the ask names the tool, says that this session declares no top-level call of that name, and states the
  script form that does reach it

#### Scenario: The name carries a doubled underscore

- **WHEN** a run ends having written a call named `tools__read` and the bridge reads that name out of the text
- **THEN** the ask states the form `tools.read({ ... })` as the way that reaches that tool
- **AND** no form with an underscore left in front of the inner name appears anywhere in the ask, so the agent is
  not sent back to write `tools._read` again

#### Scenario: The inner name is not one the script declares

- **WHEN** the name read out of the text carries the nested shape but its inner name is not one the run's script
  declares, `tools_doctor` for one
- **THEN** the ask says that no top-level call of that name exists and offers no call form it cannot vouch for
- **AND** the ask names no tool, reading or finding call of another program, because this bridge ships neither and
  keeps no claim about what they answer

#### Scenario: A name the bridge has no story about

- **WHEN** the name read out of the text is not of that shape
- **THEN** the ask is today's sentence, unchanged, and no form is claimed

#### Scenario: The name is empty

- **WHEN** the bridge reads no name out of the text at all
- **THEN** the ask is the form-only sentence it gives today, unchanged

#### Scenario: The run corrected its own written call

- **WHEN** the ending carried the in-run correction of a codemode-only run
- **THEN** neither the ask nor the reader's line arrives, as before this change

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
- **THEN** the restart tool is asked once in total for the two requests, and the journal says in words that the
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

### Requirement: A run whose agent process ended is ended at that exit

When the agent process of a non-detached run exits while that run is still running and no cut was asked of it, the
system SHALL close that run's record in the same pass that records the exit and SHALL deliver that run's own outcome
line naming it. Where the agent side stated how the run ended, an ending published at the exit carries that
statement; where none covers the run, the closing names the missing statement. A record of a gone process SHALL NOT
stand as what a chat waits behind.

#### Scenario: The exit while running closes the record it belongs to

- **GIVEN** no statement from the agent side covers that run, because its process died before writing one
- **WHEN** the process of a running, non-detached session exits and the bridge records that exit
- **THEN** that run's record is closed in the same pass, its outcome line says the process ended, and the ledger
  counts no unsettled run for that chat
- **AND** a drain asked for later finds nothing of that run to wait behind
- **AND** the ending that closing publishes names that the agent side left no statement behind

#### Scenario: The reader's next message reaches a host

- **WHEN** the reader writes to that chat after the exit and before any stop was asked
- **THEN** a fresh host reads his message and answers it, and the wait measured from his message to that answer is
  bounded by the quiet window a draft already keeps and not by the reader finding a control to pull

#### Scenario: An emergency control is not blocked behind a dead record

- **WHEN** the reader asks the emergency reboot while that record stands
- **THEN** the handling pass ends with the record given up on and the process replacement asked, or with a line to
  the chat naming why neither happened, and the journal carries that pass either way

#### Scenario: The idle exit keeps the handling it already has

- **WHEN** a session's process exits while the session is idle, with a draft mark on it and no run in flight
- **THEN** the draft mark comes off, the session is let go, and the chat is not sent a line about a process that
  exited unexpectedly
- **AND** that draft receives one ending and one only: the statement the agent side made, or the exit's own closing
  where no statement covers it

#### Scenario: A run whose ending was already delivered is not ended again at the exit

- **GIVEN** the agent side stated how the run of an open draft ended, and that ending reached the chat with the
  words the run wrote
- **WHEN** the process exits and the bridge records that exit
- **THEN** no ending composed at the exit reaches the chat for that draft, and the words the run wrote are what the
  chat keeps
- **AND** the line recording the exit says the ending was left alone, and names the kind the statement carried

#### Scenario: A statement that never reached the chat is what the exit publishes

- **GIVEN** the agent side stated how the run ended, and no ending for that draft was published before the process
  went
- **WHEN** the bridge records that exit
- **THEN** the one ending that draft receives carries the kind the agent side stated, and not a kind this side
  measured from what it could see
- **AND** the line recording the exit says the ending was published from the statement

#### Scenario: The statement is still read after the process that wrote it is gone

- **GIVEN** the process that wrote the statement is already gone when the bridge asks what that session's last run
  reached
- **WHEN** the bridge reads the record the agent keeps about its own session
- **THEN** the answer it acts on is the statement carried in that record, and the chat is not sent an ending
  composed over the words its run had already written

### Requirement: The emergency reboot answers in every circumstance a drain is standing in

The system SHALL treat the reader's emergency reboot as a request no drain state may refuse and no run's ending
may wait for: it asks for the service's own restart in a form that spends none of a drain's grace, cut bound or
window, and the reader SHALL be told what the control skipped and what it cost the run that was standing.

#### Scenario: A drain already underway does not refuse the emergency control

- **WHEN** a reader asks for the reboot while a drain of that process is in progress
- **THEN** the drain is superseded by that request, the restart of the service is asked for in the same handling
  pass, and the journal names the drain that was standing when the ask arrived

#### Scenario: A rebuild that cannot happen does not stop the reboot

- **WHEN** the reboot is asked where the deployment recorded no directory a rebuild can happen in, or that
  directory cannot hold one
- **THEN** the service is restarted on the artifact installed, and the conversation is told that the binary was
  not rebuilt and why

#### Scenario: The reboot spends none of a drain's patience

- **WHEN** the reboot is asked while a run of that conversation is in flight
- **THEN** no grace phase and no cut bound are spent before the restart is asked for, the record of that run is
  closed as a state write, and the chat is told what the cut cost it

### Requirement: A codemode-only run answers a written call before its reader hears
Where a session's harness reports codemode-only, a run whose assistant message carries harness tool-call markup while
that turn executed no call SHALL be treated as unfinished inside the run: the machine SHALL hand the agent the script
form that reaches that tool, or say that no script of this session declares one, and SHALL ask pi for one further
provider request. While such a correction runs, no line about an unexecuted call SHALL reach the reader for that
ending. A name that the harness itself hides from the model in that mode SHALL count as a name to be handed a form:
such a name stands in the session's declared list without the model ever being offered it as a call of its own, and a
name the model is actually shown as a callable call of its own SHALL be left to the ending the bridge writes.

#### Scenario: The run writes a nested call at the top level
- **WHEN** a turn of a codemode-only run ends with text carrying markup for `tools_write` and no call was executed
- **THEN** the run is continued with a machine-authored message naming `tools.write({ ... })` as the form that reaches
  that tool, and the reader is sent no line about an unexecuted call for that ending

#### Scenario: The run writes one of the names the harness hides
- **WHEN** a turn of a codemode-only run ends with text carrying markup for one of the host's own tool names, that name
  stands in the session's declared list, and the harness hides it from the model in that mode
- **THEN** the run is continued with a message naming the script form for that name, the repair writes its one journal
  line, and the reader is sent no line about an unexecuted call for that ending

#### Scenario: The same written name comes back
- **WHEN** the same run writes the same tool name as text again after being corrected once
- **THEN** no further correction is asked, the run ends as it does today, and the ask and the reader's line arrive
  unchanged

#### Scenario: A session not in that mode
- **WHEN** the harness does not report codemode-only
- **THEN** no correction is asked at that boundary and today's ending is untouched

### Requirement: The correction is countable from the journal

Each correction asked at that boundary SHALL write one line to the error output of the agent program naming the tool
asked for, the form offered and which attempt it was, so that reading the journal answers how many such endings were
repaired inside the run. The line is written whether or not the run then answered.

#### Scenario: One correction, one line

- **WHEN** a correction is asked for a run that wrote `tools_write` as text
- **THEN** exactly one line names the asked name, the form offered and the attempt number, and a run corrected twice
  leaves two such lines

### Requirement: The drain spends its window in a stated order

A drain SHALL spend its window in this order: the grace a run still answering is owed; asking the agent adapter
to end the turns that outlived that grace; waiting the delivery an ended turn was promised; giving up on a run
whose record is still open at that point; waiting out the rest of the window for what is left; then giving up on
what the window could not settle. The give-up SHALL be one decision of the centre, and the words a chat reads
SHALL be the interface half's.

#### Scenario: A step of that order is reached with no time left

- **WHEN** the grace, the bound the request to end a turn runs inside, and the delivery wait together outrun the
  window the drain was given
- **THEN** those waits are fitted into the window rather than added onto it, and the give-up still lands behind
  the cut's own bound instead of racing a cut that was still live

#### Scenario: A run outlives the delivery its ended turn was promised

- **WHEN** a run's record is still open once that delivery wait is spent
- **THEN** the drain gives up on that run and says so out loud, while a run that reported its end and still owes
  its delivery keeps the rest of the window

#### Scenario: A run already given up on is met again at the give-up

- **WHEN** the drain reaches the point where it gives up and one of the conversations was already given up on and
  told
- **THEN** that conversation is not given up on a second time, because the reading the give-up is decided from
  drops the runs this drain has already told about

#### Scenario: A conversation nobody could be told about

- **WHEN** the window is spent and a conversation remains unsettled that the interface half could not be reached
  for
- **THEN** the drain reports it as a run left standing with nobody to tell, rather than folding it into a
  finished shutdown
