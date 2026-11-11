# Spec Delta

## ADDED Requirements

### Requirement: Installer preserves existing bot settings
The installer SHALL not modify an existing bot configuration file; it SHALL only
create the file when it does not exist and otherwise report that settings were
detected.

#### Scenario: Installing over an existing settings file
- **WHEN** the installer runs and a bot configuration file already exists
- **THEN** the installer does not modify it and reports that settings were
  detected
