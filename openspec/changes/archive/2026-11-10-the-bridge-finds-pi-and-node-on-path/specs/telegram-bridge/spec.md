# Spec Delta

## ADDED Requirements

### Requirement: External programs are found through the environment

The system SHALL resolve the agent command-line program it runs, and any program it runs that program
with, from the environment's search path rather than from an address compiled into the product, and its
built-in defaults SHALL carry no location belonging to one particular machine. An operator keeps the
choice: an explicit path in the runtime configuration or the environment still wins over the search.

#### Scenario: Nothing names a location for the agent program

- **WHEN** neither the runtime configuration nor the environment names a path for the agent program
- **THEN** the bridge runs the command name the environment resolves, and no location written into the
  product source is consulted

#### Scenario: The environment's search path carries no agent program

- **WHEN** the environment's search path holds nothing under that command name
- **THEN** the bridge says the program was not found and quotes the search path it looked through,
  instead of answering with a failure that names no path

#### Scenario: The resolved program is named once at startup

- **WHEN** the bridge starts and the environment resolves the command name to a real executable
- **THEN** the journal carries one line naming the executable it resolved, so a later reader can tell
  which program the runs of that process belonged to

#### Scenario: An operator names a location

- **WHEN** the runtime configuration or the environment records a path for the agent program
- **THEN** the bridge uses that path unchanged and does not replace it with the searched command name

### Requirement: Built-in defaults carry no machine identity

The system SHALL derive its built-in default locations from the environment it is given — the home
directory, the search path, the variables it documents — so that a binary built from this source runs on a
machine other than the one its author sits at.

#### Scenario: A fresh machine with no configuration file

- **WHEN** the bridge starts with no runtime configuration file on a machine whose home directory and
  search path differ from the author's
- **THEN** every default location it derives is under that machine's own home or the environment it
  carries, and no default names a directory that exists only on the author's machine

## MODIFIED Requirements

### Requirement: An unusable recorded path does not become the deployment's path

The system SHALL NOT trust a working directory, state file, ledger path, or pi CLI path recorded in the
runtime configuration when that path cannot be used, and SHALL fall back to the deployment's own location
for it, recording the substitution. The deployment's own default for the pi CLI is the command name the
environment resolves, so a substitution hands the choice back to the environment rather than to a location
written into the product. A recorded value equal to the deployment's own default is not re-judged, and a
bare command name is not judged at all: the operating system resolves it at exec time, against a PATH the
configuration loader cannot see.

#### Scenario: A recorded directory that no longer exists

- **WHEN** the runtime configuration names a working directory or a state file in a directory that does
  not exist
- **THEN** the bridge uses the deployment default for it, logs which location it chose and why, and the
  state file and the run ledger stay writable

#### Scenario: A recorded path that is usable is respected

- **WHEN** the runtime configuration names a path that exists and can be written
- **THEN** the bridge uses that path and does not substitute the default

#### Scenario: A recorded pi CLI path that cannot be run is replaced

- **WHEN** the runtime configuration records a pi CLI path other than the deployment's own default, and
  that path does not exist or carries no executable bit where one is required
- **THEN** the bridge starts the agent over the deployment default — the command name the environment
  resolves — logs the substitution with both locations and the search path it handed to the environment,
  and writes the corrected value back to the runtime file

#### Scenario: A pi CLI path is judged by what the adapter does with it

- **WHEN** the runtime configuration records a bare command name, a `.js` bundle, or an executable launcher
  as the pi CLI path
- **THEN** the bare name and the `.js` bundle are accepted — the first resolved by the operating system,
  the second read by the node the environment resolves — and only a directly exec'd file is required to
  carry its own executable bit
