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
