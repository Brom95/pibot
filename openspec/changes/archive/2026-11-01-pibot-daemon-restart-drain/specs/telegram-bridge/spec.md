## ADDED Requirements

### Requirement: A reinstall does not cut the reply in progress

The system SHALL, when it receives a stop signal while a run is in flight, stop
acknowledging new updates, let the in-flight run reach its end so its delivery and
its single notification still happen, and exit only after that run has ended or
the configured drain timeout has expired.

#### Scenario: The answer finishes after the stop signal

- **WHEN** the bridge receives a stop signal while a run is in flight
- **THEN** the run's final answer is delivered and its notification sent before
  the process exits

#### Scenario: An unacknowledged prompt is replayed

- **WHEN** the bridge stops polling during a drain and a prompt had not been
  acknowledged
- **THEN** that prompt is not answered by the exiting process and is delivered to
  the process that starts next

#### Scenario: An idle bridge exits at once

- **WHEN** the bridge receives a stop signal with no run in flight
- **THEN** it exits without waiting for the drain timeout

### Requirement: The daemon unit restarts the drained process

The system SHALL run the daemon under a unit that restarts it after a clean drained
exit and allows the drain to finish within the unit's stop timeout, and the
installer SHALL request that restart rather than stopping the bridge directly.

#### Scenario: The new binary starts after the drain

- **WHEN** the installer installs a new binary and requests the restart
- **THEN** the running bridge drains, exits, and systemd starts the new binary
  without any reply being cut

#### Scenario: An immediate restart stays available

- **WHEN** the installer is run with the immediate option
- **THEN** the daemon is restarted at once, cutting whatever run is in flight

### Requirement: The restart signal shall reach the bridge, not the run

The service unit SHALL send the stop signal to the bridge process only, and its stop deadline SHALL outlast
the bridge drain wait, so that a drain is not defeated by the unit killing the agent process that is
writing the answer. The bridge SHALL close its own agent processes after the delivery decision is
made.

#### Scenario: A drain is not cut by the unit

- **WHEN** the service is stopped while a run is in flight
- **THEN** the agent process shall not receive the stop signal, the bridge shall have made its
delivery decision before the unit stop deadline, and the agent processes shall be closed by the
bridge afterwards

### Requirement: The drain asks the manager to end a run it cannot wait for

The system SHALL, when a drain has given a run in flight a short grace and that run has not ended,
ask the agent manager to end that run's turn and then wait for that run's delivery inside the
remaining drain window.

A run that ends during the grace SHALL NOT be aborted.

The flush-and-announce fallback applies only when a run is still in flight when the drain window
closes, and the notifying line of a run the drain ended names the daemon restart.

#### Scenario: A run blocked in the command that requested the restart

- **WHEN** the drain waits for a run whose agent is blocked inside the command that requested the
  restart
- **THEN** the bridge asks the manager to end that run's turn, the answer the run had already written
  is delivered through the run's normal delivery path, and the process exits inside its drain window

#### Scenario: A run that finishes on its own is left alone

- **WHEN** a run in flight ends during the grace the drain gave it
- **THEN** no abort is sent for that run and the drain finishes with that answer delivered

#### Scenario: The request does not end the run

- **WHEN** the manager was asked and the run is still in flight when the drain window closes
- **THEN** the accumulated content is delivered silently and one notifying line says the run was cut

#### Scenario: The chat is told which restart cut it

- **WHEN** a run ends because the drain asked the manager to end its turn
- **THEN** that run's single notifying message names the daemon restart

### Requirement: A drain does not end the process before a run it ended is recorded

The system SHALL keep a draining process alive until every run it waited for, or asked the manager
to end, has delivered its answer and closed its own record in the bridge's ledger. A run that has
reported its end but has not finished that bookkeeping counts as unsettled for the drain.

#### Scenario: A run that reported its end is still owed its record

- **WHEN** a run reports its end while the drain waits, and its delivery and its ledger record have
  not finished
- **THEN** the drain keeps waiting for it, and the process exits only after that run's record closed

#### Scenario: A run the drain ended leaves nothing to resume

- **WHEN** the drain asked the manager to end a run, that run delivered its answer, and the drain
  then finished
- **THEN** the ledger records that run as ended before the process exits, and the process that starts
  next finds nothing in this chat to resume
