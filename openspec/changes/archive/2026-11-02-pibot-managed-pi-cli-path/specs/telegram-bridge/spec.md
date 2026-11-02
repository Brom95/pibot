## MODIFIED Requirements

### Requirement: An unusable recorded path does not become the deployment's path

The system SHALL NOT trust a working directory, state file, ledger path, or pi CLI path recorded in the
runtime configuration when that path cannot be used, and SHALL fall back to the deployment's own location
for it, recording the substitution. A recorded value equal to the deployment's own default is not
re-judged, and a bare command name is not judged at all: the operating system resolves it at exec time,
against a PATH the configuration loader cannot see.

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
- **THEN** the bridge starts the agent over the deployment default, logs the substitution with both
  locations, and writes the corrected value back to the runtime file

#### Scenario: A pi CLI path is judged by what the adapter does with it

- **WHEN** the runtime configuration records a bare command name, a `.js` bundle, or an executable launcher
  as the pi CLI path
- **THEN** the bare name and the `.js` bundle are accepted — the first resolved by the operating system,
  the second read by node — and only a directly exec'd file is required to carry its own executable bit

## ADDED Requirements

### Requirement: The daemon starts the pi CLI the deployment manages

The system SHALL default its pi CLI path to the managed Pi launcher of the deployment rather than to a copy
of pi's distribution under a particular Node version, so that updating pi cannot leave the daemon aimed at
a path the update removed. The configured value and the `PI_CLI_PATH` environment variable keep their
precedence, and the agent child is still started in RPC mode.

#### Scenario: Updating pi leaves no dead path behind

- **WHEN** pi is updated to a newer managed release
- **THEN** the daemon starts its agent over the same launcher path, which resolves the current release
  itself, and no recorded or default path points into a removed release directory

#### Scenario: An operator's explicit choice is kept

- **WHEN** the deployment names the pi CLI path explicitly and that value is the deployment's own
  configured default
- **THEN** the bridge uses it as given, and does not substitute, re-judge, or dirty the file over it
