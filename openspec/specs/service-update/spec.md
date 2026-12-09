# service-update Specification

## Purpose

What the update button owes the reader: it checks GitHub for the latest release of this repository,
installs it when it is fresher than the version the service runs, and speaks every outcome to the chat.

## Requirements

### Requirement: The update button checks GitHub for the latest release and compares it with the running version

The update control SHALL check the latest release of this repository's GitHub releases and compare it
with the version the running binary carries. The comparison SHALL be of versions, not of strings: a
build stamp's describe suffix and a release tag's prefix leave the comparison, and a binary no build
stamped SHALL count as older than any release.

#### Scenario: The latest release is fresher than the running version

- **WHEN** the latest release carries a version newer than the version the running binary was built from
- **THEN** the button's flow treats the release as fresher and moves to install it

#### Scenario: The running version is already on the latest release

- **WHEN** the latest release carries a version the running binary is already on or newer
- **THEN** the chat is told the latest release and the fact this service is already on it or newer,
  and nothing is downloaded or replaced

#### Scenario: A binary no build stamped runs

- **WHEN** the running binary carries no version stamp
- **THEN** any release counts as fresher than it, and the flow moves to install it

#### Scenario: The check fails

- **WHEN** GitHub cannot be reached or answers with no latest release
- **THEN** the chat is told the check failed, and nothing is downloaded or replaced

### Requirement: The update button installs the fresher release and brings the service back up on it

When the latest release is fresher, the button's flow SHALL download the release artifact for this
machine's platform, replace the artifact the service runs from with the release binary, and bring the
service back up on it through the reboot door - which builds nothing, because the release binary is
what the reader asked for. Every outcome SHALL be spoken to the chat.

#### Scenario: The fresh release is installed

- **WHEN** the latest release is fresher and its platform artifact is downloaded and put in place
- **THEN** the reboot door is asked for the service to come back up on it, with the cause naming the
  fresh release, and the chat is told the version installed and that the service is on its way back

#### Scenario: The release carries no artifact for this platform

- **WHEN** the latest release is fresher but carries no artifact for this machine's platform
- **THEN** the chat is told the install failed for that reason, and the artifact in place is left as it is

#### Scenario: The install fails

- **WHEN** the download or the replacement fails
- **THEN** the chat is told the install failed, named as the failure it is, and the service is not
  asked to restart on a half-replaced artifact
