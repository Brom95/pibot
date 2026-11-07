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

The system SHALL offer a reboot control that ends the run in flight and requests the process be replaced without a grace phase and without waiting for that run's delivery, and SHALL say in one line what was cut and that the process is being replaced.

#### Scenario: Reboot issued while a run streams

- **WHEN** a user sends a reboot request while the chat is receiving a run answer
- **THEN** the run is given up on in that handling pass rather than at the end of a wait window, its record is closed as cut, and the process replacement is requested
- **AND** the chat receives the one line naming what was cut before the process goes

#### Scenario: Reboot asked of a process that cannot be replaced

- **WHEN** a reboot request arrives in a process the composition root did not declare restartable
- **THEN** the request is refused with the reason the restart door itself gives, and no run is ended on the way to a restart that will not happen

#### Scenario: A held restart and an emergency reboot are different requests

- **WHEN** one chat asks for a held restart while another asks for an emergency reboot, both with runs in flight
- **THEN** the held restart waits its window and may still deliver its answer, while the emergency reboot cuts at once, and neither request changes how the other is handled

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
