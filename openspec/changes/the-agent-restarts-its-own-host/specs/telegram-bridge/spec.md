# telegram-bridge — delta

## REMOVED Requirements

### Requirement: Restart the daemon service on command

**Reason for removing.** The requirement did one job and did it well, but one of its sentences is wider than its
purpose: «SHALL NOT give a run the ability to restart the process that owns it» (live spec, line 1236) reads as
covering the host the run is speaking through, not only the service. The Go comment that enforces the same
reading says so outright (`internal/pi/restart.go:11-16`): "not an agent tool, not a command offered to the
agent". What that guard protects is the service — three chats' worth of runs today, and the loop a
service-restarting run can start — and its other two sentences name the service in the same breath ("restarts
the service", "the bridge's rebuild-and-restart command"). The reader's word of 2026-11-14
(«меняй спеку, ты можешь перезапускать свой же процесс», and the tap «Я сам, без тапа (рекомендую)») draws the
line where the guard actually lies. The requirement is removed and re-issued under a name that says what it
bounds, because a scenario title cannot be renamed inside a MODIFIED requirement: the validator reports the old
title as omitted, and a live spec whose title contradicts its body is worse than a replaced requirement.

**Migration.** Every one of its seven scenarios survives in "No run reaches the service restart" below, six of
them word for word: the restart when nothing is in flight, the wait for the in-flight run's recorded end, the
transient unit outside the service cgroup, the collapsing of repeated requests, the refusal where no runner is
wired, and the command's place in the chat's contextual command set. Only the scenario titled "A run cannot
restart its own process" changes: it becomes "No run reaches the service restart", and its body names the
service in its prohibition. The one process a capability given to a run may end — the host serving that run —
moves to the new capability `agent-host-restart`, where the bound is a window rather than a refusal. Nothing in
the command, the rebuild in the recorded directory, the drain, the unit, the notices or the pending approval
moves.

## ADDED Requirements

### Requirement: No run reaches the service restart

The system SHALL expose a bridge-handled command that rebuilds and restarts the service, reached through a
manager seam, and SHALL NOT give a run the ability to reach that restart: no capability given to a run may
rebuild, restart or stop the daemon, the bridge, or an agent host but the one serving that run. The command is
handled by the bridge itself, is available only on the chat the bridge answers, and is issued through a
mechanism outside the service's own cgroup.

#### Scenario: The command restarts when nothing is in flight

- **WHEN** the restart command arrives and no run of any chat is in flight
- **THEN** the bridge issues the restart immediately and tells the chat what it started

#### Scenario: The command asks for the restart only after the run's end is recorded

- **WHEN** the restart command arrives while a run is in flight
- **THEN** the bridge waits for that run's own end to be recorded and only then asks for the restart. Delivery
  and the stop path themselves belong to the drain requirement, and this command adds no second way to stop
  the daemon

#### Scenario: No run reaches the service restart

- **WHEN** a run is working in the bridge
- **THEN** no capability given to that run rebuilds or restarts the service, and no prompt, tool or composed
  text hands the bridge's rebuild-and-restart command to the agent
- **AND** the only process any capability given to that run may end is the agent host serving that run, and a
  capability that ends no process at all stays the ordinary case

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
