# Spec Delta

## Purpose

Where the directory selection for a new project starts, and what becomes of the setting that stood
for a different root.

## ADDED Requirements

### Requirement: The directory selection for a new project starts from the working directory

The root the project list browses from, and the directory the picker opens over when the reader adds a
project, SHALL be the working directory the bridge works in. The project list SHALL name that root on
its own body, and the picker SHALL stand over the working directory when the reader presses Add project.

#### Scenario: The project list names the working directory

- **WHEN** the reader opens the project list
- **THEN** the body of the screen names the working directory as the directory new projects are browsed from

#### Scenario: Add project opens the picker over the working directory

- **WHEN** the reader presses Add project on the project list
- **THEN** the picker opens over the working directory and lists its subdirectories

## MODIFIED Requirements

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

#### Scenario: Moving the translator settings out of the bridge's file is a change, not a rewrite

- **WHEN** the bridge's runtime file still carries a translator section and this machine runs no translation
  service
- **THEN** the bridge's runtime file is rewritten once without that section, nothing is written to any other
  file, and the journal names the file and the removal

#### Scenario: A retired project-root setting leaves the bridge's file and is read nowhere

- **WHEN** the runtime file still carries the retired project-root key
- **THEN** the file is rewritten once without that key, nothing is written to any other file, and the
  journal names the file and the removal
