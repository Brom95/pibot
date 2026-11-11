# Spec Delta

## ADDED Requirements

### Requirement: Installer creates empty settings when absent
The installer SHALL create the bot settings file when absent, with empty values
for the settings keys, and SHALL not modify an existing settings file.

#### Scenario: Creating settings when absent
- **WHEN** the installer runs and no bot settings file exists
- **THEN** the installer creates the file with empty values for the settings keys
  and the provided bot token
