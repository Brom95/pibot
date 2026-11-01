## ADDED Requirements

### Requirement: Restart the daemon service on command

The system SHALL expose a bridge-handled command that rebuilds and restarts the service, reached through
a manager seam, and SHALL NOT give a run the ability to restart the process that owns it. The command is
handled by the bridge itself, is available only on the chat the bridge answers, and is issued through a
mechanism outside the service's own cgroup.

#### Scenario: The command restarts when nothing is in flight

- **WHEN** the restart command arrives and no run of any chat is in flight
- **THEN** the bridge issues the restart immediately and tells the chat what it started

#### Scenario: The command waits for the answer, not the other way round

- **WHEN** the restart command arrives while a run is in flight
- **THEN** the run's answer is delivered, its record is closed, and only then is the restart issued

#### Scenario: A run cannot restart its own process

- **WHEN** a run is working in the bridge
- **THEN** no capability given to that run restarts the service, and no prompt, tool or composed text
  hands the bridge's rebuild-and-restart command to the agent

#### Scenario: The request is issued outside the service cgroup

- **WHEN** the bridge issues a restart
- **THEN** it starts the restart as a separate transient unit rather than signalling or killing its own
  process, so the bridge stays alive to finish what it was delivering

#### Scenario: Repeated requests collapse

- **WHEN** another restart request arrives while one is already pending or already issued
- **THEN** the bridge does not queue a second restart and says the restart is already underway

#### Scenario: No runner, no silent self-kill

- **WHEN** the restart cannot be issued because the runner is unavailable
- **THEN** the chat is told the restart was not issued, the reason is recorded, and the bridge does not
  terminate itself as a substitute

#### Scenario: The command is registered as an online command

- **WHEN** the bridge registers the chat's contextual command set
- **THEN** the restart command is part of that set, within the menu's entry limit, deduplicated against
  the agent's own commands like every other bridge command
