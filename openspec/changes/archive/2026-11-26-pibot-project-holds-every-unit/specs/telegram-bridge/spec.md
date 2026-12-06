## MODIFIED Requirements

### Requirement: The rebuild happens in the directory the deployment recorded

The system SHALL rebuild in the project directory the installer recorded for this deployment and SHALL NOT infer
that directory from the bridge's working directory. Where no directory carrying the installer is recorded, the
restart is refused with its reason instead of being claimed. The recorded directory is the checkout the
installer ran from, so re-running the installer from a checkout that has moved carries the rebuild directory to
its new place, and the daemon unit the installer writes names that place.

#### Scenario: A directory without the installer is not a rebuild

- **WHEN** the only directory the bridge could rebuild in carries no `install.sh`
- **THEN** the chat is told the restart was not issued and why, and no unit is started that could only fail

#### Scenario: The working directory is not taken for the project

- **WHEN** the bridge's working directory differs from the directory the installer installed from
- **THEN** the restart does not silently rebuild in the working directory, and the rebuild happens in the
  recorded one

#### Scenario: A moved checkout carries its rebuild directory with it

- **WHEN** the installer is re-run from the bridge's checkout at its new place under the project root and the
  daemon unit is reloaded
- **THEN** the unit's recorded rebuild directory names the moved checkout, the rebuild asked through Telegram
  happens there, and no live record of this deployment still names the path the checkout left
