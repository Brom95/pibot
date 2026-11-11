# Spec Delta

## ADDED Requirements

### Requirement: Detail levels persist through the state file binding
The system SHALL bind the detail-levels store to the state file directory so
persisted detail levels apply to settings changes.

#### Scenario: Changing a detail level when no state file is configured
- **WHEN** user changes a detail level in the settings menu and no state file is
  configured
- **THEN** the change is persisted and applied
