## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: A run whose agent process ended is ended at that exit

When the agent process of a non-detached run exits while that run is still running and no cut was asked of it, the
system SHALL close that run's record in the same pass that records the exit and SHALL deliver that run's own outcome
line naming it. A record of a process that is gone SHALL NOT stand as what a chat waits behind.

#### Scenario: The exit while running closes the record it belongs to

- **WHEN** the process of a running, non-detached session exits and the bridge records that exit
- **THEN** that run's record is closed in the same pass, its outcome line says the process ended, and the ledger
  counts no unsettled run for that chat
- **AND** a drain asked for later finds nothing of that run to wait behind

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
- **THEN** the draft mark comes off, the ending is published, the session is let go, and the chat is not sent a
  line about a process that exited unexpectedly

### Requirement: The emergency reboot answers in every circumstance a drain is standing in

The system SHALL treat the reader's emergency reboot as a request no drain state may refuse and no run's ending
may wait for. Where a drain is underway it is superseded by that request; where a rebuild cannot happen the
service is still restarted on the artifact that is installed; and the record of a run in flight is closed as a
state, not as a wait. The control SHALL ask for the service's own restart in a form that spends none of a drain's
grace, none of its cut bound and none of its window, and the reader SHALL be told which of those the control
skipped and what it cost the run that was standing.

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
