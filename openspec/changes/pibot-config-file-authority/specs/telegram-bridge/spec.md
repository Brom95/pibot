## ADDED Requirements

### Requirement: The runtime configuration file has one authority

The system SHALL keep the configuration file a `Config` was loaded from as the only file that
configuration can be written to, and SHALL NOT write configuration to a file it was not loaded from.
A configuration that was loaded from no file is not written anywhere, and the refusal is recorded.

#### Scenario: A bridge built over a configuration with no file of its own cannot rewrite the deployment's

- **WHEN** the bridge is built over a configuration that was not loaded from a file, handling an
  update makes it want to record something, and the deployment's runtime file exists
- **THEN** that file is left exactly as it was, the refusal is logged with its reason, and the value
  is still held for the process that learned it

#### Scenario: Loading a configuration that needs nothing does not rewrite it

- **WHEN** the runtime configuration is loaded and every value in it is already usable
- **THEN** the file is not rewritten, so loading a stale file cannot turn it into a wrong one

#### Scenario: Reconciling credentials remains the only ordinary reason to write

- **WHEN** the loaded configuration is missing a credential or the allowed user that the
  authoritative credential source provides
- **THEN** the loaded configuration is corrected, and the file is written because something actually
  changed

### Requirement: An unusable recorded path does not become the deployment's path

The system SHALL NOT trust a working directory, state file or ledger path recorded in the runtime
configuration when that path cannot be used, and SHALL fall back to the deployment's own location for
it, recording the substitution.

#### Scenario: A recorded directory that no longer exists

- **WHEN** the runtime configuration names a working directory or a state file in a directory that
  does not exist
- **THEN** the bridge uses the deployment default for it, logs which location it chose and why, and
  the state file and the run ledger stay writable

#### Scenario: A recorded path that is usable is respected

- **WHEN** the runtime configuration names a path that exists and can be written
- **THEN** the bridge uses that path and does not substitute the default
