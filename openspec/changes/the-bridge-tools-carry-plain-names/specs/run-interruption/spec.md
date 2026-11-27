# run-interruption delta

## MODIFIED Requirements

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
