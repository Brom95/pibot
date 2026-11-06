# Spec Delta

## Purpose

Defines what a pibot deployment provisions for itself: a pi instance with its own directories, its own version, its own package set and its own state, coexisting with any pi the machine's person owns.

## ADDED Requirements

### Requirement: Deployment provisions a pi home the project owns
The system SHALL provision, as part of deploying pibot, a configuration home that belongs to pibot: its settings, its package directory, its sessions and its agent state live under pibot's own directories, and the daemon's agent MUST NOT read the machine user's personal agent configuration to learn which capabilities it has.

#### Scenario: A fresh deployment with no personal agent configuration
- **WHEN** pibot is deployed on a machine whose user has no agent configuration of their own
- **THEN** the daemon's agent starts with the project's own settings, the project's own extension set, and the project's own state paths, and nothing in the run depends on files owned by the person

#### Scenario: A capability the deployment provisions
- **WHEN** the deployment finishes
- **THEN** the packages the daemon's agent loads are exactly the ones the deployment installed into pibot's home, and the record names them

### Requirement: The person's pi and pibot's pi coexist
The system SHALL let the machine keep a pi the person owns beside the pi pibot runs, at a different version and with a different extension set, and neither instance SHALL read or modify the other's configuration home, package directory, sessions, or state.

#### Scenario: Both instances are present
- **WHEN** the machine has a pi the person installed and uses, and pibot's provisioned pi at another version
- **THEN** the daemon's agent runs the provisioned one, the person's pi keeps its own settings and packages, and neither start changes the other's files

#### Scenario: The person updates their pi
- **WHEN** the person updates their own pi or changes their own package list
- **THEN** the daemon's agent behaviour is unchanged, and no restart of the daemon is implied

### Requirement: The kernel version the daemon runs is recorded and checkable
The system SHALL record the agent kernel version and executable path it intends to run, report at start which one it is actually running, and when the recorded path cannot be run it MUST say so in its own log and fall back to the deployment default rather than accepting an unusable path.

#### Scenario: A recorded path cannot be run
- **WHEN** the configuration records a kernel executable path that cannot be run
- **THEN** the daemon names the unusable path and the default it used instead, in its own log, and starts with the default

#### Scenario: A reader asks what the daemon runs
- **WHEN** a reader inspects a running daemon
- **THEN** the version and the executable path of the agent kernel are readable from the daemon's own record, not inferred from which binary happens to be on the path

### Requirement: The daemon's own state lives in pibot's directories
The system SHALL keep the daemon's state file, its temporary working files, and its run records under pibot's own directories, and a deployment that moves the pi home MUST move them with it rather than leaving them in a home the person owns.

#### Scenario: State paths after a provisioned deployment
- **WHEN** pibot is deployed with a provisioned pi home
- **THEN** the state file, the temporary directory, and the run records resolve inside pibot's directories, and the record states the old location it moved out of

#### Scenario: The person's home is inspected
- **WHEN** a reader looks at the person's own agent home after such a deployment
- **THEN** pibot's state, sessions, and temporary files are not there
