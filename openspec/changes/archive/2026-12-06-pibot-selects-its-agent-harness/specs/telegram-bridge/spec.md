# telegram-bridge Diff

## ADDED Requirements

### Requirement: The reader selects the agent harness in the runtime configuration

The system SHALL let the reader name which agent harness the daemon runs - `pi` or `omp` - through the runtime configuration field `harness` or the `PIBOT_HARNESS` environment variable, defaulting to `pi`, and SHALL start the selected harness's CLI in RPC mode. An explicitly configured `piCliPath` or `PI_CLI_PATH` value keeps its precedence over the selection.

#### Scenario: omp is selected

- **WHEN** the runtime configuration or the environment names `omp` as the harness and no CLI path is configured explicitly
- **THEN** the daemon starts `omp` in RPC mode, and the journal names the executable the search path resolved the name to

#### Scenario: An explicit CLI path outranks the selection

- **WHEN** the harness is named and `piCliPath` or `PI_CLI_PATH` also names a CLI
- **THEN** the daemon starts the explicitly named CLI, and the selection changes nothing about it

#### Scenario: An unknown harness value is refused with its replacement named

- **WHEN** the configuration or the environment names a harness value the system does not know
- **THEN** the daemon starts the default harness, and the journal names the value it refused and the harness it started instead

## MODIFIED Requirements

### Requirement: The daemon starts the pi CLI the deployment manages

The system SHALL default the CLI path of the selected harness to the command name the deployment
manages rather than to a copy of the harness distribution under a particular Node version, so that
updating the harness cannot leave the daemon aimed at a path the update removed. The selected
harness is the one the reader names in the runtime configuration; the configured value and the
`PI_CLI_PATH` environment variable keep their precedence, and the agent child is still started in
RPC mode.

#### Scenario: Updating pi leaves no dead path behind

- **WHEN** pi is updated to a newer managed release
- **THEN** the daemon starts its agent over the same launcher path, which resolves the current release
  itself, and no recorded or default path points into a removed release directory

#### Scenario: An operator's explicit choice is kept

- **WHEN** the deployment names the pi CLI path explicitly and that value is the deployment's own
  configured default
- **THEN** the bridge uses it as given, and does not substitute, re-judge, or dirty the file over it
