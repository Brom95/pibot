# Spec delta: telegram-bridge

## ADDED Requirements

### Requirement: The installer of the daemon service refuses to run inside the service it restarts

The installer SHALL refuse to continue when it is started from a process the daemon service it restarts
started, and the refusal SHALL come before any token is asked for, anything is built, or any file is
written. The refusal SHALL name the restart that would stop the process asking for the install, and SHALL
name the step that installs the agent's files without a restart. A run that says it means to restart the
service, and a run that touches no live service at all, pass the guard.

#### Scenario: an agent inside the bridge asks for the install

- **WHEN** the installer runs from a process whose environment carries the project the running daemon was
  installed from
- **THEN** the run ends non-zero before the token step
- **AND** the answer names the restart of the service that would stop the asking process
- **AND** no `systemctl` call happens and nothing under the live agent directory is written

#### Scenario: the refusal shows the way that works

- **WHEN** the installer refuses such a run
- **THEN** the answer names the step that installs the agent's files without restarting the service, with
  the path to run it
- **AND** the asking process can carry on with that step in the same turn

#### Scenario: the run says it means to restart

- **WHEN** the same run passes the flag that says restarting the service is intended
- **THEN** the guard does not fire and the installer goes on to the step it would have refused

#### Scenario: a run that touches no live service

- **WHEN** the installer is asked only for the drift answer, or asked to rehearse into a root of its own
- **THEN** the guard does not fire
- **AND** the run behaves as it did before this requirement existed

#### Scenario: a terminal outside the bridge asks for the install

- **WHEN** the installer runs without the daemon's record of the installed project in its environment
- **THEN** the guard does not fire and the service is restarted as it is today
